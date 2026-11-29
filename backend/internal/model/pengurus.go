package model

import "time"

type Pengurus struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;not null" json:"nama"`
	NIM       string    `gorm:"size:20;uniqueIndex;not null" json:"nim"`
	Jabatan   string    `gorm:"size:50;not null" json:"jabatan"`
	NoHP      string    `gorm:"size:20" json:"no_hp"`
	DivisiID  uint      `gorm:"not null;index" json:"divisi_id"`
	Divisi    Divisi    `gorm:"foreignKey:DivisiID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"divisi"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Pengurus) TableName() string {
	return "pengurus"
}

func init() {
	Register(&Pengurus{})
}
