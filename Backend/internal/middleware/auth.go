package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"lab-booking/internal/config"
	"lab-booking/internal/response"
	"lab-booking/internal/util"
)

const (
	CtxUserID = "user_id"
	CtxRole   = "role"
)

func RequireAuth(cfg *config.Config) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			return response.Gagal(c, fiber.StatusUnauthorized, "Token tidak ditemukan", nil)
		}

		claims, err := util.ParseToken(cfg, strings.TrimSpace(parts[1]))
		if err != nil {
			return response.Gagal(c, fiber.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa", nil)
		}

		c.Locals(CtxUserID, claims.UserID)
		c.Locals(CtxRole, claims.Role)
		return c.Next()
	}
}

func UserID(c fiber.Ctx) uint {
	id, _ := c.Locals(CtxUserID).(uint)
	return id
}

func Role(c fiber.Ctx) string {
	r, _ := c.Locals(CtxRole).(string)
	return r
}