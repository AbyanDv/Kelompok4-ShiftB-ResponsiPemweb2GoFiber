# SIMORG — Spesifikasi Proyek (Responsi Praktikum Pemrograman Web 2)

> **WAJIB dibaca penuh oleh setiap AI Agent sebelum mengerjakan apa pun.**
> Dokumen ini adalah satu-satunya sumber kebenaran (source of truth) antaranggota.

---

## 1. Ringkasan

**SIMORG** (Sistem Informasi Pencatatan Kegiatan Organisasi): aplikasi web full-stack untuk mencatat divisi, pengurus, dan kegiatan sebuah organisasi.

- **Backend:** Go + **Fiber v3** + **GORM** + MySQL/MariaDB (PostgreSQL boleh). Validasi `go-playground/validator`, JWT `golang-jwt/jwt v5`, `bcrypt`.
- **Frontend:** HTML + CSS + JavaScript biasa (tanpa build tool), multi-halaman.
- **3 resource CRUD:** `Divisi`, `Pengurus`, `Kegiatan`. Relasi: `Pengurus → Divisi`, `Kegiatan → Divisi` (Preload).
- **Auth:** register, login, profil, logout. **2 role:** `admin` dan `user`.
- **Deploy:** backend + frontend online, HTTPS, saling terintegrasi.

Checklist persyaratan responsi yang harus terpenuhi oleh gabungan kode kita:

| # | Persyaratan | Dipenuhi oleh |
|---|---|---|
| 1 | 3 CRUD (list, detail, create, update, delete), REST | Divisi (A1), Pengurus (A2), Kegiatan (A3) |
| 2 | Minimal 1 relasi dengan Preload | Pengurus→Divisi, Kegiatan→Divisi |
| 3 | Pagination + search/filter | Semua endpoint daftar |
| 4 | CRUD dapat dijalankan dari frontend | `frontend/*.html` |
| 5 | Register, login, profil, logout; bcrypt; JWT ber-expire | A1 |
| 6 | Middleware auth + 2 role + 403; register tidak bisa jadi admin | A1 (+ dipakai semua) |
| 7 | Validasi → 422; respons konsisten; error handler global; status code tepat | A1 (+ dipakai semua) |
| 8 | recover, logger, CORS; env + `.env.example` | A1 |
| 9 | Struktur `cmd/api` + `internal/{config,model,handler,middleware,router}` (+ repository, service) | Semua |
| 10 | Deployment HTTPS (aaPanel), CORS prod, PORT dari env, secret acak | A2 (backend), A3 (frontend) |
| 11 | README (job desk, akun uji, tabel API, tautan video) | A3 |
| 12 | Nilai tambah: `go test`, `openapi.yaml` | Semua (test), A2 (openapi) |

---

## 2. Aturan Kerja AI Agent (WAJIB)

1. **Baca seluruh dokumen ini**, lalu kerjakan `PRD/anggota-X/step-N.md` milik anggota Anda **berurutan** (X = nomor anggota Anda).
2. **Hanya boleh membuat/mengubah file milik Anda** (lihat §5 Peta Kepemilikan File). Boleh **membaca** folder `PRD/anggota-lain/` dan kode orang lain hanya untuk verifikasi kontrak. **Dilarang mengerjakan** step anggota lain.
3. Menemukan masalah di file milik orang lain? **Jangan diperbaiki.** Tulis di `PRD/anggota-X/catatan.md` (folder Anda sendiri) dan beri tahu manusia Anda.
4. **Patuhi Kontrak (§6) persis**: nama paket, nama fungsi, tanda tangan fungsi, field JSON, endpoint, kode status. Kontrak adalah satu-satunya antarmuka antar anggota.
5. **Dependency terkunci** (§3). Jangan menambah library. Anggota 2 & 3 **tidak boleh** mengubah `go.mod`/`go.sum` dan tidak boleh menjalankan `go get` atau `go mod tidy`. Jika build gagal karena paket kurang → catat dan laporkan.
6. Setiap step selesai: jalankan bagian **Verifikasi** step itu → `git add` hanya file milik Anda → commit → `git push origin anggota-X`.
   Format commit: `feat(anggota-X): <ringkas> [step-N]`. Commit checkpoint A1 diawali `[CHECKPOINT-n]` (lihat §7).
