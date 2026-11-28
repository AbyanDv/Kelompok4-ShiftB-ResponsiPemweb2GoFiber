package pagination

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"simorg/internal/response"
)

type Params struct {
	Page   int
	Limit  int
	Offset int
}

const (
	defaultPage  = 1
	defaultLimit = 10
	maxLimit     = 100
)

// FromContext membaca page & limit dari query; nilai buruk memakai default.
func FromContext(c fiber.Ctx) Params {
	page := defaultPage
	if n, err := strconv.Atoi(c.Query("page")); err == nil && n >= 1 {
		page = n
	}

	limit := defaultLimit
	if n, err := strconv.Atoi(c.Query("limit")); err == nil && n >= 1 {
		limit = n
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	return Params{Page: page, Limit: limit, Offset: (page - 1) * limit}
}

func (p Params) Meta(total int64) response.Meta {
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(p.Limit) - 1) / int64(p.Limit))
	}
	return response.Meta{Page: p.Page, Limit: p.Limit, Total: total, TotalPages: totalPages}
}
