package repository

import (
	"time"

	"gorm.io/gorm"

	"lab-booking/internal/model"
)

// PeminjamanFilter berisi filter opsional untuk daftar peminjaman.
// Nilai kosong (0 atau "") berarti filter tidak dipakai.
type PeminjamanFilter struct {
	UserID  uint   // diisi service untuk mahasiswa (hanya miliknya)
	Status  string // menunggu | disetujui | ditolak | selesai
	LabID   uint
	Tanggal string // YYYY-MM-DD
}

type PeminjamanRepository interface {
	Daftar(f PeminjamanFilter, page, limit int) ([]model.Peminjaman, int64, error)
	CariByID(id uint) (*model.Peminjaman, error)
	Buat(p *model.Peminjaman) error
	Ubah(p *model.Peminjaman) error
	UbahStatus(p *model.Peminjaman) error
	Hapus(id uint) error
	CekBentrok(labID uint, tanggal time.Time, mulai, selesai string, kecualiID uint) (bool, error)
	LabAda(labID uint) (bool, error)
}

type peminjamanRepository struct{ db *gorm.DB }

func NewPeminjamanRepository(db *gorm.DB) PeminjamanRepository { return &peminjamanRepository{db} }

// withRelasi memuat Lab dan User. User hanya diambil kolom yang aman
// sehingga hash password tidak pernah ikut terbaca.
func (r *peminjamanRepository) withRelasi(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Lab").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "nama", "email", "role")
		})
}

func (r *peminjamanRepository) Daftar(f PeminjamanFilter, page, limit int) ([]model.Peminjaman, int64, error) {
	q := r.db.Model(&model.Peminjaman{})
	if f.UserID > 0 {
		q = q.Where("user_id = ?", f.UserID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.LabID > 0 {
		q = q.Where("lab_id = ?", f.LabID)
	}
	if f.Tanggal != "" {
		q = q.Where("tanggal = ?", f.Tanggal)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	data := []model.Peminjaman{} // slice kosong supaya JSON-nya [] bukan null
	err := r.withRelasi(q).
		Order("tanggal DESC, jam_mulai ASC, id DESC").
		Offset((page - 1) * limit).Limit(limit).
		Find(&data).Error
	return data, total, err
}

func (r *peminjamanRepository) CariByID(id uint) (*model.Peminjaman, error) {
	var p model.Peminjaman
	if err := r.withRelasi(r.db).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *peminjamanRepository) Buat(p *model.Peminjaman) error {
	return r.db.Create(p).Error
}

func (r *peminjamanRepository) Ubah(p *model.Peminjaman) error {
	// Select membatasi kolom yang diubah; relasi User/Lab tidak ikut tersimpan.
	return r.db.Model(p).
		Select("LabID", "Tanggal", "JamMulai", "JamSelesai", "Keperluan").
		Updates(p).Error
}

func (r *peminjamanRepository) UbahStatus(p *model.Peminjaman) error {
	return r.db.Model(p).Select("Status", "Catatan").Updates(p).Error
}

func (r *peminjamanRepository) Hapus(id uint) error {
	return r.db.Delete(&model.Peminjaman{}, id).Error // soft delete
}

// CekBentrok mengembalikan true jika ada peminjaman DISETUJUI di lab dan
// tanggal yang sama dengan jam yang beririsan:
//
//	jam_mulai < existing.jam_selesai AND jam_selesai > existing.jam_mulai
//
// kecualiID dipakai saat update/persetujuan agar baris sendiri tidak dihitung.
func (r *peminjamanRepository) CekBentrok(labID uint, tanggal time.Time, mulai, selesai string, kecualiID uint) (bool, error) {
	var jumlah int64
	err := r.db.Model(&model.Peminjaman{}).
		Where("lab_id = ? AND tanggal = ? AND status = ?", labID, tanggal.Format("2006-01-02"), model.StatusDisetujui).
		Where("jam_mulai < ? AND jam_selesai > ?", selesai, mulai).
		Where("id <> ?", kecualiID).
		Count(&jumlah).Error
	return jumlah > 0, err
}

// LabAda memakai scope default (tanpa Unscoped): lab yang sudah dihapus
// tidak boleh menerima pengajuan baru.
func (r *peminjamanRepository) LabAda(labID uint) (bool, error) {
	var jumlah int64
	err := r.db.Model(&model.Lab{}).Where("id = ?", labID).Count(&jumlah).Error
	return jumlah > 0, err
}
