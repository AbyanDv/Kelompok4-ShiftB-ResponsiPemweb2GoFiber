package middleware

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"

	"simorg/internal/apperror"
	"simorg/internal/response"
)

// ErrorHandler memetakan semua error ke format respons yang konsisten.
func ErrorHandler(c fiber.Ctx, err error) error {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		if appErr.Status >= 500 {
			log.Printf("error internal: %v", appErr.Unwrap())
		}
		return response.Fail(c, appErr.Status, appErr.Message, appErr.Errors)
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return response.Fail(c, fiberErr.Code, pesanStatus(fiberErr.Code), nil)
	}

	log.Printf("error tidak tertangani: %v", err)
	return response.Fail(c, fiber.StatusInternalServerError, "Terjadi kesalahan pada server", nil)
}

func pesanStatus(code int) string {
	switch code {
	case fiber.StatusBadRequest:
		return "Permintaan tidak valid"
	case fiber.StatusUnauthorized:
		return "Tidak terautentikasi"
	case fiber.StatusForbidden:
		return "Akses ditolak"
	case fiber.StatusNotFound:
		return "Endpoint tidak ditemukan"
	case fiber.StatusMethodNotAllowed:
		return "Method tidak diizinkan"
	case fiber.StatusConflict:
		return "Terjadi konflik data"
	case fiber.StatusUnprocessableEntity:
		return "Validasi gagal"
	}

	if code >= 500 {
		return "Terjadi kesalahan pada server"
	}
	return "Permintaan tidak dapat diproses"
}
