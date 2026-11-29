package database_test

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"simorg/internal/config"
	"simorg/internal/database"
	"simorg/internal/model"
)

func TestSeedDemoDataIdempoten(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:seed_demo?mode=memory&cache=shared"), &gorm.Config{
		TranslateError: true,
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("gagal membuka sqlite: %v", err)
	}

	cfg := &config.Config{
		Admin: config.SeedUser{Nama: "Administrator", Email: "admin@simorg.test", Password: "Admin12345!"},
		DemoUser: config.SeedUser{Nama: "User Demo", Email: "user@simorg.test", Password: "User12345!"},
	}

	if err := database.Migrate(db); err != nil {
		t.Fatalf("gagal migrasi: %v", err)
	}
	if err := database.SeedUsers(db, cfg); err != nil {
		t.Fatalf("gagal seed user: %v", err)
	}

	for i := 0; i < 2; i++ {
		if err := database.SeedDemoData(db, cfg); err != nil {
			t.Fatalf("seed ke-%d gagal: %v", i+1, err)
		}
	}

	jumlah := func(m any) int64 {
		var n int64
		if err := db.Model(m).Count(&n).Error; err != nil {
			t.Fatalf("gagal hitung: %v", err)
		}
		return n
	}

	if got := jumlah(&model.Divisi{}); got != 3 {
		t.Errorf("divisi mau 3, dapat %d", got)
	}
	if got := jumlah(&model.Pengurus{}); got != 3 {
		t.Errorf("pengurus mau 3, dapat %d", got)
	}
	if got := jumlah(&model.Kegiatan{}); got != 3 {
		t.Errorf("kegiatan mau 3, dapat %d", got)
	}
}
