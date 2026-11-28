package response

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
)

var pesanDefault = map[int]string{
	fiber.StatusBadRequest:            "Request tidak dapat dibaca",
	fiber.StatusUnauthorized:          "Tidak terautentikasi",
	fiber.StatusForbidden:             "Anda tidak berhak mengakses sumber daya ini",
	fiber.StatusNotFound:              "Rute atau data tidak ditemukan",
	fiber.StatusMethodNotAllowed:      "Method tidak diizinkan",
	fiber.StatusConflict:              "Terjadi konflik data",
	fiber.StatusRequestEntityTooLarge: "Ukuran request terlalu besar",
}

func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	pesan := "Terjadi kesalahan pada server"

	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
		if code < 500 {
			pesan = fe.Message
			if p, ok := pesanDefault[code]; ok && (pesan == "" || pesan == statusText(code)) {
				pesan = p
			}
		}
	}

	if code >= 500 {
		log.Printf("[ERROR] %s %s: %v", c.Method(), c.Path(), err)
	}

	return Gagal(c, code, pesan, nil)
}

func statusText(code int) string {
	return fiber.NewError(code).Message
}