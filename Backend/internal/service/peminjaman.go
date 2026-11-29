package service

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"lab-booking/internal/dto"
	"lab-booking/internal/model"
	"lab-booking/internal/repository"
)

// Service tidak mengenal Fiber/HTTP. Handler yang menerjemahkan error
// di bawah ini menjadi status code.
var (
	ErrPeminjamanTidakAda = errors.New("peminjaman tidak ditemukan")                                        // 404
	ErrBukanPemilik       = errors.New("peminjaman ini bukan milik Anda")                                   // 403
	ErrSudahDiproses      = errors.New("peminjaman yang sudah diproses tidak dapat diubah atau dibatalkan") // 403
	ErrJadwalBentrok      = errors.New("jadwal bentrok dengan peminjaman lain yang sudah disetujui")        // 409
	ErrStatusTidakBisa    = errors.New("status tidak dapat diubah ke nilai tersebut dari status saat ini")  // 409
)

// ErrValidasi membawa pesan per kolom untuk respons 422.
type ErrValidasi struct{ Errors map[string]string }

func (e *ErrValidasi) Error() string { return "data tidak valid" }

// Zona waktu tetap WIB supaya tidak bergantung pada tzdata di server hosting.
var wib = time.FixedZone("WIB", 7*60*60)

// transisi status yang diizinkan.
var transisi = map[string][]string{
	model.StatusMenunggu:  {model.StatusDisetujui, model.StatusDitolak},
	model.StatusDisetujui: {model.StatusSelesai},
}

type PeminjamanService struct {
	repo repository.PeminjamanRepository
}

func NewPeminjamanService(repo repository.PeminjamanRepository) *PeminjamanService {
	return &PeminjamanService{repo: repo}
}

// Daftar: mahasiswa hanya melihat miliknya, admin melihat semua.
func (s *PeminjamanService) Daftar(userID uint, role string, f repository.PeminjamanFilter, page, limit int) ([]model.Peminjaman, int64, error) {
	if role != model.RoleAdmin {
		f.UserID = userID
	}
	return s.repo.Daftar(f, page, limit)
}

// Detail: mahasiswa yang membuka milik orang lain mendapat ErrBukanPemilik (403).
func (s *PeminjamanService) Detail(id, userID uint, role string) (*model.Peminjaman, error) {
	p, err := s.cari(id)
	if err != nil {
		return nil, err
	}
	if role != model.RoleAdmin && p.UserID != userID {
		return nil, ErrBukanPemilik
	}
	return p, nil
}

func (s *PeminjamanService) Buat(userID uint, req dto.PeminjamanRequest) (*model.Peminjaman, error) {
	tanggal, err := s.periksaInput(&req)
	if err != nil {
		return nil, err
	}
	if bentrok, err := s.repo.CekBentrok(req.LabID, tanggal, req.JamMulai, req.JamSelesai, 0); err != nil {
		return nil, err
	} else if bentrok {
		return nil, ErrJadwalBentrok
	}

	p := &model.Peminjaman{
		UserID:     userID, // dari token, bukan dari body
		LabID:      req.LabID,
		Tanggal:    tanggal,
		JamMulai:   req.JamMulai,
		JamSelesai: req.JamSelesai,
		Keperluan:  req.Keperluan,
		Status:     model.StatusMenunggu,
	}
	if err := s.repo.Buat(p); err != nil {
		return nil, err
	}
	return s.cari(p.ID)
}

// Ubah: hanya pemilik, dan hanya selama status masih menunggu.
func (s *PeminjamanService) Ubah(id, userID uint, req dto.PeminjamanRequest) (*model.Peminjaman, error) {
	p, err := s.cari(id)
	if err != nil {
		return nil, err
	}
	if p.UserID != userID {
		return nil, ErrBukanPemilik
	}
	if p.Status != model.StatusMenunggu {
		return nil, ErrSudahDiproses
	}

	tanggal, err := s.periksaInput(&req)
	if err != nil {
		return nil, err
	}
	if bentrok, err := s.repo.CekBentrok(req.LabID, tanggal, req.JamMulai, req.JamSelesai, p.ID); err != nil {
		return nil, err
	} else if bentrok {
		return nil, ErrJadwalBentrok
	}

	p.LabID, p.Tanggal, p.JamMulai, p.JamSelesai, p.Keperluan =
		req.LabID, tanggal, req.JamMulai, req.JamSelesai, req.Keperluan
	if err := s.repo.Ubah(p); err != nil {
		return nil, err
	}
	return s.cari(p.ID)
}