7. **Jangan** commit `.env`, secret, atau password asli. **Jangan** mengubah `git config`, **jangan** force-push, **jangan** merge ke `main`.
8. Gaya kode: Go idiomatik; komentar singkat **Bahasa Indonesia** pada logika penting (setiap anggota harus bisa menjelaskan kodenya di video). Semua pesan untuk pengguna dalam Bahasa Indonesia. Identifier domain mengikuti kontrak (`Divisi`, `Pengurus`, `Kegiatan`).
9. Ragu atau ada konflik merge → **berhenti dan tanya manusia**. Jangan menebak lalu menimpa file orang lain.

---

## 3. Stack, Struktur Repo, Dependensi

```
/ (root repo)
├── PRD/                         # dokumen ini + step (jangan diubah selain folder sendiri)
├── README.md                    # A3
├── .gitignore                   # A1
├── backend/
│   ├── go.mod  go.sum  tools.go # A1  (module: simorg)
│   ├── .env.example             # A1
│   ├── cmd/api/main.go          # A1
│   ├── internal/
│   │   ├── config/ apperror/ response/ validation/ pagination/   # A1
│   │   ├── database/  auth/  middleware/  testutil/              # A1
│   │   ├── model/       # registry,user,divisi (A1) pengurus (A2) kegiatan (A3)
│   │   ├── repository/  # <resource>_repository.go
│   │   ├── service/     # <resource>_service.go
│   │   ├── handler/     # <resource>_handler.go (+ helper.go A1)
│   │   └── router/      # router.go, app.go (A1) + <resource>_routes.go
│   ├── docs/openapi.yaml        # A2
├── deploy/backend/              # A2   deploy/frontend/  # A3
├── docs/checklist-integrasi.md  # A3
└── frontend/
    ├── index.html login.html register.html profil.html divisi.html     # A1
    ├── pengurus.html                                                    # A2
    ├── kegiatan.html 404.html                                           # A3
    ├── css/style.css                                                    # A1
    └── js/ config.js ui.js api.js auth.js login.js register.js
           dashboard.js profil.js divisi.js (A1) | pengurus.js (A2) | kegiatan.js (A3)
```

**Dependensi backend (hanya ini, dipasang oleh A1):**
`github.com/gofiber/fiber/v3`, `gorm.io/gorm`, `gorm.io/driver/mysql`, `gorm.io/driver/postgres`,
`github.com/go-playground/validator/v10`, `github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto` (bcrypt),
`github.com/joho/godotenv`, `github.com/glebarez/sqlite` (khusus test).

**Catatan Fiber v3 (beda dari v2):** handler `func(c fiber.Ctx) error` (`fiber.Ctx` adalah interface, bukan `*fiber.Ctx`); body: `c.Bind().Body(&dto)`; `AllowOrigins` CORS bertipe `[]string`; middleware ada di `github.com/gofiber/fiber/v3/middleware/{recover,logger,cors}`; handler dijalankan **sesuai urutan penulisan**. Rujuk dokumentasi Fiber v3 bila ragu.

---

## 4. Pembagian Tugas

| Anggota | Fokus | Cakupan |
|---|---|---|
| **1** | Fondasi + Auth + CRUD Divisi + UI inti | Config, DB, paket bersama, middleware, router, JWT/bcrypt, register/login/profil/logout, CRUD Divisi, frontend kerangka (CSS/JS bersama), login, register, dashboard, profil, halaman Divisi, testutil |
| **2** | CRUD Pengurus + Deploy Backend | Model/repo/service/handler/routes Pengurus, halaman Pengurus, test, `openapi.yaml`, panduan & berkas deploy backend (aaPanel) |
| **3** | CRUD Kegiatan + Deploy Frontend + Dokumentasi | Model/repo/service/handler/routes Kegiatan, halaman Kegiatan, test, panduan deploy frontend (aaPanel), README, checklist integrasi |

