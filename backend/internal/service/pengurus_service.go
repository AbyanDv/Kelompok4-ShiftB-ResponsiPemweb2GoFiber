package service

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"simorg/internal/apperror"
	"simorg/internal/model"
	"simorg/internal/pagination"
	"simorg/internal/repository"
)

type PengurusService struct {
	repo repository.PengurusRepository
	db   *gorm.DB
}

// Parameter db dipertahankan agar pembuatan service mengikuti pola routes pada §6.5.
func NewPengurusService(repo repository.PengurusRepository, db *gorm.DB) *PengurusService {
	return &PengurusService{repo: repo, db: db}
}

func (s *PengurusService) List(p pagination.Params, search string, divisiID uint) ([]model.Pengurus, int64, error) {
	items, total, err := s.repo.List(p, search, divisiID)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	return items, total, nil
}

func (s *PengurusService) Detail(id uint) (*model.Pengurus, error) {
	pengurus, err := s.repo.FindByID(id)
	if err != nil {
		return nil, mapPengurusError(err)
	}
	return pengurus, nil
}

func (s *PengurusService) Create(nama, nim, jabatan, noHP string, divisiID uint) (*model.Pengurus, error) {
	if err := s.cekDivisi(divisiID); err != nil {
		return nil, err
	}

	pengurus := &model.Pengurus{
		Nama:     strings.TrimSpace(nama),
		NIM:      strings.TrimSpace(nim),
		Jabatan:  strings.TrimSpace(jabatan),
		NoHP:     strings.TrimSpace(noHP),
		DivisiID: divisiID,
	}

	if err := s.repo.Create(pengurus); err != nil {
		return nil, mapPengurusError(err)
	}
	return pengurus, nil
}

func (s *PengurusService) Update(id uint, nama, nim, jabatan, noHP string, divisiID uint) (*model.Pengurus, error) {
	pengurus, err := s.repo.FindByID(id)
	if err != nil {
		return nil, mapPengurusError(err)
	}

	if err := s.cekDivisi(divisiID); err != nil {
		return nil, err
	}

	pengurus.Nama = strings.TrimSpace(nama)
	pengurus.NIM = strings.TrimSpace(nim)
	pengurus.Jabatan = strings.TrimSpace(jabatan)
	pengurus.NoHP = strings.TrimSpace(noHP)
	pengurus.DivisiID = divisiID

	if err := s.repo.Update(pengurus); err != nil {
		return nil, mapPengurusError(err)
	}
	return pengurus, nil
}

func (s *PengurusService) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return mapPengurusError(err)
	}
	if err := s.repo.Delete(id); err != nil {
		return mapPengurusError(err)
	}
	return nil
}

// cekDivisi mengubah divisi_id yang tidak ada menjadi error validasi 422.
func (s *PengurusService) cekDivisi(id uint) error {
	exists, err := s.repo.DivisiExists(id)
	if err != nil {
		return apperror.Internal(err)
	}
	if !exists {
		return apperror.Validation(map[string]string{"divisi_id": "divisi tidak ditemukan"})
	}
	return nil
}

func mapPengurusError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperror.NotFound("Pengurus tidak ditemukan")
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return apperror.Conflict("NIM sudah terdaftar")
	default:
		return apperror.Internal(err)
	}
}
