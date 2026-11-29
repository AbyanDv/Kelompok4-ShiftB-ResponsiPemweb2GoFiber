package main

import (
	"log"

	"simorg/internal/config"
	"simorg/internal/database"
	"simorg/internal/router"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("gagal migrasi database: %v", err)
	}

	if err := database.SeedUsers(db, cfg); err != nil {
		log.Fatalf("gagal seed user: %v", err)
	}

	if err := database.SeedDemoData(db, cfg); err != nil {
		log.Fatalf("gagal seed data contoh: %v", err)
	}

	app := router.NewApp(router.Deps{DB: db, Cfg: cfg})

	log.Printf("SIMORG API berjalan di port %s (env: %s)", cfg.Port, cfg.AppEnv)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
