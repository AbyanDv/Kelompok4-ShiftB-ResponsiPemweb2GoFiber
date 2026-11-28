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

type DivisiService struct {
	repo repository.DivisiRepository
}

func NewDivisiService(repo repository.DivisiRepository) *DivisiService {
	return &DivisiService{repo: repo}
}

func (s *DivisiService) List(p pagination.Params, search string) ([]model.Divisi, int64, error) {
	items, total, err := s.repo.List(p, search)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	return items, total, nil
}

func (s *DivisiService) Detail(id uint) (*model.Divisi, error) {
	divisi, err := s.repo.FindByID(id)
	if err != nil {
		return nil, mapDivisiError(err)
	}
	return divisi, nil
}

func (s *DivisiService) Create(nama, deskripsi string) (*model.Divisi, error) {
	divisi := &model.Divisi{
		Nama:      strings.TrimSpace(nama),
		Deskripsi: strings.TrimSpace(deskripsi),
	}

	if err := s.repo.Create(divisi); err != nil {
		return nil, mapDivisiError(err)
	}
	return divisi, nil
}

func (s *DivisiService) Update(id uint, nama, deskripsi string) (*model.Divisi, error) {
	divisi, err := s.repo.FindByID(id)
	if err != nil {
		return nil, mapDivisiError(err)
	}

	divisi.Nama = strings.TrimSpace(nama)
	divisi.Deskripsi = strings.TrimSpace(deskripsi)

	if err := s.repo.Update(divisi); err != nil {
		return nil, mapDivisiError(err)
	}
	return divisi, nil
}

func (s *DivisiService) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return mapDivisiError(err)
	}

	if err := s.repo.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) ||
			strings.Contains(strings.ToLower(err.Error()), "foreign key") {
			return apperror.Conflict("Divisi masih digunakan oleh pengurus atau kegiatan")
		}
		return apperror.Internal(err)
	}
	return nil
}

func mapDivisiError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperror.NotFound("Divisi tidak ditemukan")
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return apperror.Conflict("Nama divisi sudah digunakan")
	default:
		return apperror.Internal(err)
	}
}
