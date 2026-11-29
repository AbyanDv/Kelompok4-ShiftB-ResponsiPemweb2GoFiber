package repository

import (
	"strings"

	"gorm.io/gorm"

	"simorg/internal/model"
	"simorg/internal/pagination"
)

// KegiatanRepository menyimpan seluruh query GORM untuk resource kegiatan.
type KegiatanRepository interface {
	List(p pagination.Params, search, status string, divisiID uint) ([]model.Kegiatan, int64, error)
	FindByID(id uint) (*model.Kegiatan, error)
	Create(kegiatan *model.Kegiatan) error
	Update(kegiatan *model.Kegiatan) error
	Delete(id uint) error
	DivisiExists(id uint) (bool, error)
}

type kegiatanRepository struct {
	db *gorm.DB
}

func NewKegiatanRepository(db *gorm.DB) KegiatanRepository {
	return &kegiatanRepository{db: db}
}

func (r *kegiatanRepository) List(p pagination.Params, search, status string, divisiID uint) ([]model.Kegiatan, int64, error) {
	var items []model.Kegiatan
	var total int64

	q := r.db.Model(&model.Kegiatan{})
	if s := strings.TrimSpace(search); s != "" {
		// Kurung menjaga OR pada pencarian tidak mengalahkan filter status/divisi.
		q = q.Where("(LOWER(judul) LIKE LOWER(?) OR LOWER(lokasi) LIKE LOWER(?))", "%"+s+"%", "%"+s+"%")
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if divisiID > 0 {
		q = q.Where("divisi_id = ?", divisiID)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Preload("Divisi").Order("tanggal DESC, id DESC").Limit(p.Limit).Offset(p.Offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *kegiatanRepository) FindByID(id uint) (*model.Kegiatan, error) {
	var kegiatan model.Kegiatan
	if err := r.db.Preload("Divisi").First(&kegiatan, id).Error; err != nil {
		return nil, err
	}
	return &kegiatan, nil
}

func (r *kegiatanRepository) Create(kegiatan *model.Kegiatan) error {
	if err := r.db.Create(kegiatan).Error; err != nil {
		return err
	}
	return r.reload(kegiatan)
}

func (r *kegiatanRepository) Update(kegiatan *model.Kegiatan) error {
	// Map dipakai agar deskripsi kosong tetap ikut tersimpan; dibuat_oleh sengaja tidak diubah.
	if err := r.db.Model(&model.Kegiatan{}).Where("id = ?", kegiatan.ID).Updates(map[string]any{
		"judul":     kegiatan.Judul,
		"deskripsi": kegiatan.Deskripsi,
		"lokasi":    kegiatan.Lokasi,
		"tanggal":   kegiatan.Tanggal,
		"status":    kegiatan.Status,
		"divisi_id": kegiatan.DivisiID,
	}).Error; err != nil {
		return err
	}
	return r.reload(kegiatan)
}

func (r *kegiatanRepository) Delete(id uint) error {
	return r.db.Delete(&model.Kegiatan{}, id).Error
}

func (r *kegiatanRepository) DivisiExists(id uint) (bool, error) {
	var total int64
	if err := r.db.Model(&model.Divisi{}).Where("id = ?", id).Count(&total).Error; err != nil {
		return false, err
	}
	return total > 0, nil
}

// reload memuat ulang baris beserta relasi Divisi untuk respons create/update.
func (r *kegiatanRepository) reload(kegiatan *model.Kegiatan) error {
	return r.db.Preload("Divisi").First(kegiatan, kegiatan.ID).Error
}
