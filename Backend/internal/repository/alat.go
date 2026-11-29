package repository

import (
	"strings"

	"gorm.io/gorm"

	"lab-booking/internal/model"
)

type AlatRepository interface {
	Daftar(search string, labID uint, kondisi string, page, limit int) ([]model.Alat, int64, error)
	CariByID(id uint) (*model.Alat, error)
	Buat(a *model.Alat) error
	Ubah(a *model.Alat) error
	Hapus(id uint) error
	KodeSudahAda(kode string, kecualiID uint) (bool, error)
	LabAda(labID uint) (bool, error)
}

type alatRepository struct{ db *gorm.DB }

func NewAlatRepository(db *gorm.DB) AlatRepository { return &alatRepository{db} }

// Daftar menerapkan pencarian (nama/kode) dan filter lab_id + kondisi.
// Semua kondisi disimpan huruf kecil, jadi filter juga diturunkan dulu.
func (r *alatRepository) Daftar(search string, labID uint, kondisi string, page, limit int) ([]model.Alat, int64, error) {
	q := r.db.Model(&model.Alat{})
	if search != "" {
		// Karakter % dan _ dari pengguna dicari apa adanya, bukan sebagai wildcard.
		aman := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(strings.ToLower(search))
		pola := "%" + aman + "%"
		q = q.Where("LOWER(nama) LIKE ? ESCAPE '!' OR LOWER(kode) LIKE ? ESCAPE '!'", pola, pola)
	}
	if labID > 0 {
		q = q.Where("lab_id = ?", labID)
	}
	if kondisi != "" {
		q = q.Where("kondisi = ?", kondisi)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	alat := []model.Alat{} // slice kosong supaya JSON-nya [] bukan null
	err := q.Preload("Lab").Order("nama ASC").Offset((page - 1) * limit).Limit(limit).Find(&alat).Error
	return alat, total, err
}

func (r *alatRepository) CariByID(id uint) (*model.Alat, error) {
	var a model.Alat
	if err := r.db.Preload("Lab").First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *alatRepository) Buat(a *model.Alat) error {
	return r.db.Create(a).Error
}

func (r *alatRepository) Ubah(a *model.Alat) error {
	// Select membatasi kolom yang diubah; relasi Lab tidak ikut tersimpan.
	return r.db.Model(a).Select("LabID", "Nama", "Kode", "Jumlah", "Kondisi").Updates(a).Error
}

func (r *alatRepository) Hapus(id uint) error {
	return r.db.Delete(&model.Alat{}, id).Error // soft delete
}

// KodeSudahAda ikut memeriksa alat yang sudah di-soft delete (Unscoped),
// karena unique index di database masih menghitung baris tersebut.
func (r *alatRepository) KodeSudahAda(kode string, kecualiID uint) (bool, error) {
	var jumlah int64
	err := r.db.Unscoped().Model(&model.Alat{}).
		Where("LOWER(kode) = LOWER(?) AND id <> ?", kode, kecualiID).
		Count(&jumlah).Error
	return jumlah > 0, err
}

// LabAda memakai Unscoped supaya lab yang sudah di-soft delete tidak lagi
// menerima alat baru.
func (r *alatRepository) LabAda(labID uint) (bool, error) {
	var jumlah int64
	err := r.db.Unscoped().Model(&model.Lab{}).Where("id = ?", labID).Count(&jumlah).Error
	return jumlah > 0, err
}
