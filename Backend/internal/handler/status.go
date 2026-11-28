package handler

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"lab-booking/internal/response"
)

func Status(c fiber.Ctx) error {
	return response.Sukses(c, fiber.StatusOK, "API berjalan", fiber.Map{
		"status": "ok",
		"waktu":  time.Now().Format(time.RFC3339),
	})
}