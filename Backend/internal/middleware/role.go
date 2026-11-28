package middleware

import (
	"slices"

	"github.com/gofiber/fiber/v3"

	"lab-booking/internal/response"
)


func Peran(roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if !slices.Contains(roles, Role(c)) {
			return response.Gagal(c, fiber.StatusForbidden, "Anda tidak berhak melakukan aksi ini", nil)
		}
		return c.Next()
	}
}