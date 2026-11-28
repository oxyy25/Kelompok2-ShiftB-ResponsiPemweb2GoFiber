package dto

import "strings"

// LabRequest dipakai untuk POST dan PUT /api/lab.
type LabRequest struct {
	Nama      string `json:"nama" validate:"required,min=3,max=100"`
	Lokasi    string `json:"lokasi" validate:"required,max=150"`
	Kapasitas int    `json:"kapasitas" validate:"gt=0,lte=1000"`
	Deskripsi string `json:"deskripsi" validate:"max=1000"`
}

// Rapikan membuang spasi di awal/akhir sebelum divalidasi,
// supaya input berisi spasi saja tidak lolos "required".
func (r *LabRequest) Rapikan() {
	r.Nama = strings.TrimSpace(r.Nama)
	r.Lokasi = strings.TrimSpace(r.Lokasi)
	r.Deskripsi = strings.TrimSpace(r.Deskripsi)
}