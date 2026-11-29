# SIMORG
> Sistem Informasi Pencatatan Kegiatan Organisasi

---

## 📌 Informasi Kelompok
- **Nomor Kelompok:** [Nomor Kelompok]
- **Shift Praktikum:** [Shift Praktikum]

---

## 👥 Anggota Kelompok

| No | Nama Lengkap | NIM | Shift Awal | Shift Akhir | Jobdesk / Kontribusi | Link Video Penjelasan |
|---|---|---|---|---|---|---|
| 1 | Abyan Devadi | [NIM] | [Shift Awal] | [Shift Akhir] | Fondasi backend, autentikasi, CRUD Divisi, halaman login/register/dashboard/profil/divisi, CSS dan JS bersama | [YouTube](https://youtu.be/LSPzxcQHwcM) |
| 2 | Hafish Athallah | [NIM] | [Shift Awal] | [Shift Akhir] | CRUD Pengurus, halaman pengurus, dokumentasi API, deploy backend | [YouTube/Drive](https://...) |
| 3 | Rasta Listiadi | [NIM] | [Shift Awal] | [Shift Akhir] | CRUD Kegiatan, halaman kegiatan, deploy frontend, README dan checklist integrasi | [YouTube/Drive](https://...) |

---

## 📖 Deskripsi Aplikasi

Organisasi kecil sering mencatat divisi, pengurus, dan kegiatan di tempat terpisah: grup chat, spreadsheet, atau buku catatan. Akibatnya data ganda, susah dicari, dan tidak ada satu sumber yang bisa dipercaya.

SIMORG menyatukan ketiganya dalam satu aplikasi web. Pengurus organisasi bisa mendaftar akun, login, lalu mengelola data divisi, pengurus, dan kegiatan lewat browser. Setiap pengurus dan kegiatan terhubung ke satu divisi, jadi struktur organisasi terlihat utuh, bukan sekadar daftar nama.

Target pengguna: pengurus organisasi atau panitia yang butuh administrasi sederhana tanpa harus memasang aplikasi tambahan. Cukup browser.

---

## ⚙️ Penjelasan Teknis

### 1. Teknologi (Tech Stack)
- **Backend:** Go 1.27.1 + Fiber v3 + GORM
- **Frontend:** HTML + CSS + JavaScript biasa (tanpa build tool, multi-halaman)
- **Database:** MySQL / MariaDB
- **Library / Package:** `golang-jwt/jwt v5` (token), `bcrypt` (hash password), `go-playground/validator` (validasi), `godotenv` (baca `.env`)

### 2. Fitur Utama & Modul
- **Autentikasi & Otorisasi:** register, login, profil, logout. Password di-hash dengan bcrypt, sesi memakai JWT ber-expire. Dua role: `admin` dan `user`. Register publik selalu menjadi `user`, jadi tidak ada yang bisa mendaftar sebagai admin.
- **Middleware:** penjaga token (401 kalau token tidak ada atau kedaluwarsa), penjaga role (403 kalau role tidak cukup), error handler global, logger, CORS, dan recover.
- **Divisi:** CRUD lengkap, hanya admin yang boleh menambah, mengubah, dan menghapus.
- **Pengurus:** CRUD lengkap dengan relasi ke divisi dan filter per divisi. NIM duplikat ditolak dengan status 409.
- **Kegiatan:** CRUD dengan relasi ke divisi, filter per divisi dan per status (`rencana`, `berlangsung`, `selesai`).
- **Pagination dan pencarian:** semua endpoint daftar menerima `page`, `limit`, dan `search`.
- **Respons konsisten:** sukses memakai `success`, `message`, `data`, dan `meta`. Gagal memakai `success: false`, `message`, dan `errors` saat validasi gagal.

### 3. Skema Data Singkat
- `users` — akun pengguna, punya kolom `role` (`admin` / `user`).
- `divisi` (1 : N) `pengurus` — satu divisi punya banyak pengurus.
- `divisi` (1 : N) `kegiatan` — satu divisi punya banyak kegiatan.
- `pengurus` — `nama`, `nim` (unik), `jabatan`, `no_hp`, `divisi_id`.
- `kegiatan` — `judul`, `deskripsi`, `lokasi`, `tanggal`, `status`, `divisi_id`, `dibuat_oleh`.

---

## 🚀 Panduan Instalasi Lokal

Butuh: **Go 1.27.1**, MySQL/MariaDB, dan Python (untuk server statis frontend).

```bash
# Clone repository
git clone https://github.com/AbyanDv/SIMORG.git
cd SIMORG

# Buat database
mysql -u root -p -e "CREATE DATABASE simorg CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# Konfigurasi environment backend
cd backend
cp .env.example .env
# Isi DB_HOST, DB_PORT, DB_USER, DB_PASS, DB_NAME sesuai database lokal.
# Isi JWT_SECRET minimal 32 karakter acak. File .env tidak boleh di-commit.

# Jalankan backend (tabel dibuat otomatis dan data contoh diisi saat pertama jalan)
go run ./cmd/api

# Jalankan frontend di terminal lain
cd ../frontend
python -m http.server 5500
```

Buka `http://localhost:5500`. Cek backend di `http://localhost:8080/api/status`.

### Akun untuk mencoba

| Role | Email | Password |
|---|---|---|
| admin | `admin@simorg.test` | `Admin12345!` |
| user | `user@simorg.test` | `User12345!` |

### Endpoint API

Semua diawali `/api`. Endpoint yang butuh login memakai header `Authorization: Bearer <token>`.

| Method | Endpoint | Siapa boleh |
|---|---|---|
| GET | `/status` | semua |
| POST | `/auth/register`, `/auth/login` | semua |
| GET | `/auth/profile`, POST `/auth/logout` | admin, user |
| GET | `/divisi`, `/divisi/:id` | admin, user |
| POST/PUT/DELETE | `/divisi` | admin |
| GET | `/pengurus`, `/pengurus/:id` | admin, user |
| POST/PUT/DELETE | `/pengurus` | admin |
| GET | `/kegiatan`, `/kegiatan/:id` | admin, user |
| POST/PUT | `/kegiatan` | admin, user |
| DELETE | `/kegiatan/:id` | admin |

### Pengujian

```bash
cd backend
go test ./... -count=1
```

---

## 🌐 Deployment

| Layanan | URL |
|---|---|
| Frontend | `https://bb4.athafa.cloud` |
| API | `https://bb4.athafa.cloud/api` |

Pada skema satu domain, path `/api` di-proxy ke backend di port 8080.
Panduan ada di `deploy/backend/` dan `deploy/frontend/`.

Saat membuat video, jangan tampilkan `.env`, token, atau password asli.
