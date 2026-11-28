package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"lab-booking/internal/config"
	"lab-booking/internal/handler"
	"lab-booking/internal/middleware"
)

func Setup(app *fiber.App, db *gorm.DB, cfg *config.Config) {
	api := app.Group("/api")

	api.Get("/status", handler.Status)

	authH := handler.NewAuthHandler(db, cfg)
	api.Post("/auth/register", authH.Register)
	api.Post("/auth/login", authH.Login)

	protected := api.Group("", middleware.RequireAuth(cfg))
	protected.Get("/auth/profil", authH.Profil)
	protected.Put("/auth/profil", authH.UbahProfil)
}