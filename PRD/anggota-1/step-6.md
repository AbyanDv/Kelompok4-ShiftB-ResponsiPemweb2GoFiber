# Anggota 1 — Step 6: Fitur Autentikasi (Backend)

**Prasyarat:** CP-1 selesai (step 5).

## File yang dibuat
`backend/internal/repository/user_repository.go`, `internal/service/auth_service.go`, `internal/handler/auth_handler.go`, `internal/router/auth_routes.go`

## Instruksi
1. **user_repository.go**: `UserRepository` (interface) + implementasi GORM: `Create(*model.User) error`, `FindByEmail(email) (*model.User, error)`, `FindByID(id) (*model.User, error)`. Terjemahkan `gorm.ErrRecordNotFound` → `apperror.NotFound` (atau kembalikan sentinel dan biarkan service memetakan).
2. **auth_service.go**: `AuthService` dengan `cfg *config.Config`.
   - `Register(req)`: email → `strings.ToLower(TrimSpace)`; cek duplikat (`gorm.ErrDuplicatedKey` atau pengecekan awal) → `Conflict("Email sudah terdaftar")`; hash password; **role dipaksa `model.RoleUser`** (DTO register **tidak boleh** punya field role); kembalikan `UserResponse`.
   - `Login(req)`: cari user; tidak ada **atau** password salah → pesan sama `Unauthorized("Email atau password salah")` (jangan bocorkan mana yang salah); sukses → `auth.GenerateToken` → `{token, token_type:"Bearer", expires_in, user}`.
   - `Profile(userID)`: ambil user dari DB.
3. **auth_handler.go**: DTO `RegisterRequest{Nama,Email,Password}` & `LoginRequest{Email,Password}` dengan tag `json` + `validate` sesuai §6.2. Method: `Register` (201), `Login` (200), `Profile` (200, user dari `middleware.CurrentUserID`), `Logout` (200, pesan "Logout berhasil. Hapus token di sisi klien."; stateless).
4. **auth_routes.go** (`init()` + `Register`): grup `/auth`:
   - publik: `POST /register`, `POST /login`
   - terlindungi: `GET /profile`, `POST /logout` dengan `middleware.Auth(d.Cfg)` **sebelum** handler.

## Verifikasi (jalankan server, lalu curl)
```bash
# register → 201, tidak ada field password di respons
curl -s -X POST localhost:8080/api/auth/register -H 'Content-Type: application/json' \
  -d '{"nama":"Budi","email":"budi@x.com","password":"rahasia123","role":"admin"}'
# → role di respons harus "user" (field role diabaikan)
# register duplikat → 409 ; body kosong/invalid → 422 dengan "errors"
# login salah → 401 ; login benar → 200 + token
curl -s -X POST localhost:8080/api/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"admin@simorg.test","password":"Admin12345!"}'
curl -i localhost:8080/api/auth/profile                       # 401 tanpa token
curl -i localhost:8080/api/auth/profile -H "Authorization: Bearer <TOKEN>"   # 200
```

## Commit & push
`git add backend && git commit -m "feat(anggota-1): autentikasi register login profil logout [step-6]" && git push`

## Selesai jika
- [ ] Registrasi publik tidak bisa menjadi admin.
- [ ] Password tidak pernah muncul di respons mana pun.
- [ ] Token berisi `user_id`, `role`, `exp`.