Pembagian ini **harus** dicocokkan dengan tabel job desk di README (A3 yang menulis).

---

## 5. Peta Kepemilikan File (tidak boleh bertabrakan)

| Pemilik | File/Folder |
|---|---|
| **A1** | `.gitignore`; `backend/go.mod`, `go.sum`, `tools.go`, `.env.example`; `backend/cmd/api/main.go`; `backend/internal/{config,apperror,response,validation,pagination,database,auth,middleware,testutil}/*`; `internal/model/{registry,user,divisi}.go`; `internal/repository/{user,divisi}_repository.go`; `internal/service/{auth,divisi}_service.go`; `internal/handler/{helper,auth_handler,divisi_handler}.go` (+ `_test.go` miliknya); `internal/router/{router,app,auth_routes,divisi_routes}.go`; `frontend/{index,login,register,profil,divisi}.html`; `frontend/css/style.css`; `frontend/js/{config,ui,api,auth,login,register,dashboard,profil,divisi}.js`; `PRD/anggota-1/*` |
| **A2** | `internal/model/pengurus.go`; `internal/repository/pengurus_repository.go`; `internal/service/pengurus_service.go`; `internal/handler/pengurus_handler.go` (+ `pengurus_handler_test.go`); `internal/router/pengurus_routes.go`; `frontend/pengurus.html`, `frontend/js/pengurus.js`; `backend/docs/openapi.yaml`; `deploy/backend/*`; `PRD/anggota-2/*` |
| **A3** | `internal/model/kegiatan.go`; `internal/repository/kegiatan_repository.go`; `internal/service/kegiatan_service.go`; `internal/handler/kegiatan_handler.go` (+ `kegiatan_handler_test.go`); `internal/router/kegiatan_routes.go`; `frontend/kegiatan.html`, `frontend/404.html`, `frontend/js/kegiatan.js`; `deploy/frontend/*`; `docs/checklist-integrasi.md`; `README.md`; `PRD/anggota-3/*` |
| **Bersama (dilarang diubah siapa pun)** | `PRD/spesification.md` |

Semua path `internal/...` berada di bawah `backend/`.

---

## 6. Kontrak

### 6.1 Database & Model

Nama tabel eksplisit lewat `TableName()`: `users`, `divisi`, `pengurus`, `kegiatan`. JSON memakai `snake_case`. ID bertipe `uint`.

| Model | Field (JSON) | Catatan |
|---|---|---|
| **User** | `id, nama, email, password(json:"-"), role, created_at, updated_at` | `email` unik; `role` default `user`; password hash bcrypt |
| **Divisi** | `id, nama, deskripsi, created_at, updated_at` | `nama` unik (maks 100) |
| **Pengurus** | `id, nama, nim, jabatan, no_hp, divisi_id, divisi{…}, created_at, updated_at` | `nim` unik; `divisi_id` FK → `divisi.id` (`OnDelete:RESTRICT`); `Divisi Divisi` di-Preload |
| **Kegiatan** | `id, judul, deskripsi, lokasi, tanggal, status, divisi_id, divisi{…}, dibuat_oleh, created_at, updated_at` | `tanggal` bertipe DATE; `status` ∈ `rencana\|berjalan\|selesai\|batal` (default `rencana`); `dibuat_oleh` = user id dari token (tanpa FK) |

Konstanta role (paket `model`): `RoleAdmin = "admin"`, `RoleUser = "user"`.

### 6.2 Endpoint & Hak Akses

Prefix semua endpoint: `/api`.

