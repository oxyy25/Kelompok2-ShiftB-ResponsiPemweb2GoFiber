package model

import (
	"slices"
	"time"

	"gorm.io/gorm"
)

// Status peminjaman, sesuai ERD: menunggu -> disetujui/ditolak -> selesai.
const (
	StatusMenunggu  = "menunggu"
	StatusDisetujui = "disetujui"
	StatusDitolak   = "ditolak"
	StatusSelesai   = "selesai"
)

var StatusDiizinkan = []string{StatusMenunggu, StatusDisetujui, StatusDitolak, StatusSelesai}

func StatusValid(s string) bool { return slices.Contains(StatusDiizinkan, s) }

type Peminjaman struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"not null;index" json:"user_id"`
	LabID      uint           `gorm:"not null;index" json:"lab_id"`
	Tanggal    time.Time      `gorm:"type:date;not null;index" json:"tanggal"`
	JamMulai   string         `gorm:"size:5;not null" json:"jam_mulai"`   // format HH:MM
	JamSelesai string         `gorm:"size:5;not null" json:"jam_selesai"` // format HH:MM
	Keperluan  string         `gorm:"size:255;not null" json:"keperluan"`
	Status     string         `gorm:"size:20;not null;default:menunggu;index" json:"status"`
	Catatan    string         `gorm:"size:255" json:"catatan"` // diisi admin saat menyetujui/menolak
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	// Hanya terisi setelah Preload. User dimuat tanpa kolom password.
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Lab  *Lab  `gorm:"foreignKey:LabID" json:"lab,omitempty"`
}

// TableName menjaga nama tabel tetap "peminjaman" sesuai ERD.
func (Peminjaman) TableName() string { return "peminjaman" }
