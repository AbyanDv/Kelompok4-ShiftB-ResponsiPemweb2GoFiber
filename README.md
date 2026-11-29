# SIMORG — Sistem Informasi Pencatatan Kegiatan Organisasi

SIMORG adalah aplikasi web full-stack untuk mencatat **divisi**, **pengurus**, dan **kegiatan**
sebuah organisasi. Backend menyediakan REST API (Go + Fiber v3 + GORM), frontend berupa
halaman statis HTML/CSS/JavaScript tanpa build tool.

## Fitur utama

- Register, login, profil, dan logout dengan **JWT ber-expire** dan password **bcrypt**.
- Dua role: **admin** dan **user**; register publik selalu menjadi `user`.
- **3 CRUD** lengkap (list, detail, create, update, delete): Divisi, Pengurus, Kegiatan.
- Relasi **Pengurus → Divisi** dan **Kegiatan → Divisi** dengan **Preload**.
- Pagination + pencarian + filter pada semua endpoint daftar.
- Validasi request → **422** dengan pesan per field; respons API konsisten.
- Middleware auth (401) dan otorisasi role (403).
- Frontend multi-halaman yang memanggil API langsung.

## Anggota & job desk

| Nama | NIM | Job desk | Endpoint / halaman yang dikerjakan |
|---|---|---|---|
| Abyan Devadi | H1H024049 | Fondasi backend, auth, CRUD Divisi, UI inti | `/api/status`, `/api/auth/register`, `/api/auth/login`, `/api/auth/profile`, `/api/auth/logout`, `/api/divisi*`; `index.html`, `login.html`, `register.html`, `profil.html`, `divisi.html`; `internal/{config,database,auth,middleware,response,validation,pagination,apperror,testutil}`, `router` inti, `css/style.css`, `js/{config,ui,api,auth,login,register,dashboard,profil,divisi}.js` |
| Hafish Athallah | H1H024052 | CRUD Pengurus, dokumentasi OpenAPI, deploy backend | `/api/pengurus*`; `pengurus.html`, `js/pengurus.js`; `backend/docs/openapi.yaml`; `deploy/backend/*` |
| Rasta Listiadi | H1H024053 | CRUD Kegiatan, deploy frontend, README & dokumentasi | `/api/kegiatan*`; `kegiatan.html`, `404.html`, `js/kegiatan.js`; `deploy/frontend/*`; `README.md`, `docs/checklist-integrasi.md` |

## Teknologi