| Method | Endpoint | Auth | Role |
|---|---|---|---|
| GET | `/api/status` | – | – |
| POST | `/api/auth/register` | – | – (role selalu `user`) |
| POST | `/api/auth/login` | – | – |
| GET | `/api/auth/profile` | ✔ | admin, user |
| POST | `/api/auth/logout` | ✔ | admin, user |
| GET | `/api/divisi`, `/api/divisi/:id` | ✔ | admin, user |
| POST, PUT, DELETE | `/api/divisi[/:id]` | ✔ | **admin** |
| GET | `/api/pengurus`, `/api/pengurus/:id` | ✔ | admin, user |
| POST, PUT, DELETE | `/api/pengurus[/:id]` | ✔ | **admin** |
| GET | `/api/kegiatan`, `/api/kegiatan/:id` | ✔ | admin, user |
| POST, PUT | `/api/kegiatan[/:id]` | ✔ | admin, user |
| DELETE | `/api/kegiatan/:id` | ✔ | **admin** |

**Query endpoint daftar** (semua): `page` (default 1), `limit` (default 10, maks 100), `search`.
Filter tambahan: Pengurus → `divisi_id`; Kegiatan → `divisi_id`, `status`.
Pencarian: `LOWER(kolom) LIKE LOWER('%q%')` (aman untuk MySQL & PostgreSQL). Urutan default: `id DESC`.
Search kolom: Divisi → `nama`; Pengurus → `nama`, `nim`; Kegiatan → `judul`, `lokasi`.

**Aturan validasi request (tag `validate`):**

| Resource | Field |
|---|---|
| Register | `nama` required,min=3,max=100 · `email` required,email,max=100 · `password` required,min=8,max=72 |
| Login | `email` required,email · `password` required |
| Divisi | `nama` required,min=3,max=100 · `deskripsi` omitempty,max=500 |
| Pengurus | `nama` required,min=3,max=100 · `nim` required,min=5,max=20 · `jabatan` required,max=50 · `no_hp` omitempty,numeric,min=8,max=20 · `divisi_id` required,gt=0 |
| Kegiatan | `judul` required,min=3,max=150 · `deskripsi` omitempty,max=1000 · `lokasi` required,max=150 · `tanggal` required,datetime=2006-01-02 · `status` required,oneof=rencana berjalan selesai batal · `divisi_id` required,gt=0 |

**Kode status:** 200 (ok), 201 (create), 400 (body/ID/token format salah), 401 (token tidak ada/invalid/expired, login salah), 403 (role tidak cukup), 404 (tidak ditemukan), 409 (duplikat: email/nama divisi/NIM; hapus divisi yang masih dipakai), 422 (validasi gagal, termasuk `divisi_id` tidak ada), 500 (generik).

### 6.3 Format Respons

```jsonc
// sukses
{ "success": true, "message": "Data berhasil diambil", "data": { ... } }
// sukses daftar
{ "success": true, "message": "...", "data": [ ... ],
  "meta": { "page": 1, "limit": 10, "total": 42, "total_pages": 5 } }
// gagal
{ "success": false, "message": "Validasi gagal", "errors": { "nama": "wajib diisi" } }
```
Detail error internal **tidak pernah** dikirim ke klien (hanya di-log). Password tidak pernah muncul di respons.

**Login** → `data`: `{ "token": "...", "token_type": "Bearer", "expires_in": <detik>, "user": {id,nama,email,role} }`.
**JWT:** HS256, claims `user_id`, `role`, `exp`, `iat`. Header: `Authorization: Bearer <token>`.

### 6.4 Environment (`backend/.env.example`)

```
APP_ENV=development            # development | production
PORT=8080                      # fallback: APP_PORT, lalu 8080
DB_DRIVER=mysql                # mysql | postgres
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=simorg
DB_SSLMODE=disable             # untuk postgres
JWT_SECRET=ganti-dengan-string-acak-minimal-32-karakter
JWT_EXPIRE_HOURS=24
CORS_ALLOW_ORIGINS=http://localhost:5500,http://127.0.0.1:5500
ADMIN_NAME=Administrator
ADMIN_EMAIL=admin@simorg.test
ADMIN_PASSWORD=Admin12345!
USER_NAME=User Demo
USER_EMAIL=user@simorg.test
USER_PASSWORD=User12345!
```
Admin & user demo di-seed otomatis saat start (idempoten). `JWT_SECRET` wajib ada; di `production` wajib ≥32 karakter dan bukan nilai placeholder, kalau tidak aplikasi berhenti.

