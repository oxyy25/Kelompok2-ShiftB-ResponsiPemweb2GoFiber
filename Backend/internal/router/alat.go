package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"lab-booking/internal/handler"
	"lab-booking/internal/middleware"
	"lab-booking/internal/model"
	"lab-booking/internal/repository"
)

// RegisterAlat dipanggil dengan grup yang sudah dilindungi RequireAuth.
// Pemasangannya di router.go dilakukan oleh pemilik router (satu baris).
func RegisterAlat(r fiber.Router, db *gorm.DB) {
	repo := repository.NewAlatRepository(db)
	h := handler.NewAlatHandler(repo)
	admin := middleware.Peran(model.RoleAdmin)
	alat := r.Group("/alat")
	alat.Get("/", h.Daftar)
	alat.Get("/:id", h.Detail)
	alat.Post("/", admin, h.Buat)
	alat.Put("/:id", admin, h.Ubah)
	alat.Delete("/:id", admin, h.Hapus)
}
