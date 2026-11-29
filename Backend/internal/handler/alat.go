package handler

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"lab-booking/internal/dto"
	"lab-booking/internal/model"
	"lab-booking/internal/repository"
	"lab-booking/internal/response"
	"lab-booking/internal/util"
	"lab-booking/internal/validation"
)

type AlatHandler struct{ repo repository.AlatRepository }

func NewAlatHandler(repo repository.AlatRepository) *AlatHandler { return &AlatHandler{repo} }

// Daftar: GET /api/alat?page=&limit=&search=&lab_id=&kondisi=
func (h *AlatHandler) Daftar(c fiber.Ctx) error {
	p, err := util.ParsePagination(c)
	if err != nil {
		return err // page/limit tidak valid: 400
	}
	labID, err := paramID(c, "lab_id")
	if err != nil {
		return err // lab_id bukan angka: 400
	}
	kondisi := strings.ToLower(strings.TrimSpace(c.Query("kondisi")))
	if kondisi != "" && !model.KondisiValid(kondisi) {
		return fiber.NewError(fiber.StatusBadRequest, "parameter kondisi tidak valid")
	}

	alat, total, err := h.repo.Daftar(strings.TrimSpace(c.Query("search")), labID, kondisi, p.Page, p.Limit)
	if err != nil {
		return err // jadi 500 lewat ErrorHandler global
	}
	return response.SuksesList(c, "Daftar alat berhasil diambil", alat, util.NewMeta(p, total))
}

// Detail: GET /api/alat/:id
func (h *AlatHandler) Detail(c fiber.Ctx) error {
	alat, err := h.cari(c)
	if err != nil || alat == nil {
		return err
	}
	return response.Sukses(c, fiber.StatusOK, "Detail alat berhasil diambil", alat)
}

// Buat: POST /api/alat
func (h *AlatHandler) Buat(c fiber.Ctx) error {
	req, err := h.baca(c, 0)
	if err != nil || req == nil {
		return err
	}
	alat := &model.Alat{
		LabID:   req.LabID,
		Nama:    req.Nama,
		Kode:    req.Kode,
		Jumlah:  req.Jumlah,
		Kondisi: req.Kondisi,
	}
	if err := h.repo.Buat(alat); err != nil {
		return errSimpanAlat(c, err)
	}
	return h.simpanSelesai(c, fiber.StatusCreated, "Alat berhasil dibuat", alat.ID)
}

// Ubah: PUT /api/alat/:id
func (h *AlatHandler) Ubah(c fiber.Ctx) error {
	alat, err := h.cari(c)
	if err != nil || alat == nil {
		return err
	}
	req, err := h.baca(c, alat.ID)
	if err != nil || req == nil {
		return err
	}
	alat.LabID, alat.Nama, alat.Kode, alat.Jumlah, alat.Kondisi =
		req.LabID, req.Nama, req.Kode, req.Jumlah, req.Kondisi
	if err := h.repo.Ubah(alat); err != nil {
		return errSimpanAlat(c, err)
	}
	return h.simpanSelesai(c, fiber.StatusOK, "Alat berhasil diubah", alat.ID)
}

// Hapus: DELETE /api/alat/:id
func (h *AlatHandler) Hapus(c fiber.Ctx) error {
	alat, err := h.cari(c)
	if err != nil || alat == nil {
		return err
	}
	if err := h.repo.Hapus(alat.ID); err != nil {
		return err
	}
	return response.Sukses(c, fiber.StatusOK, "Alat berhasil dihapus", nil)
}

// simpanSelesai membaca ulang baris yang baru disimpan supaya respons ikut
// membawa Preload("Lab") tanpa handler menulis query sendiri.
func (h *AlatHandler) simpanSelesai(c fiber.Ctx, kode int, pesan string, id uint) error {
	alat, err := h.repo.CariByID(id)
	if err != nil {
		return err
	}
	return response.Sukses(c, kode, pesan, alat)
}

// cari mengambil alat dari parameter :id.
// Jika hasilnya (nil, nil), respons 400/404 sudah dikirim.
func (h *AlatHandler) cari(c fiber.Ctx) (*model.Alat, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil || id == 0 {
		return nil, response.Gagal(c, fiber.StatusBadRequest, "ID alat tidak valid", nil)
	}
	alat, err := h.repo.CariByID(uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.Gagal(c, fiber.StatusNotFound, "Alat tidak ditemukan", nil)
	}
	if err != nil {
		return nil, err
	}
	return alat, nil
}

// baca mem-parse dan memvalidasi body.
// Jika hasilnya (nil, nil), respons 400/409/422 sudah dikirim.
func (h *AlatHandler) baca(c fiber.Ctx, id uint) (*dto.AlatRequest, error) {
	var req dto.AlatRequest
	if err := c.Bind().Body(&req); err != nil {
		return nil, response.Gagal(c, fiber.StatusBadRequest, "Request tidak dapat dibaca", nil)
	}
	req.Rapikan()
	if errs := validation.Struct(&req); len(errs) > 0 {
		return nil, response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid", errs)
	}

	ada, err := h.repo.LabAda(req.LabID)
	if err != nil {
		return nil, err
	}
	if !ada {
		// lab_id lolos validasi tipe tetapi tidak ada di tabel lab: 422 per kolom.
		return nil, response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid",
			map[string]string{"lab_id": "lab tidak ditemukan"})
	}

	pakai, err := h.repo.KodeSudahAda(req.Kode, id)
	if err != nil {
		return nil, err
	}
	if pakai {
		return nil, response.Gagal(c, fiber.StatusConflict, "Kode alat sudah dipakai", nil)
	}
	return &req, nil
}

// paramID membaca query berbentuk ID. Query kosong berarti tanpa filter (0).
func paramID(c fiber.Ctx, name string) (uint, error) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || n == 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "parameter "+name+" tidak valid")
	}
	return uint(n), nil
}

// errSimpanAlat menangani dua request bersamaan dengan kode yang sama.
func errSimpanAlat(c fiber.Ctx, err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return response.Gagal(c, fiber.StatusConflict, "Kode alat sudah dipakai", nil)
	}
	return err
}