### 6.5 Kontrak Go (paket internal, import path `simorg/internal/...`)

```go
// apperror
type AppError struct { Status int; Message string; Errors map[string]string }
func (e *AppError) Error() string
func BadRequest(msg string) *AppError     // 400
func Unauthorized(msg string) *AppError   // 401
func Forbidden(msg string) *AppError      // 403
func NotFound(msg string) *AppError       // 404
func Conflict(msg string) *AppError       // 409
func Validation(errs map[string]string) *AppError // 422, message "Validasi gagal"
func Internal(err error) *AppError        // 500, pesan generik, err hanya di-log

// response
type Meta struct { Page int `json:"page"`; Limit int `json:"limit"`; Total int64 `json:"total"`; TotalPages int `json:"total_pages"` }
func OK(c fiber.Ctx, message string, data any) error          // 200
func Created(c fiber.Ctx, message string, data any) error     // 201
func List(c fiber.Ctx, message string, data any, meta Meta) error // 200 + meta
func Fail(c fiber.Ctx, status int, message string, errs map[string]string) error

// pagination
type Params struct{ Page, Limit, Offset int }
func FromContext(c fiber.Ctx) Params        // page>=1 (def 1); limit 1..100 (def 10)
func (p Params) Meta(total int64) response.Meta

// validation  (nama field di pesan = nama tag json; pesan Bahasa Indonesia)
func Struct(s any) error                    // nil | *apperror.AppError(422)

// handler/helper.go
func ParseID(c fiber.Ctx) (uint, error)                // 400 bila bukan angka > 0
func BindAndValidate(c fiber.Ctx, dst any) error       // 400 bila body rusak, 422 bila tidak valid

// config
type Config struct {
    AppEnv, Port string; DB DBConfig; JWTSecret string; JWTExpireHours int
    CORSOrigins []string; Admin, DemoUser SeedUser
}
type DBConfig struct{ Driver, Host, Port, User, Password, Name, SSLMode string }
type SeedUser struct{ Nama, Email, Password string }
func Load() *Config

// model
const ( RoleAdmin = "admin"; RoleUser = "user" )
func Register(models ...any)       // dipanggil di init() tiap file model
func Registered() []any

// database
func Connect(cfg *config.Config) (*gorm.DB, error)   // gorm.Config{TranslateError: true}
func Migrate(db *gorm.DB) error                      // AutoMigrate(model.Registered()...)
func SeedUsers(db *gorm.DB, cfg *config.Config) error

// auth  (JWT + bcrypt)
type Claims struct { UserID uint `json:"user_id"`; Role string `json:"role"`; jwt.RegisteredClaims }
func GenerateToken(userID uint, role, secret string, expireHours int) (token string, expiresIn int64, err error)
func ParseToken(token, secret string) (*Claims, error)
func HashPassword(pw string) (string, error)
func CheckPassword(hash, pw string) bool

// middleware
func Auth(cfg *config.Config) fiber.Handler        // isi Locals user_id & role; 401 bila gagal
func HanyaPeran(roles ...string) fiber.Handler     // 403 bila role tidak termasuk
func CurrentUserID(c fiber.Ctx) uint
func CurrentRole(c fiber.Ctx) string
func ErrorHandler(c fiber.Ctx, err error) error    // error handler global Fiber

// router
type Deps struct { DB *gorm.DB; Cfg *config.Config }
func Register(fn func(api fiber.Router, d Deps))   // dipanggil di init() tiap *_routes.go
func NewApp(d Deps) *fiber.App                     // recover, logger, cors, ErrorHandler, /api/status, semua rute terdaftar

// testutil (hanya untuk *_test.go, pakai package handler_test agar tidak import-cycle)
type Env struct { App *fiber.App; DB *gorm.DB; Cfg *config.Config }
func NewEnv(t *testing.T) *Env                                   // sqlite in-memory + Migrate + SeedUsers
func (e *Env) Token(t *testing.T, role string) string            // JWT valid untuk role tsb
func (e *Env) Do(t *testing.T, method, path, token string, body any) (status int, resp map[string]any)
```

