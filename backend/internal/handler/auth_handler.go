package handler

import (
	"github.com/gofiber/fiber/v3"

	"simorg/internal/middleware"
	"simorg/internal/response"
	"simorg/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type RegisterRequest struct {
	Nama     string `json:"nama" validate:"required,min=3,max=100"`
	Email    string `json:"email" validate:"required,email,max=100"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req RegisterRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	user, err := h.svc.Register(req.Nama, req.Email, req.Password)
	if err != nil {
		return err
	}

	return response.Created(c, "Registrasi berhasil", user)
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	result, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		return err
	}

	return response.OK(c, "Login berhasil", result)
}

func (h *AuthHandler) Profile(c fiber.Ctx) error {
	user, err := h.svc.Profile(middleware.CurrentUserID(c))
	if err != nil {
		return err
	}

	return response.OK(c, "Profil berhasil diambil", user)
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	return response.OK(c, "Logout berhasil. Hapus token di sisi klien.", nil)
}
