package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"simorg/internal/middleware"
	"simorg/internal/response"
)

// NewApp merakit aplikasi Fiber beserta middleware global dan seluruh rute.
func NewApp(d Deps) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		AppName:      "SIMORG API",
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: d.Cfg.CORSOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	app.Get("/api/status", func(c fiber.Ctx) error {
		return response.OK(c, "API berjalan", fiber.Map{
			"status": "ok",
			"env":    d.Cfg.AppEnv,
		})
	})

	api := app.Group("/api")
	registerAll(api, d)

	return app
}
