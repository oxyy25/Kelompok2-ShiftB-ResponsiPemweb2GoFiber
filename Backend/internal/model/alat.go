package model

import (
	"slices"
	"time"

	"gorm.io/gorm"
)

// Nilai kondisi yang diizinkan, sesuai ERD dan validasi di dto.
const (
	KondisiBaik        = "baik"
	KondisiRusakRingan = "rusak_ringan"
	KondisiRusakBerat  = "rusak_berat"
)

var KondisiDiizinkan = []string{KondisiBaik, KondisiRusakRingan, KondisiRusakBerat}

func KondisiValid(k string) bool { return slices.Contains(KondisiDiizinkan, k) }

type Alat struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	LabID     uint           `gorm:"not null;index" json:"lab_id"`
	Nama      string         `gorm:"size:100;not null" json:"nama"`
	Kode      string         `gorm:"size:50;not null;uniqueIndex" json:"kode"`
	Jumlah    int            `gorm:"not null;default:0" json:"jumlah"`
	Kondisi   string         `gorm:"size:20;not null;default:baik" json:"kondisi"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Hanya terisi setelah Preload("Lab"); objek Lab yang bersarang tidak
	// ikut memuat Alat, jadi serialisasi tidak pernah bersarang tanpa batas.
	Lab *Lab `gorm:"foreignKey:LabID" json:"lab,omitempty"`
}

// TableName menjaga nama tabel tetap "alat" (bukan "alats") sesuai ERD.
func (Alat) TableName() string { return "alat" }
