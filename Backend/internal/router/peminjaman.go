package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"lab-booking/internal/handler"
	"lab-booking/internal/middleware"
	"lab-booking/internal/model"
	"lab-booking/internal/repository"
	"lab-booking/internal/service"
)

// RegisterPeminjaman dipanggil dengan grup yang sudah dilindungi RequireAuth.
// Aturan kepemilikan (mahasiswa hanya miliknya) ada di service; middleware
// Peran hanya dipakai untuk rute yang murni khusus admin.
func RegisterPeminjaman(r fiber.Router, db *gorm.DB) {
	repo := repository.NewPeminjamanRepository(db)
	svc := service.NewPeminjamanService(repo)
	h := handler.NewPeminjamanHandler(svc)
	admin := middleware.Peran(model.RoleAdmin)

	p := r.Group("/peminjaman")
	p.Get("/", h.Daftar)
	p.Get("/:id", h.Detail)
	p.Post("/", h.Buat)
	p.Put("/:id", h.Ubah)
	p.Patch("/:id/status", admin, h.UbahStatus) // middleware role SEBELUM handler
	p.Delete("/:id", h.Hapus)
}
