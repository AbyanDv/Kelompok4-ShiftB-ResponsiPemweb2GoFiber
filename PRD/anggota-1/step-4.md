# Anggota 1 — Step 4: JWT, Middleware, Error Handler

**Prasyarat:** Step 1–3 selesai.

## File yang dibuat
`backend/internal/auth/token.go`, `internal/middleware/auth.go`, `internal/middleware/role.go`, `internal/middleware/error_handler.go`

(`internal/auth/password.go` sudah dibuat di step 3.)

## Instruksi
1. **auth/token.go**: `Claims` & `GenerateToken` (HS256, `exp = now + expireHours`, `iat`, kembalikan `expiresIn` dalam detik) & `ParseToken` (validasi metode penandatanganan **harus** HMAC/HS256, tolak lainnya; expired/invalid → error).
2. **middleware/auth.go** — `Auth(cfg)`:
   - Ambil header `Authorization`; harus berformat `Bearer <token>` (case-insensitive prefix). Tidak ada/format salah → `apperror.Unauthorized("Token tidak ditemukan")`.
   - `ParseToken` gagal → `Unauthorized("Token tidak valid atau sudah kedaluwarsa")`.
   - Simpan `c.Locals("user_id", claims.UserID)` dan `c.Locals("role", claims.Role)`; lalu `return c.Next()`.
   - Sediakan `CurrentUserID(c) uint` dan `CurrentRole(c) string` (type-assertion aman, default zero value).
3. **middleware/role.go** — `HanyaPeran(roles ...string)`: ambil `CurrentRole(c)`; tidak ada dalam daftar → `apperror.Forbidden("Anda tidak memiliki akses ke sumber daya ini")`; ada → `c.Next()`. Tambahkan komentar: *middleware ini harus ditulis SEBELUM handler pada definisi rute*.
4. **middleware/error_handler.go** — `ErrorHandler(c, err)`:
   - `*apperror.AppError` (pakai `errors.As`) → `response.Fail(c, e.Status, e.Message, e.Errors)`; jika `Status==500` log penyebabnya (`log.Printf`).
   - `*fiber.Error` → status = `e.Code`; pesan: 404 "Endpoint tidak ditemukan", 405 "Method tidak diizinkan", selainnya pesan generik per kelas status (jangan bocorkan detail internal untuk 5xx).
   - Lainnya → log error, kirim 500 `"Terjadi kesalahan pada server"`.

## Verifikasi
```bash
cd backend && go build ./... && go vet ./...
```

## Commit & push
`git add backend && git commit -m "feat(anggota-1): jwt, middleware auth role, error handler [step-4]" && git push`

## Selesai jika
- [ ] `HanyaPeran` & `Auth` sesuai kontrak; 401 vs 403 dibedakan benar.
- [ ] Error 5xx tidak membawa detail internal ke klien.
