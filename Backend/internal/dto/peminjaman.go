package dto

import "strings"

// PeminjamanRequest dipakai untuk POST dan PUT /api/peminjaman.
// Format tanggal (YYYY-MM-DD) dan jam (HH:MM) diperiksa di service
// supaya pesan kesalahannya bisa dibuat jelas per kolom.
type PeminjamanRequest struct {
	LabID      uint   `json:"lab_id" validate:"required,gt=0"`
	Tanggal    string `json:"tanggal" validate:"required"`
	JamMulai   string `json:"jam_mulai" validate:"required"`
	JamSelesai string `json:"jam_selesai" validate:"required"`
	Keperluan  string `json:"keperluan" validate:"required,min=5,max=255"`
}

// Rapikan membuang spasi di awal/akhir sebelum divalidasi.
func (r *PeminjamanRequest) Rapikan() {
	r.Tanggal = strings.TrimSpace(r.Tanggal)
	r.JamMulai = strings.TrimSpace(r.JamMulai)
	r.JamSelesai = strings.TrimSpace(r.JamSelesai)
	r.Keperluan = strings.TrimSpace(r.Keperluan)
}

// StatusRequest dipakai untuk PATCH /api/peminjaman/:id/status (khusus admin).
type StatusRequest struct {
	Status  string `json:"status" validate:"required,oneof=disetujui ditolak selesai"`
	Catatan string `json:"catatan" validate:"max=255"`
}

func (r *StatusRequest) Rapikan() {
	r.Status = strings.ToLower(strings.TrimSpace(r.Status))
	r.Catatan = strings.TrimSpace(r.Catatan)
}
