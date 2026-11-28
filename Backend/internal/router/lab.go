package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"lab-booking/internal/handler"
	"lab-booking/internal/middleware"
	"lab-booking/internal/model"
	"lab-booking/internal/repository"
)

// RegisterLab dipanggil dengan grup yang sudah dilindungi RequireAuth.
func RegisterLab(r fiber.Router, db *gorm.DB) {
	repo := repository.NewLabRepository(db)
	h := handler.NewLabHandler(repo)
	admin := middleware.Peran(model.RoleAdmin)
	lab := r.Group("/lab")
	lab.Get("/", h.Daftar)
	lab.Get("/:id", h.Detail)
	lab.Post("/", admin, h.Buat)
	lab.Put("/:id", admin, h.Ubah)
	lab.Delete("/:id", admin, h.Hapus)
}