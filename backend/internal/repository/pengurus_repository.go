package repository

import (
	"strings"

	"gorm.io/gorm"

	"simorg/internal/model"
	"simorg/internal/pagination"
)

type PengurusRepository interface {
	List(p pagination.Params, search string, divisiID uint) ([]model.Pengurus, int64, error)
	FindByID(id uint) (*model.Pengurus, error)
	Create(pengurus *model.Pengurus) error
	Update(pengurus *model.Pengurus) error
	Delete(id uint) error
	DivisiExists(id uint) (bool, error)
}

type pengurusRepository struct {
	db *gorm.DB
}

func NewPengurusRepository(db *gorm.DB) PengurusRepository {
	return &pengurusRepository{db: db}
}

func (r *pengurusRepository) List(p pagination.Params, search string, divisiID uint) ([]model.Pengurus, int64, error) {
	var items []model.Pengurus
	var total int64

	q := r.db.Model(&model.Pengurus{})
	if s := strings.TrimSpace(search); s != "" {
		// Kurung menjaga OR pada pencarian tidak mengalahkan filter divisi_id.
		q = q.Where("(LOWER(nama) LIKE LOWER(?) OR LOWER(nim) LIKE LOWER(?))", "%"+s+"%", "%"+s+"%")
	}
	if divisiID > 0 {
		q = q.Where("divisi_id = ?", divisiID)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Preload("Divisi").Order("id DESC").Limit(p.Limit).Offset(p.Offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *pengurusRepository) FindByID(id uint) (*model.Pengurus, error) {
	var pengurus model.Pengurus
	if err := r.db.Preload("Divisi").First(&pengurus, id).Error; err != nil {
		return nil, err
	}
	return &pengurus, nil
}

func (r *pengurusRepository) Create(pengurus *model.Pengurus) error {
	if err := r.db.Create(pengurus).Error; err != nil {
		return err
	}
	return r.reload(pengurus)
}

func (r *pengurusRepository) Update(pengurus *model.Pengurus) error {
	// Map dipakai agar field kosong seperti no_hp tetap ikut tersimpan.
	if err := r.db.Model(&model.Pengurus{}).Where("id = ?", pengurus.ID).Updates(map[string]any{
		"nama":      pengurus.Nama,
		"nim":       pengurus.NIM,
		"jabatan":   pengurus.Jabatan,
		"no_hp":     pengurus.NoHP,
		"divisi_id": pengurus.DivisiID,
	}).Error; err != nil {
		return err
	}
	return r.reload(pengurus)
}

func (r *pengurusRepository) Delete(id uint) error {
	return r.db.Delete(&model.Pengurus{}, id).Error
}

func (r *pengurusRepository) DivisiExists(id uint) (bool, error) {
	var total int64
	if err := r.db.Model(&model.Divisi{}).Where("id = ?", id).Count(&total).Error; err != nil {
		return false, err
	}
	return total > 0, nil
}

// reload memuat ulang baris beserta relasi Divisi untuk respons create/update.
func (r *pengurusRepository) reload(pengurus *model.Pengurus) error {
	return r.db.Preload("Divisi").First(pengurus, pengurus.ID).Error
}
