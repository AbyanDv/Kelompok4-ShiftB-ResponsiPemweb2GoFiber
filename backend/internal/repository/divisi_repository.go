package repository

import (
	"strings"

	"gorm.io/gorm"

	"simorg/internal/model"
	"simorg/internal/pagination"
)

type DivisiRepository interface {
	List(p pagination.Params, search string) ([]model.Divisi, int64, error)
	FindByID(id uint) (*model.Divisi, error)
	Create(divisi *model.Divisi) error
	Update(divisi *model.Divisi) error
	Delete(id uint) error
}

type divisiRepository struct {
	db *gorm.DB
}

func NewDivisiRepository(db *gorm.DB) DivisiRepository {
	return &divisiRepository{db: db}
}

func (r *divisiRepository) List(p pagination.Params, search string) ([]model.Divisi, int64, error) {
	var items []model.Divisi
	var total int64

	q := r.db.Model(&model.Divisi{})
	if s := strings.TrimSpace(search); s != "" {
		q = q.Where("LOWER(nama) LIKE LOWER(?)", "%"+s+"%")
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Order("id DESC").Limit(p.Limit).Offset(p.Offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *divisiRepository) FindByID(id uint) (*model.Divisi, error) {
	var divisi model.Divisi
	if err := r.db.First(&divisi, id).Error; err != nil {
		return nil, err
	}
	return &divisi, nil
}

func (r *divisiRepository) Create(divisi *model.Divisi) error {
	return r.db.Create(divisi).Error
}

func (r *divisiRepository) Update(divisi *model.Divisi) error {
	return r.db.Save(divisi).Error
}

func (r *divisiRepository) Delete(id uint) error {
	return r.db.Delete(&model.Divisi{}, id).Error
}
