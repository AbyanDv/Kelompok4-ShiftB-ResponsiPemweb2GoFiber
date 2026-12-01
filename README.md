# SIMORG

**Sistem Informasi Pencatatan Kegiatan Organisasi.**

Aplikasi web untuk mencatat tiga hal: **divisi**, **pengurus**, dan **kegiatan**.
Backend-nya Go + Fiber v3 + GORM + MySQL. Frontend-nya HTML, CSS, dan JavaScript biasa, tanpa build tool.

Dengan SIMORG, organisasi bisa:

- mendaftar dan login (admin atau user),
- mengelola divisi, pengurus, dan kegiatan lewat browser,
- mencari, memfilter, dan membuka halaman data,
- melihat divisi yang menempel pada pengurus dan kegiatan.

---

## Siapa mengerjakan apa

| Anggota | Nama | Bagian yang dikerjakan |
|---|---|---|
| A1 | Abyan Devadi | Fondasi backend, autentikasi, CRUD Divisi, halaman login/register/dashboard/profil/divisi, CSS dan JS bersama |
| A2 | Hafish Athallah | CRUD Pengurus, halaman pengurus, dokumentasi API, deploy backend |
| A3 | Rasta Listiadi | CRUD Kegiatan, halaman kegiatan, deploy frontend, README dan checklist integrasi |

Singkatnya: A1 membuat pondasi, A2 menambah Pengurus, A3 menambah Kegiatan. Ketiganya dipakai bersama di akhir.

---

## Menjalankan di laptop

Butuh: **Go 1.27.1**, MySQL/MariaDB, dan Python.

1. Clone repo.

   ```bash
   git clone https://github.com/AbyanDv/Kelompok4-ShiftB-ResponsiPemweb2GoFiber.git SIMORG
   cd SIMORG
   ```

2. Buat database `simorg`.

   ```bash
   mysql -u root -p -e "CREATE DATABASE simorg CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
   ```

3. Siapkan environment backend.

   ```bash
   cd backend
   cp .env.example .env
   ```

   Isi `DB_*` sesuai database lokal, dan `JWT_SECRET` minimal 32 karakter acak.
   `.env` tidak boleh di-commit.

4. Jalankan backend.

   ```bash
   go run ./cmd/api
   ```

   Cek di browser: `http://localhost:8080/api/status`.

5. Jalankan frontend di terminal lain.

   ```bash
   cd frontend
   python -m http.server 5500
   ```

   Buka `http://localhost:5500`.

Saat backend pertama kali jalan, tabel dibuat otomatis dan data contoh diisi:
2 user, 3 divisi, 3 pengurus, 3 kegiatan.

---

## Akun untuk mencoba

| Role | Email | Password |
|---|---|---|
| admin | `admin@simorg.test` | `Admin12345!` |
| user | `user@simorg.test` | `User12345!` |

Register publik selalu membuat akun **user**, bukan admin.

---

## Endpoint API

Semua diawali `/api`. Endpoint yang butuh login memakai header:
`Authorization: Bearer <token>`.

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

Daftar endpoint menerima `page`, `limit`, `search`, plus `divisi_id` dan `status` untuk kegiatan.

Respons sukses memakai `success`, `message`, `data`, dan `meta` untuk daftar.
Respons gagal memakai `success: false`, `message`, dan `errors` bila validasi gagal.

---

## Deployment

| Layanan | URL |
|---|---|
| Frontend | `https://bb4.athafa.cloud` |
| API | `https://bb4.athafa.cloud/api` |

Pada skema satu domain, path `/api` di-proxy ke backend di port 8080.
Panduan ada di `deploy/backend/` dan `deploy/frontend/`.

---

## Pengujian

```bash
cd backend
go test ./... -count=1
```

---

## Video

Tiap anggota menjelaskan kode sesuai job desknya:

| Anggota | Tautan |
|---|---|
| A1 | `<isi tautan YouTube>` |
| A2 | `<isi tautan YouTube>` |
| A3 | [Penjelasan A3 — CRUD Kegiatan, Halaman Kegiatan & Deploy Frontend](https://youtu.be/imnAwGWolOA) |

Saat video dibuat, jangan tampilkan `.env`, token, atau password asli.
