package middleware

import (
	"github.com/gofiber/fiber/v3"

	"simorg/internal/apperror"
)

// HanyaPeran membatasi akses berdasarkan role.
// Penting: middleware ini harus ditulis SEBELUM handler pada definisi rute,
// karena Fiber v3 menjalankan handler sesuai urutan penulisan.
func HanyaPeran(roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		role := CurrentRole(c)
		for _, allowed := range roles {
			if role == allowed {
				return c.Next()
			}
		}
		return apperror.Forbidden("Anda tidak memiliki akses ke sumber daya ini")
	}
}
