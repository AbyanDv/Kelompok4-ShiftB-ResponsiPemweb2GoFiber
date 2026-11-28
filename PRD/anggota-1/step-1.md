# Anggota 1 — Step 1: Scaffold Proyek & Config

> Baca `PRD/spesification.md` penuh dulu. Kerjakan step 1–5 **tanpa jeda** karena A2/A3 menunggu CP-1.
> Branch: `anggota-1`.

**Prasyarat:** Go terpasang (versi terbaru yang didukung Fiber v3), MySQL/MariaDB lokal berjalan dengan database kosong `simorg`.

## File yang dibuat
`.gitignore`, `backend/go.mod`, `backend/go.sum`, `backend/tools.go`, `backend/.env.example`, `backend/internal/config/config.go`

## Instruksi
1. `git checkout -b anggota-1` (jika belum ada) dari `main` terbaru.
2. Buat folder `backend/` lalu di dalamnya `go mod init simorg`.
3. Pasang dependency (hanya daftar §3 spesifikasi): `go get github.com/gofiber/fiber/v3 gorm.io/gorm gorm.io/driver/mysql gorm.io/driver/postgres github.com/go-playground/validator/v10 github.com/golang-jwt/jwt/v5 golang.org/x/crypto github.com/joho/godotenv github.com/glebarez/sqlite`. **Jangan** menurunkan baris `go` di `go.mod` (hosting harus memenuhinya).
4. Buat `backend/tools.go` dengan build tag agar dependency tidak dibuang `go mod tidy` sebelum dipakai:
   ```go
   //go:build tools

   package tools

   import (
       _ "github.com/glebarez/sqlite"
       _ "github.com/go-playground/validator/v10"
       _ "github.com/golang-jwt/jwt/v5"
       _ "github.com/gofiber/fiber/v3"
       _ "github.com/joho/godotenv"
       _ "golang.org/x/crypto/bcrypt"
       _ "gorm.io/driver/mysql"
       _ "gorm.io/driver/postgres"
       _ "gorm.io/gorm"
   )
   ```
5. `.gitignore` (root): `.env`, `*.env` (kecuali `.env.example`), `*.exe`, `bin/`, `tmp/`, `node_modules/`, `.DS_Store`, `*.log`, `.idea/`, `.vscode/`.
6. `backend/.env.example`: salin persis dari §6.4 spesifikasi. Buat juga `.env` lokal (tidak di-commit) dengan `JWT_SECRET` acak ≥32 karakter (`openssl rand -hex 32`).
7. `internal/config/config.go` sesuai kontrak §6.5:
   - `Load()` memanggil `godotenv.Load()` dan **mengabaikan** error (file `.env` opsional di server).
   - Helper `getEnv(key, default)`. `Port`: `PORT` → `APP_PORT` → `"8080"`.
   - `CORSOrigins`: pisah `CORS_ALLOW_ORIGINS` dengan koma, `TrimSpace`, buang yang kosong.
   - `JWTExpireHours` dari env (default 24, parse gagal → 24).
   - **Validasi:** `JWT_SECRET` kosong → `log.Fatal`. Jika `APP_ENV=production` dan (panjang < 32 atau sama dengan placeholder `ganti-dengan-string-acak-minimal-32-karakter`) → `log.Fatal` dengan pesan jelas. Tidak boleh ada secret default di kode.
   - Default DB: driver `mysql`, host `127.0.0.1`, port `3306` (`5432` bila driver `postgres` dan `DB_PORT` kosong), sslmode `disable`.

## Verifikasi
```bash
cd backend && go build ./... && go vet ./...
go mod tidy && git diff --stat go.mod   # dependency tetap ada (tools.go menjaganya)
```

## Commit & push
`git add .gitignore backend && git commit -m "feat(anggota-1): scaffold backend dan config [step-1]" && git push -u origin anggota-1`

## Selesai jika
- [ ] `go build ./...` sukses, `go.mod` memuat semua dependency §3.
- [ ] `.env` tidak ter-track git.