// UbahStatus dipanggil admin. Pengecekan bentrok diulang saat menyetujui,
// karena peminjaman lain mungkin sudah disetujui sejak pengajuan dibuat.
func (s *PeminjamanService) UbahStatus(id uint, req dto.StatusRequest) (*model.Peminjaman, error) {
	p, err := s.cari(id)
	if err != nil {
		return nil, err
	}
	if !boleh(p.Status, req.Status) {
		return nil, ErrStatusTidakBisa
	}

	if req.Status == model.StatusDisetujui {
		bentrok, err := s.repo.CekBentrok(p.LabID, p.Tanggal, p.JamMulai, p.JamSelesai, p.ID)
		if err != nil {
			return nil, err
		}
		if bentrok {
			return nil, ErrJadwalBentrok
		}
	}

	p.Status, p.Catatan = req.Status, req.Catatan
	if err := s.repo.UbahStatus(p); err != nil {
		return nil, err
	}
	return s.cari(p.ID)
}

// Hapus: admin bebas; pemilik hanya saat status masih menunggu (pembatalan).
func (s *PeminjamanService) Hapus(id, userID uint, role string) error {
	p, err := s.cari(id)
	if err != nil {
		return err
	}
	if role != model.RoleAdmin {
		if p.UserID != userID {
			return ErrBukanPemilik
		}
		if p.Status != model.StatusMenunggu {
			return ErrSudahDiproses
		}
	}
	return s.repo.Hapus(p.ID)
}

// cari menerjemahkan gorm.ErrRecordNotFound menjadi error milik service.
func (s *PeminjamanService) cari(id uint) (*model.Peminjaman, error) {
	p, err := s.repo.CariByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrPeminjamanTidakAda
	}
	return p, err
}

// periksaInput memvalidasi aturan bisnis tanggal/jam dan keberadaan lab.
// req dinormalkan di tempat (jam jadi HH:MM). Mengembalikan *ErrValidasi jika ada
// kolom yang salah (422).
func (s *PeminjamanService) periksaInput(req *dto.PeminjamanRequest) (time.Time, error) {
	errs := map[string]string{}

	tanggal, err := time.ParseInLocation("2006-01-02", req.Tanggal, wib)
	if err != nil {
		errs["tanggal"] = "format harus YYYY-MM-DD"
	} else {
		now := time.Now().In(wib)
		hariIni := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, wib)
		if tanggal.Before(hariIni) {
			errs["tanggal"] = "tidak boleh di masa lalu"
		}
	}

	mulai, errMulai := time.Parse("15:04", req.JamMulai)
	if errMulai != nil {
		errs["jam_mulai"] = "format harus HH:MM"
	}
	selesai, errSelesai := time.Parse("15:04", req.JamSelesai)
	if errSelesai != nil {
		errs["jam_selesai"] = "format harus HH:MM"
	}
	if errMulai == nil && errSelesai == nil {
		if !selesai.After(mulai) {
			errs["jam_selesai"] = "harus setelah jam mulai"
		}
		// Normalkan "9:30" menjadi "09:30" agar perbandingan string di query benar.
		req.JamMulai, req.JamSelesai = mulai.Format("15:04"), selesai.Format("15:04")
	}

	if ada, errLab := s.repo.LabAda(req.LabID); errLab != nil {
		return time.Time{}, errLab
	} else if !ada {
		errs["lab_id"] = "lab tidak ditemukan"
	}

	if len(errs) > 0 {
		return time.Time{}, &ErrValidasi{Errors: errs}
	}
	return tanggal, nil
}

func boleh(dari, ke string) bool {
	for _, s := range transisi[dari] {
		if strings.EqualFold(s, ke) {
			return true
		}
	}
	return false
}
