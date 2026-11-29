# Checklist Integrasi & Periksa Sebelum Mengumpulkan — SIMORG

Terakhir diperbarui: 2026-11-29 (A3, Fase 2).
Legenda: ✅ sudah diverifikasi · ⏳ menunggu eksekusi manusia/server · ❌ belum.

Isi kolom **Bukti/URL** dengan hasil nyata (log, respons API, atau tangkapan layar).
Jangan centang hanya berdasarkan dokumen ini.

## A. Backend & Kontrak API

| # | Item | Bukti/URL | Status |
|---|---|---|---|
| 1 | `cd backend && go build ./...` sukses | build lokal (Go 1.27.1) | ✅ |
| 2 | `cd backend && go vet ./...` sukses | vet lokal | ✅ |
| 3 | `cd backend && go test ./... -count=1` hijau (`handler`, `validation`) | test A1 + A2 + A3 | ✅ |
| 4 | `GET /api/status` → 200, format `{success,message,data}` | | ⏳ |
| 5 | Migrasi otomatis + seed admin & user idempoten | `database.Migrate`, `SeedUsers` | ✅ |
| 6 | Register, login, profil, logout berjalan | QA A1 skenario 1–5, 21 | ✅ |
| 7 | **Registrasi publik tidak bisa menjadi admin** | kirim `role:"admin"` → tetap `user` (QA A1 #2) | ✅ |
| 8 | JWT HS256 ber-expire (`exp`, `iat`, `user_id`, `role`) | `internal/auth/token.go` + test | ✅ |
| 9 | Tanpa token/invalid → 401; role kurang → 403 | test A2/A3 | ✅ |
| 10 | CRUD Divisi lengkap (list, detail, create, update, delete) | QA A1 #6–11 | ✅ |
| 11 | CRUD Pengurus lengkap + Preload Divisi | QA A1 #12–15, test A2 | ✅ |
| 12 | CRUD Kegiatan lengkap + Preload Divisi | QA A1 #16–20, test A3 | ✅ |
| 13 | Pagination (`page`, `limit` maks 100) + `meta.total`/`total_pages` | `internal/pagination` + test | ✅ |
| 14 | Search & filter: Divisi `nama`; Pengurus `divisi_id`; Kegiatan `divisi_id`, `status` | test A2/A3 | ✅ |
| 15 | Validasi → 422 dengan `errors` per field (nama field = tag JSON) | QA A1 #10/#15/#19, test A3 | ✅ |
| 16 | Respons konsisten `{success,message,data,errors,meta}`; detail internal tidak bocor | `internal/response`, `middleware/error_handler.go` | ✅ |
| 17 | Status code tepat: 200/201/400/401/403/404/409/422/500 | test A1/A2/A3 | ✅ |
| 18 | Hapus Divisi yang masih dipakai → 409 | QA A1 verifikasi tambahan | ✅ |
| 19 | `divisi_id` tidak ada → 422 `{"divisi_id":"divisi tidak ditemukan"}` | test A2/A3 | ✅ |
| 20 | CORS memakai `CORS_ALLOW_ORIGINS` dari env, bukan hard-code | `internal/router/app.go` | ✅ |
| 21 | `backend/docs/openapi.yaml` ada dan cocok dengan endpoint nyata | milik A2 | ⏳ |
| 22 | Binary backend dibuild dengan versi Go yang memenuhi `go.mod` (`go 1.27.1`) | `go version` di backend = 1.27.1 | ✅ |

## B. Frontend & Hak Akses

| # | Item | Bukti/URL | Status |
|---|---|---|---|
| 23 | Halaman: index, login, register, profil, divisi, pengurus, kegiatan, 404 | `frontend/*.html` | ✅ |
| 24 | Urutan script `config.js → ui.js → api.js → auth.js → halaman` | semua halaman | ✅ |
| 25 | Login/register/profil/logout dari UI | QA A1 #1–5 | ✅ |
| 26 | CRUD 3 resource dari UI | QA A1 #6–20 | ✅ |
| 27 | Tombol aksi admin tersembunyi untuk user biasa | QA A1 #19 | ✅ |
| 28 | **403 diuji dengan akun non-admin** (POST/PUT/DELETE khusus admin) | test A2/A3 + QA A1 #11/#15/#19 | ✅ |
| 29 | Hapus token → redirect `login.html`; 401 selain login → hapus sesi | QA A1 #21, `api.js` | ✅ |
| 30 | Semua data dirender lewat `ui.escape` (XSS dasar) | `divisi.js`, `pengurus.js`, `kegiatan.js` | ✅ |
| 31 | `node --check frontend/js/*.js` bebas error sintaks | QA A1 | ✅ |
| 32 | Halaman Kegiatan: filter status + divisi + search, badge, pagination | QA A1 #18 | ✅ |

## C. Deploy & Produksi

| # | Item | Bukti/URL | Status |
|---|---|---|---|
| 33 | Backend online HTTPS, `PORT` dari env, secret acak | panduan A2 | ⏳ |
| 34 | Frontend online HTTPS (aaPanel, static) | `deploy/frontend/DEPLOY-FRONTEND.md` | ⏳ |
| 35 | `frontend/js/config.js` memakai URL API produksi, bukan localhost | `https://bb4.athafa.cloud/api` | ✅ |
| 36 | Tab Network produksi tidak ada request ke `localhost`/`127.0.0.1` | checklist deploy §7 | ⏳ |
| 37 | Refresh `divisi.html`, `pengurus.html`, `kegiatan.html`, `profil.html` tidak 404 | `error_page 404 /404.html;` | ⏳ |
| 38 | Console bersih: tanpa error CORS/mixed-content | checklist deploy §7 | ⏳ |
| 39 | `CORS_ALLOW_ORIGINS` produksi memuat origin frontend | `.env` server (tidak di-commit) | ⏳ |
| 40 | Tidak ada header CORS ganda di Nginx + aplikasi | checklist deploy §6 | ⏳ |
| 41 | Tidak ada `.env` di repo | `git ls-files \| grep -i "\.env"` → hanya `.env.example` | ✅ |
| 42 | Tidak ada `.env`/secret di web root frontend | checklist deploy §8 | ⏳ |

## D. Dokumentasi & Pengumpulan

| # | Item | Bukti/URL | Status |
|---|---|---|---|
| 43 | `README.md` lengkap: deskripsi, anggota & job desk, teknologi, cara run, URL, akun uji, tabel API, struktur, video | `README.md` | ⏳ |
| 44 | Tabel API README dicek terhadap kode (endpoint, auth, role) | `README.md` + `*_routes.go` | ✅ |
| 45 | Akun uji tiap role tercantum | admin@simorg.test / user@simorg.test | ✅ |
| 46 | Link video YouTube tiap anggota | placeholder di README | ⏳ |
| 47 | Setiap anggota punya commit dari akun GitHub sendiri dan bisa menjelaskan kodenya | riwayat git per branch | ⏳ |
| 48 | `.env` dan secret tidak tampil di video | — | ⏳ |

## E. Uji akhir dari URL produksi (incognito)

- [ ] Buka frontend HTTPS, login admin & user.
- [ ] Register akun baru; pastikan role = `user`.
- [ ] CRUD Divisi, Pengurus, Kegiatan.
- [ ] User biasa: tombol hapus/admin tidak tampil; aksi admin via API → 403.
- [ ] Hapus token → halaman terlindungi redirect ke login.
- [ ] Refresh tiap halaman `.html` langsung → bukan 404.
- [ ] Network: semua request ke domain produksi (HTTPS), tidak ada localhost.
- [ ] Console: tanpa error CORS/mixed-content.
- [ ] Halaman tak dikenal → `404.html`.

## Catatan

- Item ⏳ bergantung pada VPS/aaPanel dan akun hosting; lihat `deploy/frontend/DEPLOY-FRONTEND.md` (A3) dan panduan A2.
- QA lengkap A1 pasca-merge: `PRD/anggota-1/laporan-qa.md`.
