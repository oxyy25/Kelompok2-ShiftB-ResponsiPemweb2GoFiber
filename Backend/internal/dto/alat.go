package dto

import "strings"

// AlatRequest dipakai untuk POST dan PUT /api/alat.
type AlatRequest struct {
	LabID   uint   `json:"lab_id" validate:"required,gt=0"`
	Nama    string `json:"nama" validate:"required,min=3,max=100"`
	Kode    string `json:"kode" validate:"required,min=2,max=50"`
	Jumlah  int    `json:"jumlah" validate:"gte=0,lte=100000"`
	Kondisi string `json:"kondisi" validate:"required,oneof=baik rusak_ringan rusak_berat"`
}

// Rapikan membuang spasi di awal/akhir dan menyeragamkan huruf besar/kondisi
// sebelum divalidasi, supaya input berisi spasi saja tidak lolos "required".
func (r *AlatRequest) Rapikan() {
	r.Nama = strings.TrimSpace(r.Nama)
	r.Kode = strings.TrimSpace(r.Kode)
	r.Kondisi = strings.ToLower(strings.TrimSpace(r.Kondisi))
}