| Bagian | Teknologi |
|---|---|
| Backend | Go 1.27.1, Fiber v3, GORM, MySQL/MariaDB (opsi PostgreSQL), go-playground/validator v10, golang-jwt v5, bcrypt |
| Frontend | HTML, CSS, JavaScript vanilla (tanpa build tool), multi-halaman |
| Database | MySQL/MariaDB (default), PostgreSQL (opsional) |
| Deploy | VPS + aaPanel (Nginx, SSL Let's Encrypt), backend sebagai service/reverse proxy |

## Cara menjalankan lokal

**Prasyarat:** Go **1.27.1** (sesuai `backend/go.mod`), MySQL/MariaDB atau PostgreSQL,
Python (untuk server statis frontend).

1. Clone repo:

   ```bash
   git clone https://github.com/AbyanDv/SIMORG.git
   cd SIMORG
   ```

2. Siapkan database (contoh MySQL):

   ```bash
   mysql -u root -p -e "CREATE DATABASE simorg CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
   ```

3. Siapkan environment backend:

   ```bash
   cd backend
   cp .env.example .env        # Windows PowerShell: Copy-Item .env.example .env
   ```

   Sesuaikan `.env` (minimal `DB_*`, `JWT_SECRET` acak ≥ 32 karakter, `CORS_ALLOW_ORIGINS`).
   **Jangan commit `.env`.** Tabel dibuat otomatis (AutoMigrate) dan akun demo di-seed saat start.

4. Jalankan backend:

   ```bash
   go run ./cmd/api
   ```

   API tersedia di `http://localhost:8080`; cek `http://localhost:8080/api/status`.

5. Jalankan frontend statis (terminal lain):

   ```bash
   cd frontend
   python -m http.server 5500
   ```

   Buka **http://localhost:5500**. `frontend/js/config.js` otomatis memakai
   `http://localhost:8080/api` saat hostname `localhost`/`127.0.0.1`.

6. Uji otomatis (opsional):

   ```bash
   cd backend
   go test ./... -count=1
   ```

## URL deployment

| Layanan | URL |
|---|---|
| Frontend | `https://bb4.athafa.cloud` |
| Backend / API | `https://bb4.athafa.cloud/api` |

API produksi sudah diatur di `frontend/js/config.js`. Pada skema satu domain, path `/api`
di-proxy ke backend oleh pemilik server (lihat `deploy/backend/` milik A2); panduan frontend
ada di `deploy/frontend/DEPLOY-FRONTEND.md`.

> Jika hosting belum aktif, gunakan langkah **Cara menjalankan lokal** di atas.

## Akun uji

| Role | Email | Password |
|---|---|---|
| admin | `admin@simorg.test` | `Admin12345!` |
| user | `user@simorg.test` | `User12345!` |

Akun demo di-seed otomatis dan idempoten. Ganti password di produksi bila perlu.
Register publik tidak dapat memilih role admin.

## Dokumentasi API

Semua endpoint berprefix `/api`. `Auth` = wajib header `Authorization: Bearer <token>`.

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/status` | Status API | – | – |
| POST | `/api/auth/register` | Daftar akun (selalu `user`) | – | – |
| POST | `/api/auth/login` | Login, dapat token | – | – |
| GET | `/api/auth/profile` | Profil user login | ✔ | admin, user |
| POST | `/api/auth/logout` | Logout | ✔ | admin, user |
| GET | `/api/divisi` | Daftar divisi (pagination/search) | ✔ | admin, user |
| GET | `/api/divisi/:id` | Detail divisi | ✔ | admin, user |
| POST | `/api/divisi` | Tambah divisi | ✔ | admin |
| PUT | `/api/divisi/:id` | Ubah divisi | ✔ | admin |
| DELETE | `/api/divisi/:id` | Hapus divisi (409 bila dipakai) | ✔ | admin |
| GET | `/api/pengurus` | Daftar pengurus (pagination/search/`divisi_id`) | ✔ | admin, user |
| GET | `/api/pengurus/:id` | Detail pengurus | ✔ | admin, user |
| POST | `/api/pengurus` | Tambah pengurus | ✔ | admin |
| PUT | `/api/pengurus/:id` | Ubah pengurus | ✔ | admin |
| DELETE | `/api/pengurus/:id` | Hapus pengurus | ✔ | admin |
| GET | `/api/kegiatan` | Daftar kegiatan (pagination/search/`divisi_id`/`status`) | ✔ | admin, user |
| GET | `/api/kegiatan/:id` | Detail kegiatan | ✔ | admin, user |
| POST | `/api/kegiatan` | Tambah kegiatan (`dibuat_oleh` dari token) | ✔ | admin, user |
| PUT | `/api/kegiatan/:id` | Ubah kegiatan | ✔ | admin, user |
| DELETE | `/api/kegiatan/:id` | Hapus kegiatan | ✔ | admin |

Spesifikasi OpenAPI: `backend/docs/openapi.yaml`.

### Query daftar

- `page` (default `1`), `limit` (default `10`, maks `100`), `search`.
- Pengurus: filter `divisi_id`.
- Kegiatan: filter `divisi_id` dan `status` (`rencana|berjalan|selesai|batal`).
- Pencarian: Divisi → `nama`; Pengurus → `nama`, `nim`; Kegiatan → `judul`, `lokasi`.
- Urutan default: Divisi/Pengurus `id DESC`; Kegiatan `tanggal DESC, id DESC`.

### Contoh respons

Sukses:

```json
{ "success": true, "message": "Data berhasil diambil", "data": { "id": 1 } }
```

Sukses daftar:

```json
{
  "success": true,
  "message": "Data kegiatan berhasil diambil",
  "data": [],
  "meta": { "page": 1, "limit": 10, "total": 0, "total_pages": 0 }
}
```

Gagal validasi (422):

```json
{
  "success": false,
  "message": "Validasi gagal",
  "errors": { "judul": "minimal 3 karakter", "tanggal": "format tanggal harus YYYY-MM-DD" }
}
```

Login (200) — `data`:

```json
{
  "token": "<jwt>",
  "token_type": "Bearer",
  "expires_in": 86400,
  "user": { "id": 1, "nama": "Administrator", "email": "admin@simorg.test", "role": "admin" }
}
```

Kode status: `200` ok, `201` create, `400` body/ID/token format salah, `401` token
tidak ada/invalid/expired atau login salah, `403` role tidak cukup, `404` tidak ditemukan,
`409` duplikat/divisi masih dipakai, `422` validasi gagal, `500` generik.

## Struktur proyek

```
SIMORG/
├── backend/
│   ├── cmd/api/main.go
│   ├── internal/
│   │   ├── apperror/ auth/ config/ database/ middleware/ pagination/
│   │   ├── response/ validation/ testutil/
│   │   ├── model/        # user, divisi, pengurus, kegiatan, registry
│   │   ├── repository/   # query GORM per resource
│   │   ├── service/      # logika bisnis
│   │   ├── handler/      # HTTP handler + DTO
│   │   └── router/       # app, router, *_routes.go
│   ├── docs/openapi.yaml
│   ├── .env.example
│   └── go.mod
├── frontend/
│   ├── *.html            # index, login, register, profil, divisi, pengurus, kegiatan, 404
│   ├── css/style.css
│   └── js/               # config, ui, api, auth, dan skrip per halaman
├── deploy/
│   ├── backend/          # panduan deploy backend (A2)
│   └── frontend/         # panduan deploy frontend aaPanel (A3)
├── docs/checklist-integrasi.md
└── PRD/                  # spesifikasi & step tiap anggota
```

## Video presentasi

| Anggota | Tautan video |
|---|---|
| Abyan Devadi (A1) | `<isi tautan YouTube A1>` |
| Hafish Athallah (A2) | `<isi tautan YouTube A2>` |
| Rasta Listiadi (A3) | `<isi tautan YouTube A3>` |

Video menjelaskan kode sesuai job desk masing-masing. `.env`, token, dan secret tidak
ditampilkan.
