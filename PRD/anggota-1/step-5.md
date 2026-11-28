# Anggota 1 — Step 5: Router, App, main.go → **CHECKPOINT-1**

**Prasyarat:** Step 1–4 selesai.

## File yang dibuat
`backend/internal/router/router.go`, `internal/router/app.go`, `backend/cmd/api/main.go`

## Instruksi
1. **router.go**: `type Deps struct{DB *gorm.DB; Cfg *config.Config}`; `var registrars []func(fiber.Router, Deps)`; `Register(fn)` menambah; fungsi tak-diekspor `registerAll(api fiber.Router, d Deps)` menjalankan semua registrar.
2. **app.go** — `NewApp(d Deps) *fiber.App`:
   - `fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler, AppName: "SIMORG API"})`.
   - Urutan middleware: `recover.New()` → `logger.New()` → `cors.New(...)` dengan `AllowOrigins: d.Cfg.CORSOrigins`, `AllowMethods: GET,POST,PUT,DELETE,OPTIONS`, `AllowHeaders: Origin, Content-Type, Accept, Authorization`.
   - `GET /api/status` → `response.OK(c, "API berjalan", fiber.Map{"status":"ok","env": d.Cfg.AppEnv})` (publik).
   - `api := app.Group("/api")`; `registerAll(api, d)`.
3. **cmd/api/main.go**: `cfg := config.Load()` → `database.Connect` → `database.Migrate` → `database.SeedUsers` → `router.NewApp` → `app.Listen(":"+cfg.Port)`. Error fatal dengan `log.Fatalf` (tanpa membocorkan password DB). Import `_ "simorg/internal/router"` tidak perlu (sudah dipakai langsung). Pastikan semua `*_routes.go` yang ada otomatis ikut karena satu paket (`init()`).

## Verifikasi
```bash
cd backend && go build ./... && go vet ./...
go run ./cmd/api &            # lalu:
curl -i http://localhost:8080/api/status          # 200
curl -i http://localhost:8080/api/tidak-ada       # 404 JSON {"success":false,...}
```
Cek di database: tabel `users` & `divisi` ada, 2 user ter-seed.

## Commit & push — **CHECKPOINT-1**
```bash
git add backend && git commit -m "[CHECKPOINT-1] feat(anggota-1): backend fondasi siap dikompilasi [step-5]" && git push
```
👉 Beri tahu A2 & A3 (manusia) bahwa CP-1 sudah di-push.

## Selesai jika
- [ ] `/api/status` 200, route tak dikenal 404 berformat konsisten.
- [ ] CORS, recover, logger terpasang.
- [ ] Commit `[CHECKPOINT-1]` sudah di-push.
