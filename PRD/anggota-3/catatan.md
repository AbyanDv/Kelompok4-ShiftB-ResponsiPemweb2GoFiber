# Catatan A3

Catatan masalah/konflik pada file milik anggota lain (baca saja, tidak diperbaiki di sini).

## Step 1

- Semua checkpoint A1 (CP-1 s.d. CP-4) sudah tersedia dan sudah di-merge ke branch `anggota-3`.
- Belum ada masalah kontrak yang ditemukan pada file A1/A2.
- **Step 4 (uji API):** MySQL80 lokal berjalan di port 3306, tetapi password `root` tidak diketahui (`.env.example` memakai password kosong). `go run ./cmd/api` tidak bisa dipakai untuk curl. Verifikasi setara dijalankan lewat `httptest` + sqlite `testutil` (file uji sementara, tidak di-commit): login admin/user, create user 201 (`dibuat_oleh` = id user), validasi 422 per field, `divisi_id` 9999 → 422, list filter+search 200 dengan Divisi ter-preload, update user 200 (`dibuat_oleh` tetap), delete user 403 (data tetap ada), delete admin 200, detail setelah hapus 404, tanpa token 401, filter status tidak valid 422. Semua lulus.
- **Step 5 (verifikasi browser):** belum bisa dijalankan penuh karena backend lokal butuh MySQL (password `root` tidak diketahui). Verifikasi yang sudah dijalankan: `node --check frontend/js/kegiatan.js` lulus; seluruh `id` yang dipakai JS ada di `kegiatan.html`; seluruh `name` field form (`judul, deskripsi, lokasi, tanggal, status, divisi_id`) ada dan cocok dengan `ui.showFieldErrors`. **Tindak lanjut:** QA pasca-merge A1 (`PRD/anggota-1/laporan-qa.md` #16–20) sudah menguji UI Kegiatan via Chromium headless + Selenium: create/edit sebagai user, filter status+divisi+search, validasi 422, tombol hapus tersembunyi untuk user, delete admin, dan console bersih — semuanya lulus. Uji ulang manual dari URL produksi tetap menunggu hosting aktif.
- **Lingkungan lokal:** `go.mod` A1 menargetkan Go `1.27.1`, sedangkan Go terpasang awalnya `1.27.0`. Build pertama gagal saat Go mencoba mengunduh toolchain `1.27.1` dari `sum.golang.org` (koneksi IPv6 terputus). `go.mod`/`go.sum` **tidak diubah**; workaround hanya pada env var per-perintah: `GOPROXY=https://goproxy.cn,https://proxy.golang.org,direct` dan `GOSUMDB=sum.golang.google.cn`. Setelah toolchain terunduh, `go version` di dalam `backend/` = `1.27.1`.
