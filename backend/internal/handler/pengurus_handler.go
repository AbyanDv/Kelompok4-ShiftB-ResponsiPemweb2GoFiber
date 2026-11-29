package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"simorg/internal/apperror"
	"simorg/internal/pagination"
	"simorg/internal/response"
	"simorg/internal/service"
)

type PengurusHandler struct {
	svc *service.PengurusService
}

func NewPengurusHandler(svc *service.PengurusService) *PengurusHandler {
	return &PengurusHandler{svc: svc}
}

type PengurusRequest struct {
	Nama     string `json:"nama" validate:"required,min=3,max=100"`
	NIM      string `json:"nim" validate:"required,min=5,max=20"`
	Jabatan  string `json:"jabatan" validate:"required,max=50"`
	NoHP     string `json:"no_hp" validate:"omitempty,numeric,min=8,max=20"`
	DivisiID uint   `json:"divisi_id" validate:"required,gt=0"`
}

func (h *PengurusHandler) List(c fiber.Ctx) error {
	p := pagination.FromContext(c)

	var divisiID uint
	if raw := c.Query("divisi_id"); raw != "" {
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return apperror.BadRequest("divisi_id tidak valid")
		}
		divisiID = uint(n)
	}

	items, total, err := h.svc.List(p, c.Query("search"), divisiID)
	if err != nil {
		return err
	}

	return response.List(c, "Data pengurus berhasil diambil", items, p.Meta(total))
}

func (h *PengurusHandler) Detail(c fiber.Ctx) error {
	id, err := ParseID(c)
	if err != nil {
		return err
	}

	pengurus, err := h.svc.Detail(id)
	if err != nil {
		return err
	}

	return response.OK(c, "Detail pengurus berhasil diambil", pengurus)
}

func (h *PengurusHandler) Create(c fiber.Ctx) error {
	var req PengurusRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	pengurus, err := h.svc.Create(req.Nama, req.NIM, req.Jabatan, req.NoHP, req.DivisiID)
	if err != nil {
		return err
	}

	return response.Created(c, "Pengurus berhasil dibuat", pengurus)
}

func (h *PengurusHandler) Update(c fiber.Ctx) error {
	id, err := ParseID(c)
	if err != nil {
		return err
	}

	var req PengurusRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	pengurus, err := h.svc.Update(id, req.Nama, req.NIM, req.Jabatan, req.NoHP, req.DivisiID)
	if err != nil {
		return err
	}

	return response.OK(c, "Pengurus berhasil diperbarui", pengurus)
}

func (h *PengurusHandler) Delete(c fiber.Ctx) error {
	id, err := ParseID(c)
	if err != nil {
		return err
	}

	if err := h.svc.Delete(id); err != nil {
		return err
	}

	return response.OK(c, "Pengurus berhasil dihapus", nil)
}
