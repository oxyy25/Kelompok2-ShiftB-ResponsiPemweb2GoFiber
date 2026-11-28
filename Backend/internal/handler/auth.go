package handler

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"lab-booking/internal/config"
	"lab-booking/internal/dto"
	"lab-booking/internal/middleware"
	"lab-booking/internal/model"
	"lab-booking/internal/response"
	"lab-booking/internal/util"
	"lab-booking/internal/validation"
)

type AuthHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{db: db, cfg: cfg}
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

	email := strings.ToLower(strings.TrimSpace(req.Email))

	var count int64
	if err := h.db.Model(&model.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return response.Gagal(c, fiber.StatusConflict, "Email sudah terdaftar", nil)
	}

	hash, err := util.HashPassword(req.Password)
	if err != nil {
		return err
	}

	user := model.User{
		Nama:     strings.TrimSpace(req.Nama),
		Email:    email,
		Password: hash,
		Role:     model.RoleMahasiswa, 
	}
	if err := h.db.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return response.Gagal(c, fiber.StatusConflict, "Email sudah terdaftar", nil)
		}
		return err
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

	var user model.User
	err = h.db.Where("email = ?", strings.ToLower(strings.TrimSpace(req.Email))).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Gagal(c, fiber.StatusUnauthorized, "Email atau password salah", nil)
		}
		return err
	}
	if !util.CheckPassword(user.Password, req.Password) {
		return response.Gagal(c, fiber.StatusUnauthorized, "Email atau password salah", nil)
	}

	token, exp, err := util.GenerateToken(h.cfg, user.ID, user.Role)
	if err != nil {
		return err
	}

	return response.Sukses(c, fiber.StatusOK, "Login berhasil", fiber.Map{
		"token":      token,
		"expires_at": exp,
		"user":       user,
	})
}

func (h *AuthHandler) Profil(c fiber.Ctx) error {
	user, err := h.currentUser(c)
	if err != nil {
		return err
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

	nama := strings.TrimSpace(req.Nama)
	if nama == "" && req.Password == "" {
		return response.Gagal(c, fiber.StatusUnprocessableEntity, "Data tidak valid", map[string]string{
			"nama": "isi nama atau password yang ingin diubah",
		})
	}

	user, err := h.currentUser(c)
	if err != nil {
		return err
	}

	updates := map[string]any{}
	if nama != "" {
		updates["nama"] = nama
	}
	if req.Password != "" {
		hash, err := util.HashPassword(req.Password)
		if err != nil {
			return err
		}
		updates["password"] = hash
	}

	if err := h.db.Model(user).Updates(updates).Error; err != nil {
		return err
	}
	return response.Sukses(c, fiber.StatusOK, "Profil berhasil diperbarui", user)
}

func (h *AuthHandler) currentUser(c fiber.Ctx) (*model.User, error) {
	var user model.User
	if err := h.db.First(&user, middleware.UserID(c)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "Akun tidak ditemukan")
		}
		return nil, err
	}
	return &user, nil
}