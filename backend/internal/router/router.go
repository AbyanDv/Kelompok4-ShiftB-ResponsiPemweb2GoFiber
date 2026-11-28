package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"simorg/internal/config"
)

// Deps berisi dependensi yang dibutuhkan seluruh rute.
type Deps struct {
	DB  *gorm.DB
	Cfg *config.Config
}

var registrars []func(api fiber.Router, d Deps)

// Register mendaftarkan fungsi rute. Dipanggil di init() tiap *_routes.go.
func Register(fn func(api fiber.Router, d Deps)) {
	registrars = append(registrars, fn)
}

func registerAll(api fiber.Router, d Deps) {
	for _, fn := range registrars {
		fn(api, d)
	}
}
