package router

import (
	"github.com/gofiber/fiber/v3"

	"simorg/internal/handler"
	"simorg/internal/middleware"
	"simorg/internal/repository"
	"simorg/internal/service"
)

func init() {
	Register(func(api fiber.Router, d Deps) {
		repo := repository.NewUserRepository(d.DB)
		svc := service.NewAuthService(repo, d.Cfg)
		h := handler.NewAuthHandler(svc)

		auth := api.Group("/auth")
		auth.Post("/register", h.Register)
		auth.Post("/login", h.Login)
		auth.Get("/profile", middleware.Auth(d.Cfg), h.Profile)
		auth.Post("/logout", middleware.Auth(d.Cfg), h.Logout)
	})
}
