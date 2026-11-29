package database

import (
	"errors"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"simorg/internal/auth"
	"simorg/internal/config"
	"simorg/internal/model"
)

// Connect membuka koneksi database sesuai driver pada konfigurasi.
func Connect(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch cfg.DB.Driver {
	case "postgres":
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
			cfg.DB.Host, cfg.DB.User, cfg.DB.Password, cfg.DB.Name, cfg.DB.Port, cfg.DB.SSLMode,
		)
		dialector = postgres.Open(dsn)
	default:
		dsn := fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=UTC",
			cfg.DB.User, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.Name,
		)
		dialector = mysql.Open(dsn)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		TranslateError: true,
		Logger:         logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	return db, nil
}

// Migrate membuat/menyesuaikan tabel untuk semua model terdaftar.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(model.Registered()...)
}

// SeedUsers membuat akun admin & user demo bila belum ada (idempoten).
func SeedUsers(db *gorm.DB, cfg *config.Config) error {
	seeds := []struct {
		user config.SeedUser
		role string
	}{
		{cfg.Admin, model.RoleAdmin},
		{cfg.DemoUser, model.RoleUser},
	}

	for _, s := range seeds {
		if s.user.Email == "" || s.user.Password == "" {
			continue
		}

		var count int64
		if err := db.Model(&model.User{}).Where("email = ?", s.user.Email).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}

		hash, err := auth.HashPassword(s.user.Password)
		if err != nil {
			return err
		}

		user := model.User{
			Nama:     s.user.Nama,
			Email:    s.user.Email,
			Password: hash,
			Role:     s.role,
		}
		if err := db.Create(&user).Error; err != nil {
			log.Printf("gagal seed user %s: %v", s.user.Email, err)
			return err
		}
	}

	return nil
}

// SeedDemoData menambah contoh divisi, pengurus, dan kegiatan (idempoten).
func SeedDemoData(db *gorm.DB, cfg *config.Config) error {
	divisi := map[string]*model.Divisi{}
	for _, nama := range []string{"Humas", "Acara", "Keuangan"} {
		var d model.Divisi
		err := db.Where("nama = ?", nama).First(&d).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			d = model.Divisi{Nama: nama, Deskripsi: "Divisi contoh " + nama}
			if err := db.Create(&d).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		divisi[nama] = &d
	}

	var admin model.User
	if err := db.Where("email = ?", cfg.Admin.Email).First(&admin).Error; err != nil {
		return err
	}

	pengurus := []struct {
		Nama    string
		NIM     string
		Jabatan string
		Divisi  string
	}{
		{"Siti Aminah", "DEMO001", "Ketua", "Humas"},
		{"Budi Santoso", "DEMO002", "Sekretaris", "Acara"},
		{"Rina Wati", "DEMO003", "Bendahara", "Keuangan"},
	}
	for _, p := range pengurus {
		var count int64
		if err := db.Model(&model.Pengurus{}).Where("nim = ?", p.NIM).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if err := db.Create(&model.Pengurus{
			Nama: p.Nama, NIM: p.NIM, Jabatan: p.Jabatan,
			DivisiID: divisi[p.Divisi].ID,
		}).Error; err != nil {
			return err
		}
	}

	kegiatan := []struct {
		Judul   string
		Lokasi  string
		Tanggal time.Time
		Status  string
		Divisi  string
	}{
		{"Rapat Pleno Bulanan", "Aula Utama", time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC), "rencana", "Humas"},
		{"Bakti Sosial", "Lapangan Desa", time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), "rencana", "Acara"},
		{"Laporan Keuangan", "Ruang Rapat", time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC), "selesai", "Keuangan"},
	}
	for _, k := range kegiatan {
		var count int64
		if err := db.Model(&model.Kegiatan{}).Where("judul = ?", k.Judul).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if err := db.Create(&model.Kegiatan{
			Judul: k.Judul, Lokasi: k.Lokasi, Tanggal: k.Tanggal, Status: k.Status,
			DivisiID: divisi[k.Divisi].ID, DibuatOleh: admin.ID,
		}).Error; err != nil {
			return err
		}
	}

	return nil
}
