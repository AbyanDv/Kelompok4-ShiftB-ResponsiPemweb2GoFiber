# Anggota 1 — Step 9: Test Utility & Test Auth/Divisi → **CHECKPOINT-4**

**Prasyarat:** Step 7 selesai. (Nilai tambah, tetapi A2/A3 bergantung pada `testutil`, jadi kerjakan.)

## File yang dibuat
`backend/internal/testutil/testutil.go`, `internal/handler/auth_handler_test.go`, `internal/handler/divisi_handler_test.go`

## Instruksi
1. **testutil.go** (kontrak §6.5): 
   - `NewEnv(t)`: DB sqlite in-memory **unik per test** (`sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared")` dari `github.com/glebarez/sqlite`), `gorm.Config{TranslateError: true}`, `database.Migrate`, `Cfg` palsu (JWTSecret 32+ karakter, `JWTExpireHours` 1, CORS `*` atau kosong, admin/user demo), `database.SeedUsers`, `router.NewApp`.
   - `Token(t, role)`: buat user dengan role tsb (email acak) lalu `auth.GenerateToken`.
   - `Do(t, method, path, token, body)`: encode JSON, `app.Test(req)`, decode respons ke `map[string]any`, kembalikan status & body.
   - **Penting:** test memakai `package handler_test` (external) agar `testutil` → `router` → `handler` tidak import-cycle.
2. **auth_handler_test.go**: register sukses 201 & role `user`; register mencoba `role:"admin"` → tetap `user`; email duplikat 409; login benar/salah; profil tanpa token 401 & dengan token 200; password tidak ada di respons.
3. **divisi_handler_test.go**: CRUD penuh sebagai admin; user biasa POST → 403 dan data tidak berubah; validasi 422; pagination `meta`.

## Verifikasi
```bash
cd backend && go test ./... -count=1
```

## Commit & push — **CHECKPOINT-4**
```bash
git add backend && git commit -m "[CHECKPOINT-4] test(anggota-1): testutil dan test auth divisi [step-9]" && git push
```
👉 Beri tahu A2 & A3.

## Selesai jika
- [ ] `go test ./...` hijau.
- [ ] `testutil` sesuai kontrak (A2/A3 bisa memakainya tanpa modifikasi).
