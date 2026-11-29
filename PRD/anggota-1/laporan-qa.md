# Laporan QA Pasca-Merge — A1 (Step 11)

Tanggal: 2026-11-29
Branch: `anggota-1` (sudah `git merge main`)
Lingkungan: backend Go/Fiber v3 + MySQL via `lerd-mysql` (port 3308), frontend statis `http://localhost:5500`, Chromium headless + Selenium.

## Verifikasi build

| Perintah | Hasil |
|---|---|
| `go mod tidy` | sukses, `go.mod`/`go.sum` tidak berubah |
| `go build ./...` | sukses |
| `go vet ./...` | sukses |
| `go test ./... -count=1` | hijau (`handler`, `validation`) |
| `node --check frontend/js/*.js` | sukses |

## Skenario QA

| # | Skenario | Hasil | Catatan |
|---|---|---|---|
| 1 | Register user baru lewat UI | Lulus | 201, redirect `login.html` |
| 2 | Register kirim `role:"admin"` | Lulus | Respons tetap `user` |
| 3 | Login user hasil register | Lulus | Sapaan `Halo, Registrasi QA (user)` |
| 4 | Dashboard 3 kartu jumlah data | Lulus | `/divisi`, `/pengurus`, `/kegiatan` semua 200 |
| 5 | Login admin | Lulus | Sapaan `Halo, Administrator (admin)` |
| 6 | Divisi create lewat UI | Lulus | 201, baris muncul |
| 7 | Divisi pagination | Lulus | Halaman 2 menampilkan data |
| 8 | Divisi search `Divisi QA` | Lulus | 1 baris (debounce 400 ms) |
| 9 | Divisi edit lewat UI | Lulus | 200, nama berubah |
| 10 | Divisi validasi `nama="X"` | Lulus | 422, pesan tampil di bawah field |
| 11 | Divisi: user POST / tanpa token GET | Lulus | 403 / 401 |
| 12 | Pengurus create lewat UI | Lulus | 201, kolom Divisi berisi `Divisi QA Edit` (Preload) |
| 13 | Pengurus filter divisi + search NIM | Lulus | 1 baris |
| 14 | Pengurus edit lewat UI | Lulus | 200, jabatan berubah |
| 15 | Pengurus validasi kosong + user POST | Lulus | 422 per field / 403 |
| 16 | Kegiatan create lewat UI sebagai user | Lulus | 201, `divisi` tampil, badge status benar |
| 17 | Kegiatan edit lewat UI sebagai user | Lulus | 200, status & tanggal berubah |
| 18 | Kegiatan filter status + divisi + search | Lulus | 1 baris |
| 19 | Kegiatan validasi + user DELETE | Lulus | 422 / 403, tombol hapus tersembunyi untuk user |
| 20 | Kegiatan delete sebagai admin | Lulus | 200, detail berikutnya 404 |
| 21 | Token palsu di localStorage | Lulus | 401, redirect `login.html` |
| 22 | Console browser | Lulus | Tanpa error JS; 3 error jaringan 4xx berasal dari percobaan 401/422/403 yang disengaja |

## Verifikasi tambahan

- Hapus Divisi yang masih dipakai Pengurus → **409** dengan pesan persis `Divisi masih digunakan oleh pengurus atau kegiatan`.
- Register tidak bisa menjadi admin; password tidak pernah muncul di respons.
- `dibuat_oleh` Kegiatan berasal dari JWT (diuji oleh test A3).
- Tidak ada bug yang ditemukan pada file milik A2/A3.

## Tertunda

| Item | Status | Alasan |
|---|---|---|
| Uji ulang dari URL produksi (incognito, checklist `docs/checklist-integrasi.md` A3) | **Tertunda** | VPS/aaPanel belum selesai disiapkan; backend & frontend belum online. |
| `README.md`, `docs/checklist-integrasi.md`, `404.html`, deploy frontend | Belum ada | Milik A3, Fase 2 step 7/8. |
| Deploy backend (binary, Supervisor, reverse proxy, SSL) | Belum ada | Milik A2, Fase 2 step 7. |

## Catatan produksi

- `frontend/js/config.js` sudah diubah ke `https://bb4.athafa.cloud/api` (commit `0f33e77`, sudah di-merge ke `main`).
- Karena memakai satu domain, aaPanel perlu rule Nginx pada website `bb4.athafa.cloud`: `location /api { proxy_pass http://127.0.0.1:8080; }`.
- `CORS_ALLOW_ORIGINS` di `.env` produksi harus `https://bb4.athafa.cloud`.
- Tidak ada `.env` atau secret yang di-commit.
