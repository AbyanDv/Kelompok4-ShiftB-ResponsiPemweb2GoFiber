package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"simorg/internal/apperror"
	"simorg/internal/validation"
)

// ParseID membaca parameter rute :id dan memastikan berupa angka lebih dari 0.
func ParseID(c fiber.Ctx) (uint, error) {
	n, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || n == 0 {
		return 0, apperror.BadRequest("ID tidak valid")
	}
	return uint(n), nil
}

// BindAndValidate mengurai body JSON lalu memvalidasi struct-nya.
func BindAndValidate(c fiber.Ctx, dst any) error {
	if err := c.Bind().Body(dst); err != nil {
		return apperror.BadRequest("Format body request tidak valid")
	}
	return validation.Struct(dst)
}
