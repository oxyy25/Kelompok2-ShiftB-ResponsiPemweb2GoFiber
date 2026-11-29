package main

import (
	"log"

	"github.com/gofiber/fiber/v3"

	"lab-booking/internal/config"
	"lab-booking/internal/middleware"
	"lab-booking/internal/model"
	"lab-booking/internal/response"
	"lab-booking/internal/router"
	"lab-booking/internal/seed"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi tidak valid: %v", err)
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatalf("gagal koneksi database: %v", err)
	}

	if err := config.Migrate(db,
		&model.User{},
		&model.Lab{},
		&model.Alat{},
		&model.Peminjaman{},
	); err != nil {
		log.Fatalf("migrasi gagal: %v", err)
	}

	if err := seed.Jalankan(db, cfg.SeedAdminEmail, cfg.SeedAdminPassword); err != nil {
		log.Fatalf("seed gagal: %v", err)
	}

	app := fiber.New(fiber.Config{
		AppName:      "Lab Booking API",
		ErrorHandler: response.ErrorHandler,
	})

	middleware.Setup(app, cfg)
	router.Setup(app, db, cfg)

	log.Printf("server berjalan di :%s (env=%s)", cfg.Port, cfg.AppEnv)
	log.Fatal(app.Listen(":" + cfg.Port))
}