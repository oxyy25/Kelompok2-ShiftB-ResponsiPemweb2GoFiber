package util

import (
	"math"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"lab-booking/internal/response"
)

const (
	defaultLimit = 10
	maxLimit     = 100
)

type Page struct {
	Page   int
	Limit  int
	Offset int
}

func ParsePagination(c fiber.Ctx) (Page, error) {
	page, err := parsePositive(c.Query("page"), 1)
	if err != nil {
		return Page{}, fiber.NewError(fiber.StatusBadRequest, "parameter page tidak valid")
	}
	limit, err := parsePositive(c.Query("limit"), defaultLimit)
	if err != nil {
		return Page{}, fiber.NewError(fiber.StatusBadRequest, "parameter limit tidak valid")
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return Page{Page: page, Limit: limit, Offset: (page - 1) * limit}, nil
}

func NewMeta(p Page, total int64) response.Meta {
	return response.Meta{
		Page:         p.Page,
		Limit:        p.Limit,
		Total:        total,
		TotalHalaman: int(math.Ceil(float64(total) / float64(p.Limit))),
	}
}

func parsePositive(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, fiber.ErrBadRequest
	}
	return n, nil
}