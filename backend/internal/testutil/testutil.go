package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"simorg/internal/auth"
	"simorg/internal/config"
	"simorg/internal/database"
	"simorg/internal/model"
	"simorg/internal/router"
)

// Env adalah lingkungan uji lengkap: app Fiber + DB sqlite + config palsu.
type Env struct {
	App *fiber.App
	DB  *gorm.DB
	Cfg *config.Config
}

// NewEnv membuat DB sqlite in-memory unik per test, migrasi, seed, dan app siap pakai.
func NewEnv(t *testing.T) *Env {
	t.Helper()

	name := strings.NewReplacer("/", "_", " ", "_").Replace(t.Name())
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", name)

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		TranslateError: true,
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("gagal membuka sqlite: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("gagal mengambil sql.DB: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	if err := database.Migrate(db); err != nil {
		t.Fatalf("gagal migrasi: %v", err)
	}

	cfg := &config.Config{
		AppEnv:         "test",
		Port:           "0",
		JWTSecret:      "secret-test-yang-cukup-panjang-32karakter",
		JWTExpireHours: 1,
		CORSOrigins:    []string{"*"},
		Admin: config.SeedUser{
			Nama:     "Administrator",
			Email:    "admin@simorg.test",
			Password: "Admin12345!",
		},
		DemoUser: config.SeedUser{
			Nama:     "User Demo",
			Email:    "user@simorg.test",
			Password: "User12345!",
		},
	}

	if err := database.SeedUsers(db, cfg); err != nil {
		t.Fatalf("gagal seed: %v", err)
	}

	app := router.NewApp(router.Deps{DB: db, Cfg: cfg})

	return &Env{App: app, DB: db, Cfg: cfg}
}

// Token membuat user baru dengan role tertentu lalu mengembalikan JWT valid.
func (e *Env) Token(t *testing.T, role string) string {
	t.Helper()

	hash, err := auth.HashPassword("rahasia123")
	if err != nil {
		t.Fatalf("gagal hash password: %v", err)
	}

	user := model.User{
		Nama:     "Test " + role,
		Email:    fmt.Sprintf("test-%s-%d@simorg.test", role, time.Now().UnixNano()),
		Password: hash,
		Role:     role,
	}
	if err := e.DB.Create(&user).Error; err != nil {
		t.Fatalf("gagal membuat user uji: %v", err)
	}

	token, _, err := auth.GenerateToken(user.ID, user.Role, e.Cfg.JWTSecret, e.Cfg.JWTExpireHours)
	if err != nil {
		t.Fatalf("gagal membuat token: %v", err)
	}
	return token
}

// Do menjalankan request ke app uji dan mengembalikan status + body JSON.
func (e *Env) Do(t *testing.T, method, path, token string, body any) (int, map[string]any) {
	t.Helper()

	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("gagal encode body: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := e.App.Test(req)
	if err != nil {
		t.Fatalf("request gagal: %v", err)
	}
	defer res.Body.Close()

	var payload map[string]any
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		t.Fatalf("respons bukan JSON: %v", err)
	}

	return res.StatusCode, payload
}
