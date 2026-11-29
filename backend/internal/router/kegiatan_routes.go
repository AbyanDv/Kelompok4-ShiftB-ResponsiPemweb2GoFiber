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
		repo := repository.NewKegiatanRepository(d.DB)
		svc := service.NewKegiatanService(repo, d.DB)
		h := handler.NewKegiatanHandler(svc)

		g := api.Group("/kegiatan", middleware.Auth(d.Cfg))
		g.Get("/", h.List)
		g.Get("/:id", h.Detail)
		// User biasa boleh menambah & mengubah kegiatan.
		g.Post("/", h.Create)
		g.Put("/:id", h.Update)
		// Penting: role diperiksa SEBELUM handler (urutan Fiber v3).
		g.Delete("/:id", middleware.HanyaPeran(model.RoleAdmin), h.Delete)
	})
}
