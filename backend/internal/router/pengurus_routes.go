package router

import (
	"github.com/gofiber/fiber/v3"

	"simorg/internal/handler"
	"simorg/internal/middleware"
	"simorg/internal/model"
	"simorg/internal/repository"
	"simorg/internal/service"
)

func init() {
	Register(func(api fiber.Router, d Deps) {
		repo := repository.NewPengurusRepository(d.DB)
		svc := service.NewPengurusService(repo, d.DB)
		h := handler.NewPengurusHandler(svc)

		g := api.Group("/pengurus", middleware.Auth(d.Cfg))
		g.Get("/", h.List)
		g.Get("/:id", h.Detail)
		// Penting: role diperiksa SEBELUM handler (urutan Fiber v3).
		g.Post("/", middleware.HanyaPeran(model.RoleAdmin), h.Create)
		g.Put("/:id", middleware.HanyaPeran(model.RoleAdmin), h.Update)
		g.Delete("/:id", middleware.HanyaPeran(model.RoleAdmin), h.Delete)
	})
}
