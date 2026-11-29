package service

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"simorg/internal/apperror"
	"simorg/internal/model"
	"simorg/internal/pagination"
	"simorg/internal/repository"
)

// KegiatanInput adalah data kegiatan yang sudah lolos validasi handler.
type KegiatanInput struct {
	Judul     string
	Deskripsi string
	Lokasi    string
	Tanggal   string
	Status    string
	DivisiID  uint
}

type KegiatanService struct {
	repo repository.KegiatanRepository
	db   *gorm.DB
}

// Parameter db dipertahankan agar pembuatan service mengikuti pola routes pada §6.5.
func NewKegiatanService(repo repository.KegiatanRepository, db *gorm.DB) *KegiatanService {
	return &KegiatanService{repo: repo, db: db}
}

func (s *KegiatanService) List(p pagination.Params, search, status string, divisiID uint) ([]model.Kegiatan, int64, error) {
	items, total, err := s.repo.List(p, search, status, divisiID)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	return items, total, nil
}

func (s *KegiatanService) Detail(id uint) (*model.Kegiatan, error) {
	kegiatan, err := s.repo.FindByID(id)
	if err != nil {
		return nil, mapKegiatanError(err)
	}
	return kegiatan, nil
}

func (s *KegiatanService) Create(in KegiatanInput, userID uint) (*model.Kegiatan, error) {
	if err := s.cekDivisi(in.DivisiID); err != nil {
		return nil, err
	}
	tanggal, err := parseTanggalKegiatan(in.Tanggal)
	if err != nil {
		return nil, err
	}

	kegiatan := &model.Kegiatan{
		Judul:      strings.TrimSpace(in.Judul),
		Deskripsi:  strings.TrimSpace(in.Deskripsi),
		Lokasi:     strings.TrimSpace(in.Lokasi),
		Tanggal:    tanggal,
		Status:     strings.TrimSpace(in.Status),
		DivisiID:   in.DivisiID,
		DibuatOleh: userID,
	}

	if err := s.repo.Create(kegiatan); err != nil {
		return nil, mapKegiatanError(err)
	}
	return kegiatan, nil
}

func (s *KegiatanService) Update(id uint, in KegiatanInput) (*model.Kegiatan, error) {
	kegiatan, err := s.repo.FindByID(id)
	if err != nil {
		return nil, mapKegiatanError(err)
	}

	if err := s.cekDivisi(in.DivisiID); err != nil {
		return nil, err
	}
	tanggal, err := parseTanggalKegiatan(in.Tanggal)
	if err != nil {
		return nil, err
	}

	kegiatan.Judul = strings.TrimSpace(in.Judul)
	kegiatan.Deskripsi = strings.TrimSpace(in.Deskripsi)
	kegiatan.Lokasi = strings.TrimSpace(in.Lokasi)
	kegiatan.Tanggal = tanggal
	kegiatan.Status = strings.TrimSpace(in.Status)
	kegiatan.DivisiID = in.DivisiID
	// DibuatOleh sengaja tidak diubah saat update.

	if err := s.repo.Update(kegiatan); err != nil {
		return nil, mapKegiatanError(err)
	}
	return kegiatan, nil
}

func (s *KegiatanService) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return mapKegiatanError(err)
	}
	if err := s.repo.Delete(id); err != nil {
		return mapKegiatanError(err)
	}
	return nil
}

// cekDivisi mengubah divisi_id yang tidak ada menjadi error validasi 422.
func (s *KegiatanService) cekDivisi(id uint) error {
	exists, err := s.repo.DivisiExists(id)
	if err != nil {
		return apperror.Internal(err)
	}
	if !exists {
		return apperror.Validation(map[string]string{"divisi_id": "divisi tidak ditemukan"})
	}
	return nil
}

// parseTanggalKegiatan memastikan tanggal berformat YYYY-MM-DD.
func parseTanggalKegiatan(value string) (time.Time, error) {
	tanggal, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, apperror.Validation(map[string]string{"tanggal": "format tanggal harus YYYY-MM-DD"})
	}
	return tanggal, nil
}

func mapKegiatanError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperror.NotFound("Kegiatan tidak ditemukan")
	default:
		return apperror.Internal(err)
	}
}