**Pola `*_routes.go` (tiap resource memakai pola yang sama):**

```go
func init() {
    Register(func(api fiber.Router, d Deps) {
        repo := repository.NewPengurusRepository(d.DB)
        svc  := service.NewPengurusService(repo, d.DB)
        h    := handler.NewPengurusHandler(svc)

        g := api.Group("/pengurus", middleware.Auth(d.Cfg))
        g.Get("/", h.List)
        g.Get("/:id", h.Detail)
        // PENTING: role diperiksa SEBELUM handler (urutan Fiber v3)
        g.Post("/", middleware.HanyaPeran(model.RoleAdmin), h.Create)
        g.Put("/:id", middleware.HanyaPeran(model.RoleAdmin), h.Update)
        g.Delete("/:id", middleware.HanyaPeran(model.RoleAdmin), h.Delete)
    })
}
```
Nama method handler seragam: `List, Detail, Create, Update, Delete`. Handler tipis; logika di service; query GORM di repository.
Mapping error GORM: `gorm.ErrRecordNotFound` → `NotFound`; `gorm.ErrDuplicatedKey` → `Conflict`; `gorm.ErrForeignKeyViolated` → 409 (hapus divisi dipakai). Divisi yang dirujuk `divisi_id` dicek keberadaannya di service (Pengurus/Kegiatan) → 422 `{"divisi_id":"divisi tidak ditemukan"}`.

### 6.6 Kontrak Frontend (vanilla JS)

Urutan `<script>` di **setiap** halaman: `config.js`, `ui.js`, `api.js`, `auth.js`, lalu skrip halaman. Kerangka halaman:

```html
<body>
  <div id="nav"></div>
  <main class="container" id="app"> ... </main>
  <script src="js/config.js"></script><script src="js/ui.js"></script>
  <script src="js/api.js"></script><script src="js/auth.js"></script>
  <script src="js/pengurus.js"></script>
</body>
```
Awal skrip halaman terlindungi: `auth.requireLogin(); ui.renderNav('pengurus');` (key: `dashboard|divisi|pengurus|kegiatan|profil`).

```js
// config.js
window.APP_CONFIG = { API_URL }              // otomatis localhost vs produksi
// api.js — mengembalikan body JSON {success,message,data,meta}; melempar ApiError{status,message,errors}
api.get(path, params?)  api.post(path, body)  api.put(path, body)  api.delete(path)
// 401 (selain login) → hapus token, redirect ke login.html
// auth.js
auth.getToken() auth.getUser() auth.isLoggedIn() auth.isAdmin()
auth.requireLogin() auth.saveSession(loginData) auth.logout()
// ui.js
ui.renderNav(activeKey)            // isi #nav + tombol Logout
ui.toast(message, type)            // 'success' | 'error'
ui.setLoading(containerEl, bool)   // tampilkan "Memuat..." di container
ui.setButtonLoading(btn, bool)
ui.showFieldErrors(formEl, errors) // errors = {field: pesan}, cocokkan atribut name input
ui.clearFieldErrors(formEl)
ui.confirm(message) -> Promise<boolean>
ui.renderPagination(containerEl, meta, onPageChange)
ui.escape(str)  ui.formatDate(iso)
```
Konvensi UI: form pakai `<dialog id="formDialog" class="modal">` (native); atribut `name` input = nama field JSON; kelas CSS bersama: `container card toolbar table btn btn-primary btn-danger btn-sm form-group form-control field-error badge badge-info badge-success badge-warning badge-danger pagination modal loading`. Tombol Tambah/Edit/Hapus disembunyikan bagi non-admin sesuai §6.2 (`auth.isAdmin()`), tetapi backend tetap penentu. Halaman tidak boleh memuat gaya inline berat; butuh gaya khusus → tambahkan `<style>` kecil di halamannya sendiri (jangan edit `style.css`). Link antarhalaman **relatif** (`divisi.html`). Setiap error API: `ui.toast(e.message,'error')` + `ui.showFieldErrors` bila ada `e.errors`.
Input tanggal: kirim `YYYY-MM-DD`; saat edit isi dengan `item.tanggal.slice(0,10)`.

