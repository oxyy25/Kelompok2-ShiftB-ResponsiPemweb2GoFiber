package response

import "github.com/gofiber/fiber/v3"

type Meta struct {
	Page         int   `json:"page"`
	Limit        int   `json:"limit"`
	Total        int64 `json:"total"`
	TotalHalaman int   `json:"total_halaman"`
}

type body struct {
	Sukses bool              `json:"sukses"`
	Pesan  string            `json:"pesan"`
	Data   any               `json:"data,omitempty"`
	Meta   *Meta             `json:"meta,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
}

func Sukses(c fiber.Ctx, code int, pesan string, data any) error {
	return c.Status(code).JSON(body{Sukses: true, Pesan: pesan, Data: data})
}

func SuksesList(c fiber.Ctx, pesan string, data any, meta Meta) error {
	return c.Status(fiber.StatusOK).JSON(body{Sukses: true, Pesan: pesan, Data: data, Meta: &meta})
}

func Gagal(c fiber.Ctx, code int, pesan string, errs map[string]string) error {
	return c.Status(code).JSON(body{Sukses: false, Pesan: pesan, Errors: errs})
}