# Bahan Video — Anggota 1

Tidak ada `.env`, password, atau JWT asli yang ditampilkan. Gunakan akun demo.

## `backend/internal/handler/auth_handler.go`
1. DTO `RegisterRequest` dan `LoginRequest` memakai tag `json` + `validate`.
2. Tidak ada field `role` pada DTO register, jadi klien tidak bisa jadi admin.
3. `Register` → `BindAndValidate` → `service.Register` → 201.
4. `Login` mengembalikan `{token, token_type, expires_in, user}`.
5. `Profile` mengambil id dari `middleware.CurrentUserID(c)`, bukan dari body.
6. `Logout` stateless: pesan mengingatkan klien menghapus token.

## `backend/internal/service/auth_service.go`
1. Email dinormalisasi `ToLower(TrimSpace)` sebelum dicari.
2. Duplikat email → `Conflict("Email sudah terdaftar")` (409).
3. Role dipaksa `model.RoleUser` saat create.
4. Password di-hash bcrypt; tidak pernah masuk respons.
5. Login salah email atau salah password memakai pesan sama (401).
6. `GenerateToken` memakai `JWT_SECRET` dan `JWT_EXPIRE_HOURS` dari config.

## `backend/internal/middleware/auth.go` + `role.go`
1. `Auth` membaca header `Authorization: Bearer <token>` (prefix case-insensitive).
2. Token tidak ada → 401 `"Token tidak ditemukan"`.
3. Token invalid/expired → 401 `"Token tidak valid atau sudah kedaluwarsa"`.
4. `Auth` menyimpan `user_id` dan `role` ke `c.Locals`.
5. `HanyaPeran` membandingkan role → 403 bila tidak cocok.
6. Middleware role ditulis **sebelum** handler karena Fiber v3 berjalan sesuai urutan.

## `backend/internal/middleware/error_handler.go`
1. `errors.As` memetakan `*apperror.AppError` ke status + pesan + `errors`.
2. Status 500 hanya di-log; klien dapat pesan generik.
3. `*fiber.Error` dipetakan: 404 `"Endpoint tidak ditemukan"`, 405 `"Method tidak diizinkan"`.
4. Error tak dikenal → log + 500 generik.
5. Semua respons memakai format `response.Fail`.

## `backend/internal/validation/validation.go` + `pagination/pagination.go`
1. `validator/v10` singleton dengan `RegisterTagNameFunc` ke tag `json`.
2. Pesan Bahasa Indonesia per tag: `required`, `email`, `min`, `max`, `oneof`, `gt`, `numeric`, `datetime`.
3. `min`/`max` dibedakan untuk string vs angka lewat `fe.Kind()`.
4. `Struct` mengembalikan `nil` literal bila valid, bukan typed nil.
5. `FromContext`: `page` minimal 1, `limit` 1–100 (default 10).
6. `Meta` menghitung `total_pages` dengan ceil.

## `backend/internal/router/router.go` + `app.go`
1. `Register` mengumpulkan fungsi rute dari `init()` tiap `*_routes.go`.
2. `NewApp` memasang `recover`, `logger`, `cors` secara berurutan.
3. `AllowOrigins` berasal dari `CORS_ALLOW_ORIGINS`, bukan hardcode.
4. `GET /api/status` publik; grup `/api` memuat semua rute terdaftar.
5. `ErrorHandler` global dipasang lewat `fiber.Config`.

## `frontend/js/api.js`
1. Semua request memakai token dari `localStorage` `simorg_token`.
2. `params` diubah ke query string; nilai kosong diabaikan.
3. Respons non-2xx melempar `ApiError{status, message, errors}`.
4. 401 (kecuali login/register) menghapus sesi dan redirect ke `login.html`.
5. Gagal jaringan → `ApiError(0, "Tidak dapat terhubung ke server")`.
6. Halaman memanggil `api.get/post/put/delete`, bukan `fetch` langsung.