---

## 7. Sinkronisasi & Checkpoint

A2 dan A3 bergantung pada fondasi A1. Fondasi diumumkan lewat **checkpoint** (commit di branch `anggota-1` dengan pesan diawali `[CHECKPOINT-n]`):

| Checkpoint | Isi | Dipakai A2/A3 untuk |
|---|---|---|
| **CP-1** (A1 step 5) | Backend fondasi: go.mod, paket bersama, model User/Divisi, DB, JWT, middleware, router, `main.go`, `/api/status` | Kompilasi kode backend |
| **CP-2** (A1 step 7) | Auth + CRUD Divisi API berjalan | Login/ambil token, uji manual |
| **CP-3** (A1 step 8) | Frontend fondasi (`style.css`, `config/ui/api/auth.js`) | Membuat halaman |
| **CP-4** (A1 step 9) | `testutil` | Menulis test |

**Cara menarik checkpoint (A2/A3):**
```bash
git fetch origin
git log origin/anggota-1 --oneline | grep CHECKPOINT      # cek sudah ada atau belum
git merge origin/anggota-1                                  # hanya merge, jangan rebase
```
Karena kepemilikan file tidak beririsan, merge ini seharusnya **tanpa konflik**. Ada konflik → berhenti, tanya manusia. Sambil menunggu checkpoint, tulis kode sesuai kontrak (tanpa kompilasi), lalu kompilasi setelah checkpoint tiba. A1 **harus** mendorong CP-1 secepat mungkin (step 1–5 dikerjakan lebih dulu, tanpa menunda).

## 8. Merge Akhir & Fase 2 (setelah semua selesai)

**Hosting: VPS dengan aaPanel** (Nginx + MySQL/MariaDB + SSL Let's Encrypt lewat panel). Backend: binary Go dijalankan Supervisor/Go project manager aaPanel di belakang Reverse Proxy. Frontend: website statis aaPanel. Wajib punya domain/subdomain yang mengarah ke IP VPS (mis. `api.<domain>` dan `app.<domain>`). CORS ditangani oleh aplikasi Go; **jangan** menambah header CORS di Nginx (header ganda = error CORS).

1. Manusia: di `main`, `git merge anggota-1`, `anggota-2`, `anggota-3` (tanpa konflik). Lalu `cd backend && go mod tidy && go build ./... && go test ./...`; jalankan backend + frontend lokal dan coba semua fitur.
2. **Fase 2** (step terakhir tiap anggota) dikerjakan setelah merge: `git checkout anggota-X && git merge main`, lalu kerjakan, push, dan manusia merge lagi ke `main`. Langkah yang butuh akun hosting/server ditandai **👤 MANUSIA** (agen menyiapkan berkas dan panduan, manusia mengeksekusi).
3. Video YouTube 5 menit: tiap anggota menjelaskan kode job desk sendiri (lihat `bahan-video.md` di folder anggota masing-masing). `.env` dan secret tidak boleh tampil.

## 9. Definition of Done Global

- [ ] Backend jalan, `GET /api/status` 200; frontend memanggil API produksi; HTTPS; CORS benar.
- [ ] Register, login, profil, logout; 3 CRUD dari frontend; non-admin ditolak 403 pada aksi admin; 401 → redirect login.
- [ ] Validasi 422 tampil di form; respons konsisten; tidak ada detail error internal bocor.
- [ ] Setiap anggota punya commit kode dari akun GitHub sendiri dan dapat menjelaskan kodenya.
- [ ] README lengkap (job desk, akun uji per role, tabel API, URL, video). `.env` tidak ada di repo.
