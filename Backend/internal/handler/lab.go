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

type LabHandler struct{ repo repository.LabRepository }

func NewLabHandler(repo repository.LabRepository) *LabHandler { return &LabHandler{repo} }

// Daftar: GET /api/lab?page=&limit=&search=
func (h *LabHandler) Daftar(c fiber.Ctx) error {
	p, err := util.ParsePagination(c)
	if err != nil {
		return err // page/limit tidak valid: 400
	}
	labs, total, err := h.repo.Daftar(strings.TrimSpace(c.Query("search")), p.Page, p.Limit)
	if err != nil {
		return err // jadi 500 lewat ErrorHandler global
	}
	return response.SuksesList(c, "Daftar lab berhasil diambil", labs, util.NewMeta(p, total))
}

// Detail: GET /api/lab/:id
func (h *LabHandler) Detail(c fiber.Ctx) error {
	lab, err := h.cari(c)
	if err != nil || lab == nil {
		return err
	}
	return response.Sukses(c, fiber.StatusOK, "Detail lab berhasil diambil", lab)
}

// Buat: POST /api/lab
func (h *LabHandler) Buat(c fiber.Ctx) error {
	req, err := h.baca(c, 0)
	if err != nil || req == nil {
		return err
	}
	lab := &model.Lab{Nama: req.Nama, Lokasi: req.Lokasi, Kapasitas: req.Kapasitas, Deskripsi: req.Deskripsi}
	if err := h.repo.Buat(lab); err != nil {
		return errSimpan(c, err)
	}
	return response.Sukses(c, fiber.StatusCreated, "Lab berhasil dibuat", lab)
}

// Ubah: PUT /api/lab/:id
func (h *LabHandler) Ubah(c fiber.Ctx) error {
	lab, err := h.cari(c)
	if err != nil || lab == nil {
		return err
	}
	req, err := h.baca(c, lab.ID)
	if err != nil || req == nil {
		return err
	}
	lab.Nama, lab.Lokasi, lab.Kapasitas, lab.Deskripsi = req.Nama, req.Lokasi, req.Kapasitas, req.Deskripsi
	if err := h.repo.Ubah(lab); err != nil {
		return errSimpan(c, err)
	}
	lab.Alat = nil
	return response.Sukses(c, fiber.StatusOK, "Lab berhasil diubah", lab)
}

// Hapus: DELETE /api/lab/:id
func (h *LabHandler) Hapus(c fiber.Ctx) error {
	lab, err := h.cari(c)
	if err != nil || lab == nil {
		return err
	}
	dipakai, err := h.repo.AdaAlatAtauPeminjamanAktif(lab.ID)
	if err != nil {
		return err
	}
	if dipakai {
		return response.Gagal(c, fiber.StatusConflict, "Lab masih memiliki alat atau peminjaman aktif", nil)
	}
	if err := h.repo.Hapus(lab.ID); err != nil {
		return err
	}
	return response.Sukses(c, fiber.StatusOK, "Lab berhasil dihapus", nil)
}

// cari mengambil lab dari parameter :id.
// Jika hasilnya (nil, nil), respons 400/404 sudah dikirim.
func (h *LabHandler) cari(c fiber.Ctx) (*model.Lab, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil || id == 0 {
		return nil, response.Gagal(c, fiber.StatusBadRequest, "ID lab tidak valid", nil)
	}
	lab, err := h.repo.CariByID(uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.Gagal(c, fiber.StatusNotFound, "Lab tidak ditemukan", nil)
	}
	if err != nil {
		return nil, err
	}
	return lab, nil
}

// baca mem-parse dan memvalidasi body.
// Jika hasilnya (nil, nil), respons 400/422/409 sudah dikirim.
func (h *LabHandler) baca(c fiber.Ctx, id uint) (*dto.LabRequest, error) {
	var req dto.LabRequest
	if err := c.Bind().Body(&req); err != nil {
		return nil, response.Gagal(c, fiber.StatusBadRequest, "Request tidak dapat dibaca", nil)
	}
	req.Rapikan()
	if errs := validation.Struct(&req); len(errs) > 0 {
		return nil, response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid", errs)
	}
	ada, err := h.repo.NamaSudahAda(req.Nama, id)
	if err != nil {
		return nil, err
	}
	if ada {
		return nil, response.Gagal(c, fiber.StatusConflict, "Nama lab sudah dipakai", nil)
	}
	return &req, nil
}

// errSimpan menangani dua request bersamaan dengan nama yang sama.
func errSimpan(c fiber.Ctx, err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return response.Gagal(c, fiber.StatusConflict, "Nama lab sudah dipakai", nil)
	}
	return err
}