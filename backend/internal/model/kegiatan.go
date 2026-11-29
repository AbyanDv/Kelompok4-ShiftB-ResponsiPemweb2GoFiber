package model

import "time"

// Status kegiatan yang diizinkan pada request dan filter.
const (
	StatusRencana  = "rencana"
	StatusBerjalan = "berjalan"
	StatusSelesai  = "selesai"
	StatusBatal    = "batal"
)

// Kegiatan adalah catatan kegiatan organisasi yang dirujuk ke satu divisi.
type Kegiatan struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Judul      string    `gorm:"size:150;not null" json:"judul"`
	Deskripsi  string    `gorm:"type:text" json:"deskripsi"`
	Lokasi     string    `gorm:"size:150;not null" json:"lokasi"`
	Tanggal    time.Time `gorm:"type:date;not null" json:"tanggal"`
	Status     string    `gorm:"size:20;not null;default:rencana;index" json:"status"`
	DivisiID   uint      `gorm:"not null;index" json:"divisi_id"`
	Divisi     Divisi    `gorm:"foreignKey:DivisiID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"divisi"`
	DibuatOleh uint      `gorm:"not null" json:"dibuat_oleh"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Kegiatan) TableName() string {
	return "kegiatan"
}

func init() {
	Register(&Kegiatan{})
}
