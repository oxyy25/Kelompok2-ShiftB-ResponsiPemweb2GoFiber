package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"lab-booking/internal/config"
	"lab-booking/internal/handler"
	"lab-booking/internal/middleware"
	"lab-booking/internal/repository"
	"lab-booking/internal/service"
)

func Setup(app *fiber.App, db *gorm.DB, cfg *config.Config) {
	api := app.Group("/api")

	api.Get("/status", handler.Status)

	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo, cfg)
	authH := handler.NewAuthHandler(authSvc)

	api.Post("/auth/register", authH.Register)
	api.Post("/auth/login", authH.Login)

	protected := api.Group("", middleware.RequireAuth(cfg))
	protected.Get("/auth/profil", authH.Profil)
	protected.Put("/auth/profil", authH.UbahProfil)

	RegisterLab(protected, db)
	RegisterAlat(protected, db)
	RegisterPeminjaman(protected, db)
}