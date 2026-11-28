package model

import (
	"time"

	"gorm.io/gorm"
)

type Lab struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Nama      string         `gorm:"size:100;not null;uniqueIndex" json:"nama"`
	Lokasi    string         `gorm:"size:150;not null" json:"lokasi"`
	Kapasitas int            `gorm:"not null" json:"kapasitas"`
	Deskripsi string         `gorm:"type:text" json:"deskripsi"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Hanya terisi pada endpoint detail (Preload).
	Alat []Alat `gorm:"foreignKey:LabID" json:"alat,omitempty"`
}

// TableName menjaga nama tabel tetap "lab" (bukan "labs") sesuai ERD.
func (Lab) TableName() string { return "lab" }