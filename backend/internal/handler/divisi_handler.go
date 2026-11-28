package handler

import (
	"github.com/gofiber/fiber/v3"

	"simorg/internal/pagination"
	"simorg/internal/response"
	"simorg/internal/service"
)

type DivisiHandler struct {
	svc *service.DivisiService
}

func NewDivisiHandler(svc *service.DivisiService) *DivisiHandler {
	return &DivisiHandler{svc: svc}
}

type DivisiRequest struct {
	Nama      string `json:"nama" validate:"required,min=3,max=100"`
	Deskripsi string `json:"deskripsi" validate:"omitempty,max=500"`
}

func (h *DivisiHandler) List(c fiber.Ctx) error {
	p := pagination.FromContext(c)
	items, total, err := h.svc.List(p, c.Query("search"))
	if err != nil {
		return err
	}

	return response.List(c, "Data divisi berhasil diambil", items, p.Meta(total))
}

func (h *DivisiHandler) Detail(c fiber.Ctx) error {
	id, err := ParseID(c)
	if err != nil {
		return err
	}

	divisi, err := h.svc.Detail(id)
	if err != nil {
		return err
	}

	return response.OK(c, "Detail divisi berhasil diambil", divisi)
}

func (h *DivisiHandler) Create(c fiber.Ctx) error {
	var req DivisiRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	divisi, err := h.svc.Create(req.Nama, req.Deskripsi)
	if err != nil {
		return err
	}

	return response.Created(c, "Divisi berhasil dibuat", divisi)
}

func (h *DivisiHandler) Update(c fiber.Ctx) error {
	id, err := ParseID(c)
	if err != nil {
		return err
	}

	var req DivisiRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	divisi, err := h.svc.Update(id, req.Nama, req.Deskripsi)
	if err != nil {
		return err
	}

	return response.OK(c, "Divisi berhasil diperbarui", divisi)
}

func (h *DivisiHandler) Delete(c fiber.Ctx) error {
	id, err := ParseID(c)
	if err != nil {
		return err
	}

	if err := h.svc.Delete(id); err != nil {
		return err
	}

	return response.OK(c, "Divisi berhasil dihapus", nil)
}
