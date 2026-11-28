// Package seed mengisi data awal. Aman dijalankan berulang kali.
package seed

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"lab-booking/internal/model"
	"lab-booking/internal/util"
)

// Jalankan membuat akun admin (jika email dan password diisi),
// lalu beberapa lab dan alat jika tabel lab masih kosong.
func Jalankan(db *gorm.DB, adminEmail, adminPassword string) error {
	if err := buatAdmin(db, adminEmail, adminPassword); err != nil {
		return err
	}
	return db.Transaction(buatLabDanAlat)
}

func buatAdmin(db *gorm.DB, email, password string) error {
	// Samakan dengan cara register/login menyimpan email.
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return nil
	}

	var user model.User
	err := db.Where("email = ?", email).First(&user).Error
	if err == nil {
		return nil // sudah ada, jangan timpa password
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hash, err := util.HashPassword(password)
	if err != nil {
		return err
	}
	return db.Create(&model.User{Nama: "Laboran", Email: email, Password: hash, Role: model.RoleAdmin}).Error
}

func buatLabDanAlat(tx *gorm.DB) error {
	var jumlah int64
	// Unscoped: data yang sengaja dihapus admin tidak dibuat ulang.
	if err := tx.Unscoped().Model(&model.Lab{}).Count(&jumlah).Error; err != nil {
		return err
	}
	if jumlah > 0 {
		return nil
	}

	labs := []model.Lab{
		{Nama: "Lab Rekayasa Perangkat Lunak", Lokasi: "Gedung F Lantai 2", Kapasitas: 40, Deskripsi: "Praktikum pemrograman dan pengembangan aplikasi"},
		{Nama: "Lab Jaringan Komputer", Lokasi: "Gedung F Lantai 3", Kapasitas: 30, Deskripsi: "Praktikum jaringan dan keamanan"},
		{Nama: "Lab Multimedia", Lokasi: "Gedung E Lantai 1", Kapasitas: 25, Deskripsi: "Desain grafis dan pengolahan video"},
	}
	if err := tx.Create(&labs).Error; err != nil {
		return err
	}

	alat := []model.Alat{
		{LabID: labs[0].ID, Nama: "PC Desktop", Kode: "RPL-PC", Jumlah: 40, Kondisi: "baik"},
		{LabID: labs[0].ID, Nama: "Proyektor", Kode: "RPL-PRJ", Jumlah: 1, Kondisi: "baik"},
		{LabID: labs[1].ID, Nama: "Router", Kode: "JRK-RTR", Jumlah: 12, Kondisi: "baik"},
		{LabID: labs[1].ID, Nama: "Switch 24 Port", Kode: "JRK-SWT", Jumlah: 6, Kondisi: "rusak_ringan"},
		{LabID: labs[2].ID, Nama: "Kamera DSLR", Kode: "MM-CAM", Jumlah: 4, Kondisi: "baik"},
	}
	return tx.Create(&alat).Error
}