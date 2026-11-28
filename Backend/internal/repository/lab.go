package repository

import (
	"strings"

	"gorm.io/gorm"

	"lab-booking/internal/model"
)

type LabRepository interface {
	Daftar(search string, page, limit int) ([]model.Lab, int64, error)
	CariByID(id uint) (*model.Lab, error)
	Buat(l *model.Lab) error
	Ubah(l *model.Lab) error
	Hapus(id uint) error
	AdaAlatAtauPeminjamanAktif(id uint) (bool, error)
	NamaSudahAda(nama string, kecualiID uint) (bool, error)
}

type labRepository struct{ db *gorm.DB }

func NewLabRepository(db *gorm.DB) LabRepository { return &labRepository{db} }

func (r *labRepository) Daftar(search string, page, limit int) ([]model.Lab, int64, error) {
	q := r.db.Model(&model.Lab{})
	if search != "" {
		// Karakter % dan _ dari pengguna dicari apa adanya, bukan sebagai wildcard.
		aman := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(strings.ToLower(search))
		pola := "%" + aman + "%"
		q = q.Where("LOWER(nama) LIKE ? ESCAPE '!' OR LOWER(lokasi) LIKE ? ESCAPE '!'", pola, pola)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	labs := []model.Lab{} // slice kosong supaya JSON-nya [] bukan null
	err := q.Order("nama ASC").Offset((page - 1) * limit).Limit(limit).Find(&labs).Error
	return labs, total, err
}

func (r *labRepository) CariByID(id uint) (*model.Lab, error) {
	var lab model.Lab
	if err := r.db.Preload("Alat").First(&lab, id).Error; err != nil {
		return nil, err
	}
	return &lab, nil
}

func (r *labRepository) Buat(l *model.Lab) error {
	return r.db.Create(l).Error
}

func (r *labRepository) Ubah(l *model.Lab) error {
	// Select membatasi kolom yang diubah; relasi Alat tidak ikut tersimpan.
	return r.db.Model(l).Select("Nama", "Lokasi", "Kapasitas", "Deskripsi").Updates(l).Error
}

func (r *labRepository) Hapus(id uint) error {
	return r.db.Delete(&model.Lab{}, id).Error // soft delete
}

func (r *labRepository) AdaAlatAtauPeminjamanAktif(id uint) (bool, error) {
	var jumlah int64
	if err := r.db.Model(&model.Alat{}).Where("lab_id = ?", id).Count(&jumlah).Error; err != nil {
		return false, err
	}
	if jumlah > 0 {
		return true, nil
	}
	err := r.db.Model(&model.Peminjaman{}).
		Where("lab_id = ? AND status IN ?", id, []string{"menunggu", "disetujui"}).
		Count(&jumlah).Error
	return jumlah > 0, err
}

// NamaSudahAda ikut memeriksa lab yang sudah di-soft delete (Unscoped),
// karena unique index di database masih menghitung baris tersebut.
func (r *labRepository) NamaSudahAda(nama string, kecualiID uint) (bool, error) {
	var jumlah int64
	err := r.db.Unscoped().Model(&model.Lab{}).
		Where("LOWER(nama) = LOWER(?) AND id <> ?", nama, kecualiID).
		Count(&jumlah).Error
	return jumlah > 0, err
}