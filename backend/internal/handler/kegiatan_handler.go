package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"simorg/internal/apperror"
	"simorg/internal/middleware"
	"simorg/internal/model"
	"simorg/internal/pagination"
	"simorg/internal/response"
	"simorg/internal/service"
)

type KegiatanHandler struct {
	svc *service.KegiatanService
}

func NewKegiatanHandler(svc *service.KegiatanService) *KegiatanHandler {
	return &KegiatanHandler{svc: svc}
}

type KegiatanRequest struct {
	Judul     string `json:"judul" validate:"required,min=3,max=150"`
	Deskripsi string `json:"deskripsi" validate:"omitempty,max=1000"`
	Lokasi    string `json:"lokasi" validate:"required,max=150"`
	Tanggal   string `json:"tanggal" validate:"required,datetime=2006-01-02"`
	Status    string `json:"status" validate:"required,oneof=rencana berjalan selesai batal"`
	DivisiID  uint   `json:"divisi_id" validate:"required,gt=0"`
}

func (h *KegiatanHandler) List(c fiber.Ctx) error {
	p := pagination.FromContext(c)

	var divisiID uint
	if raw := c.Query("divisi_id"); raw != "" {
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return apperror.BadRequest("divisi_id tidak valid")
		}
		divisiID = uint(n)
	}

	status := c.Query("status")
	if status != "" && !statusKegiatanValid(status) {
		return apperror.Validation(map[string]string{
			"status": "harus salah satu dari: rencana berjalan selesai batal",
		})
	}

	items, total, err := h.svc.List(p, c.Query("search"), status, divisiID)
	if err != nil {
		return err
	}

	return response.List(c, "Data kegiatan berhasil diambil", items, p.Meta(total))
}

func (h *KegiatanHandler) Detail(c fiber.Ctx) error {
	id, err := ParseID(c)
	if err != nil {
		return err
	}

	kegiatan, err := h.svc.Detail(id)
	if err != nil {
		return err
	}

	return response.OK(c, "Detail kegiatan berhasil diambil", kegiatan)
}

func (h *KegiatanHandler) Create(c fiber.Ctx) error {
	var req KegiatanRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	kegiatan, err := h.svc.Create(inputKegiatan(req), middleware.CurrentUserID(c))
	if err != nil {
		return err
	}

	return response.Created(c, "Kegiatan berhasil dibuat", kegiatan)
}

func (h *KegiatanHandler) Update(c fiber.Ctx) error {
	id, err := ParseID(c)
	if err != nil {
		return err
	}

	var req KegiatanRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	kegiatan, err := h.svc.Update(id, inputKegiatan(req))
	if err != nil {
		return err
	}

	return response.OK(c, "Kegiatan berhasil diperbarui", kegiatan)
}

func (h *KegiatanHandler) Delete(c fiber.Ctx) error {
	id, err := ParseID(c)
	if err != nil {
		return err
	}

	if err := h.svc.Delete(id); err != nil {
		return err
	}

	return response.OK(c, "Kegiatan berhasil dihapus", nil)
}

func inputKegiatan(req KegiatanRequest) service.KegiatanInput {
	return service.KegiatanInput{
		Judul:     req.Judul,
		Deskripsi: req.Deskripsi,
		Lokasi:    req.Lokasi,
		Tanggal:   req.Tanggal,
		Status:    req.Status,
		DivisiID:  req.DivisiID,
	}
}

func statusKegiatanValid(status string) bool {
	switch status {
	case model.StatusRencana, model.StatusBerjalan, model.StatusSelesai, model.StatusBatal:
		return true
	default:
		return false
	}
}
