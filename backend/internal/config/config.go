package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config menyimpan seluruh konfigurasi aplikasi dari environment.
type Config struct {
	AppEnv         string
	Port           string
	DB             DBConfig
	JWTSecret      string
	JWTExpireHours int
	CORSOrigins    []string
	Admin          SeedUser
	DemoUser       SeedUser
}

type DBConfig struct {
	Driver   string
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type SeedUser struct {
	Nama     string
	Email    string
	Password string
}

const placeholderSecret = "ganti-dengan-string-acak-minimal-32-karakter"

// Load membaca file .env (opsional) lalu environment. Berhenti bila JWT_SECRET tidak aman.
func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:         getEnv("APP_ENV", "development"),
		Port:           getEnv("PORT", getEnv("APP_PORT", "8080")),
		JWTSecret:      getEnv("JWT_SECRET", ""),
		JWTExpireHours: 24,
	}

	cfg.DB = DBConfig{
		Driver:   strings.ToLower(getEnv("DB_DRIVER", "mysql")),
		Host:     getEnv("DB_HOST", "127.0.0.1"),
		User:     getEnv("DB_USER", "root"),
		Password: getEnv("DB_PASSWORD", ""),
		Name:     getEnv("DB_NAME", "simorg"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}

	defaultPort := "3306"
	if cfg.DB.Driver == "postgres" {
		defaultPort = "5432"
	}
	cfg.DB.Port = getEnv("DB_PORT", defaultPort)

	if v := getEnv("JWT_EXPIRE_HOURS", "24"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.JWTExpireHours = n
		}
	}

	cfg.CORSOrigins = parseList(getEnv("CORS_ALLOW_ORIGINS", ""))

	cfg.Admin = SeedUser{
		Nama:     getEnv("ADMIN_NAME", "Administrator"),
		Email:    getEnv("ADMIN_EMAIL", "admin@simorg.test"),
		Password: getEnv("ADMIN_PASSWORD", ""),
	}
	cfg.DemoUser = SeedUser{
		Nama:     getEnv("USER_NAME", "User Demo"),
		Email:    getEnv("USER_EMAIL", "user@simorg.test"),
		Password: getEnv("USER_PASSWORD", ""),
	}

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET wajib diisi pada file .env")
	}
	if cfg.AppEnv == "production" {
		if len(cfg.JWTSecret) < 32 || cfg.JWTSecret == placeholderSecret {
			log.Fatal("JWT_SECRET produksi wajib minimal 32 karakter dan bukan nilai placeholder")
		}
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func parseList(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}
