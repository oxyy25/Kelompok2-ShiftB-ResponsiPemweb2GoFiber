package handler

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"lab-booking/internal/dto"
	"lab-booking/internal/middleware"
	"lab-booking/internal/response"
	"lab-booking/internal/service"
	"lab-booking/internal/validation"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req dto.RegisterRequest
	errs, err := validation.BindValidate(c, &req)
	if err != nil {
		return response.Gagal(c, fiber.StatusBadRequest, "Request tidak dapat dibaca", nil)
	}
	if errs != nil {
		return response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid", errs)
	}

	user, err := h.svc.Register(req)
	if err != nil {
		return h.translate(c, err)
	}
	return response.Sukses(c, fiber.StatusCreated, "Registrasi berhasil", user)
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req dto.LoginRequest
	errs, err := validation.BindValidate(c, &req)
	if err != nil {
		return response.Gagal(c, fiber.StatusBadRequest, "Request tidak dapat dibaca", nil)
	}
	if errs != nil {
		return response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid", errs)
	}

	res, err := h.svc.Login(req)
	if err != nil {
		return h.translate(c, err)
	}
	return response.Sukses(c, fiber.StatusOK, "Login berhasil", fiber.Map{
		"token":      res.Token,
		"expires_at": res.ExpiresAt,
		"user":       res.User,
	})
}

func (h *AuthHandler) Profil(c fiber.Ctx) error {
	user, err := h.svc.Profil(middleware.UserID(c))
	if err != nil {
		return h.translate(c, err)
	}
	return response.Sukses(c, fiber.StatusOK, "Data profil", user)
}

func (h *AuthHandler) UbahProfil(c fiber.Ctx) error {
	var req dto.UpdateProfilRequest
	errs, err := validation.BindValidate(c, &req)
	if err != nil {
		return response.Gagal(c, fiber.StatusBadRequest, "Request tidak dapat dibaca", nil)
	}
	if errs != nil {
		return response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid", errs)
	}

	user, err := h.svc.UbahProfil(middleware.UserID(c), req)
	if err != nil {
		return h.translate(c, err)
	}
	return response.Sukses(c, fiber.StatusOK, "Profil berhasil diperbarui", user)
}


func (h *AuthHandler) translate(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrEmailTerdaftar):
		return response.Gagal(c, fiber.StatusConflict, "Email sudah terdaftar", nil)
	case errors.Is(err, service.ErrKredensialSalah):
		return response.Gagal(c, fiber.StatusUnauthorized, "Email atau password salah", nil)
	case errors.Is(err, service.ErrAkunTidakDitemukan):
		return response.Gagal(c, fiber.StatusUnauthorized, "Akun tidak ditemukan", nil)
	case errors.Is(err, service.ErrTidakAdaPerubahan):
		return response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid", map[string]string{
			"nama": "isi nama atau password yang ingin diubah",
		})
	}
	return err
}