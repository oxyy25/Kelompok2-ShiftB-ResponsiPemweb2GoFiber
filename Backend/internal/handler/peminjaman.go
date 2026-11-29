package handler

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"lab-booking/internal/dto"
	"lab-booking/internal/middleware"
	"lab-booking/internal/model"
	"lab-booking/internal/repository"
	"lab-booking/internal/response"
	"lab-booking/internal/service"
	"lab-booking/internal/util"
	"lab-booking/internal/validation"
)

type PeminjamanHandler struct{ svc *service.PeminjamanService }

func NewPeminjamanHandler(svc *service.PeminjamanService) *PeminjamanHandler {
	return &PeminjamanHandler{svc}
}

// Daftar: GET /api/peminjaman?page=&limit=&status=&lab_id=&tanggal=
func (h *PeminjamanHandler) Daftar(c fiber.Ctx) error {
	p, err := util.ParsePagination(c)
	if err != nil {
		return err // page/limit tidak valid: 400
	}

	f := repository.PeminjamanFilter{
		Status:  strings.ToLower(strings.TrimSpace(c.Query("status"))),
		Tanggal: strings.TrimSpace(c.Query("tanggal")),
	}
	if f.Status != "" && !model.StatusValid(f.Status) {
		return fiber.NewError(fiber.StatusBadRequest, "parameter status tidak valid")
	}
	if f.Tanggal != "" {
		if _, err := time.Parse("2006-01-02", f.Tanggal); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "parameter tanggal harus berformat YYYY-MM-DD")
		}
	}
	if raw := strings.TrimSpace(c.Query("lab_id")); raw != "" {
		n, err := strconv.ParseUint(raw, 10, 32)
		if err != nil || n == 0 {
			return fiber.NewError(fiber.StatusBadRequest, "parameter lab_id tidak valid")
		}
		f.LabID = uint(n)
	}

	data, total, err := h.svc.Daftar(middleware.UserID(c), middleware.Role(c), f, p.Page, p.Limit)
	if err != nil {
		return err // jadi 500 lewat ErrorHandler global
	}
	return response.SuksesList(c, "Daftar peminjaman berhasil diambil", data, util.NewMeta(p, total))
}

// Detail: GET /api/peminjaman/:id
func (h *PeminjamanHandler) Detail(c fiber.Ctx) error {
	id, ok := idPeminjaman(c)
	if !ok {
		return nil
	}
	p, err := h.svc.Detail(id, middleware.UserID(c), middleware.Role(c))
	if err != nil {
		return tanganiPeminjaman(c, err)
	}
	return response.Sukses(c, fiber.StatusOK, "Detail peminjaman berhasil diambil", p)
}

// Buat: POST /api/peminjaman
func (h *PeminjamanHandler) Buat(c fiber.Ctx) error {
	req, ok := bacaPeminjaman(c)
	if !ok {
		return nil
	}
	p, err := h.svc.Buat(middleware.UserID(c), *req)
	if err != nil {
		return tanganiPeminjaman(c, err)
	}
	return response.Sukses(c, fiber.StatusCreated, "Peminjaman berhasil diajukan", p)
}

// Ubah: PUT /api/peminjaman/:id
func (h *PeminjamanHandler) Ubah(c fiber.Ctx) error {
	id, ok := idPeminjaman(c)
	if !ok {
		return nil
	}
	req, ok := bacaPeminjaman(c)
	if !ok {
		return nil
	}
	p, err := h.svc.Ubah(id, middleware.UserID(c), *req)
	if err != nil {
		return tanganiPeminjaman(c, err)
	}
	return response.Sukses(c, fiber.StatusOK, "Peminjaman berhasil diubah", p)
}

// UbahStatus: PATCH /api/peminjaman/:id/status (khusus admin lewat router)
func (h *PeminjamanHandler) UbahStatus(c fiber.Ctx) error {
	id, ok := idPeminjaman(c)
	if !ok {
		return nil
	}
	var req dto.StatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Gagal(c, fiber.StatusBadRequest, "Request tidak dapat dibaca", nil)
	}
	req.Rapikan()
	if errs := validation.Struct(&req); len(errs) > 0 {
		return response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid", errs)
	}
	p, err := h.svc.UbahStatus(id, req)
	if err != nil {
		return tanganiPeminjaman(c, err)
	}
	return response.Sukses(c, fiber.StatusOK, "Status peminjaman berhasil diubah", p)
}

// Hapus: DELETE /api/peminjaman/:id
func (h *PeminjamanHandler) Hapus(c fiber.Ctx) error {
	id, ok := idPeminjaman(c)
	if !ok {
		return nil
	}
	if err := h.svc.Hapus(id, middleware.UserID(c), middleware.Role(c)); err != nil {
		return tanganiPeminjaman(c, err)
	}
	return response.Sukses(c, fiber.StatusOK, "Peminjaman berhasil dihapus", nil)
}

// idPeminjaman membaca :id. Jika ok == false, respons 400 sudah dikirim.
func idPeminjaman(c fiber.Ctx) (uint, bool) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil || id == 0 {
		_ = response.Gagal(c, fiber.StatusBadRequest, "ID peminjaman tidak valid", nil)
		return 0, false
	}
	return uint(id), true
}

// bacaPeminjaman mem-parse dan memvalidasi body.
// Jika ok == false, respons 400/422 sudah dikirim.
func bacaPeminjaman(c fiber.Ctx) (*dto.PeminjamanRequest, bool) {
	var req dto.PeminjamanRequest
	if err := c.Bind().Body(&req); err != nil {
		_ = response.Gagal(c, fiber.StatusBadRequest, "Request tidak dapat dibaca", nil)
		return nil, false
	}
	req.Rapikan()
	if errs := validation.Struct(&req); len(errs) > 0 {
		_ = response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid", errs)
		return nil, false
	}
	return &req, true
}

// tanganiPeminjaman menerjemahkan error service menjadi status code.
// Error yang tidak dikenal dikembalikan apa adanya sehingga menjadi 500
// lewat ErrorHandler global (detailnya hanya masuk log, tidak ke klien).
func tanganiPeminjaman(c fiber.Ctx, err error) error {
	var ev *service.ErrValidasi
	switch {
	case errors.As(err, &ev):
		return response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid", ev.Errors)
	case errors.Is(err, service.ErrPeminjamanTidakAda):
		return response.Gagal(c, fiber.StatusNotFound, "Peminjaman tidak ditemukan", nil)
	case errors.Is(err, service.ErrBukanPemilik), errors.Is(err, service.ErrSudahDiproses):
		return response.Gagal(c, fiber.StatusForbidden, err.Error(), nil)
	case errors.Is(err, service.ErrJadwalBentrok), errors.Is(err, service.ErrStatusTidakBisa):
		return response.Gagal(c, fiber.StatusConflict, err.Error(), nil)
	default:
		return err
	}
}
