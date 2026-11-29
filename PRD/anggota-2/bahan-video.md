# Bahan Video A2 — Hafish Athallah

Durasi target: 5 menit. Tunjukkan kode milik A2 saja, lalu singgung dokumentasi API dan
deploy. Jangan buka `.env`, token, atau password asli saat merekam.

## 1. Alur request CRUD Pengurus

File yang ditunjukkan:

- `backend/internal/model/pengurus.go`
- `backend/internal/repository/pengurus_repository.go`
- `backend/internal/service/pengurus_service.go`
- `backend/internal/handler/pengurus_handler.go`
- `backend/internal/router/pengurus_routes.go`
- `backend/internal/handler/pengurus_handler_test.go`

Poin penjelasan:

1. `init()` di `pengurus.go` mendaftarkan model ke registry supaya `AutoMigrate` membuat
   tabel `pengurus` dengan `nim` unik dan FK `divisi_id` (`OnDelete: RESTRICT`).
2. Request masuk lewat group `/api/pengurus`; `middleware.Auth` mengisi `user_id` dan
   `role` dari JWT sebelum handler dipanggil.
3. Untuk POST/PUT/DELETE, `HanyaPeran(model.RoleAdmin)` dipasang **sebelum** handler,
   sehingga user biasa ditolak `403` lebih awal, bukan setelah validasi body.
4. Handler tipis: `ParseID` untuk path (`400` bila bukan angka > 0), lalu
   `BindAndValidate` untuk body (`400` body rusak, `422` field tidak valid).
5. Service mengecek keberadaan divisi: bila tidak ada, hasilnya `422` dengan
   `errors.divisi_id = "divisi tidak ditemukan"`; NIM duplikat dipetakan ke `409`.
6. Repository melakukan query GORM dengan `Preload("Divisi")`, `Count` sebelum
   `Limit/Offset` untuk `meta.total`, dan filter `nama`/`nim` memakai `LOWER LIKE`.
7. Test memakai `testutil.NewEnv(t)` (SQLite in-memory) dan `env.Do(...)` untuk membuktikan
   201/200 CRUD, 403 untuk user, 401 tanpa token, 422 validasi, 409 NIM ganda, dan filter.

## 2. Halaman Pengurus

File yang ditunjukkan:

- `frontend/pengurus.html`
- `frontend/js/pengurus.js`

Poin penjelasan:

1. Urutan script wajib `config.js → ui.js → api.js → auth.js → pengurus.js`.
2. Skrip dimulai dengan `auth.requireLogin()` dan `ui.renderNav('pengurus')`.
3. Daftar data diambil lewat `api.get('/pengurus', { page, limit, search, divisi_id })`.
4. Form memakai `<dialog id="formDialog" class="modal">` dengan atribut `name` sesuai
   field JSON (`nama`, `nim`, `jabatan`, `no_hp`, `divisi_id`).
5. Tombol Tambah/Edit/Hapus hanya tampil bila `auth.isAdmin()`, tetapi backend tetap
   menjadi penentu hak akses.
6. Semua nilai dirender dengan `ui.escape`; error API tampil lewat `ui.toast` dan
   `ui.showFieldErrors`; pagination memakai `ui.renderPagination`.

## 3. Dokumentasi API

File yang ditunjukkan: `backend/docs/openapi.yaml`.

Poin penjelasan:

1. OpenAPI 3.0.3 dengan server lokal `http://localhost:8080` dan produksi
   `https://bb4.athafa.cloud`.
2. Skema `bearerAuth` menjelaskan JWT yang dikirim lewat header `Authorization`.
3. Semua endpoint di spesifikasi didokumentasikan: status, auth, Divisi, Pengurus,
   Kegiatan, termasuk method GET/POST/PUT/DELETE.
4. Request body memuat batas validasi yang sama dengan tag `validate` di Go, misalnya
   `nim` 5-20 karakter dan `divisi_id` minimal 1.
5. Respons sukses memakai `ApiSuccess` + `data` + `meta` untuk daftar; error memakai
   `ApiError`, dengan `ValidationError` untuk `errors` per field.
6. TIap operasi mencantumkan `operationId`, ringkasan, dan kode status yang benar
   (200/201/400/401/403/404/409/422/500).

## 4. Deploy Backend aaPanel

File yang ditunjukkan:

- `deploy/backend/build.sh`
- `deploy/backend/.env.production.example`
- `deploy/backend/DEPLOY-BACKEND.md`
- `deploy/backend/simorg-api.service`

Poin penjelasan:

1. `build.sh` mengecek versi Go dari `backend/go.mod` lalu cross-compile dengan
   `CGO_ENABLED=0 GOOS=linux GOARCH=amd64` (bisa `arm64`).
2. Binary hasil build tidak boleh di-commit; hanya di-upload ke VPS.
3. `.env.production.example` berisi placeholder: `APP_ENV=production`, `PORT=8080`,
   DB lokal, `JWT_SECRET` dari `openssl rand -hex 32`, dan
   `CORS_ALLOW_ORIGINS=https://bb4.athafa.cloud`.
4. Folder aplikasi (`/www/wwwroot/simorg-api`) sengaja di luar web root agar `.env`
   tidak bisa diakses publik; izinnya `chmod 600`.
5. Proses dijalankan non-root dengan working directory yang sama dengan `.env`;
   Supervisor/Go Project digunakan bila ada, `simorg-api.service` sebagai cadangan.
6. Nginx menambahkan website `bb4.athafa.cloud` dan reverse proxy `/api` ke
   `http://127.0.0.1:8080` dengan header `Host $host`.
7. SSL Let's Encrypt + Force HTTPS aktif; port 8080 dan 3306 tetap ditutup dari luar.
8. Verifikasi produksi: `GET /api/status` → 200, login, CRUD, 401 tanpa token, 403 untuk
   user pada aksi admin, CORS tanpa header ganda, dan tidak ada request localhost.

## Urutan singkat saat rekaman

1. Tunjukkan model → repository → service → handler → routes Pengurus (1,5 menit).
2. Tunjukkan halaman `pengurus.html`/`pengurus.js` (1 menit).
3. Tunjukkan `openapi.yaml` dan test Step 6 (1 menit).
4. Tunjukkan empat berkas deploy dan jelaskan alur proxy/HTTPS (1,5 menit).

## Yang tidak boleh tampil di video

- Isi `.env`, `JWT_SECRET`, password admin/user, atau token Bearer asli.
- Panel/hosting yang menampilkan kredensial login.
- Binary hasil build yang belum dibersihkan dari folder commit.
