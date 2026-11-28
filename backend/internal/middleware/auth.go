package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"simorg/internal/apperror"
	"simorg/internal/auth"
	"simorg/internal/config"
)

// Auth memvalidasi Bearer token lalu menyimpan user_id & role di Locals.
func Auth(cfg *config.Config) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" {
			return apperror.Unauthorized("Token tidak ditemukan")
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			return apperror.Unauthorized("Token tidak ditemukan")
		}

		claims, err := auth.ParseToken(strings.TrimSpace(parts[1]), cfg.JWTSecret)
		if err != nil {
			return apperror.Unauthorized("Token tidak valid atau sudah kedaluwarsa")
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

// CurrentUserID mengambil user id dari Locals; 0 bila tidak ada.
func CurrentUserID(c fiber.Ctx) uint {
	if v, ok := c.Locals("user_id").(uint); ok {
		return v
	}
	return 0
}

// CurrentRole mengambil role dari Locals; string kosong bila tidak ada.
func CurrentRole(c fiber.Ctx) string {
	if v, ok := c.Locals("role").(string); ok {
		return v
	}
	return ""
}
