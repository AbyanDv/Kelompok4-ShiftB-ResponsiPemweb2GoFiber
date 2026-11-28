# Anggota 3 — Step 8: README, Checklist Integrasi & Bahan Video

**Prasyarat:** `main` gabungan 3 anggota; URL produksi tersedia dari manusia (jika belum, tulis placeholder lalu isi kemudian).

## File yang dibuat
`README.md` (root), `docs/checklist-integrasi.md`, `PRD/anggota-3/bahan-video.md`

## Instruksi
1. **README.md** wajib memuat (sesuai ketentuan responsi):
   1. Nama & deskripsi aplikasi (SIMORG) + fitur utama.
   2. **Anggota & job desk** dengan tabel `Nama | NIM | Job desk | Endpoint atau halaman yang dikerjakan` (isi nama & NIM nyata dari manusia; job desk dari §4 spesifikasi: A1 = fondasi, auth, CRUD Divisi, halaman login/register/dashboard/profil/divisi; A2 = CRUD Pengurus, openapi, deploy backend; A3 = CRUD Kegiatan, deploy frontend, README/dokumentasi).
   3. Teknologi.
   4. **Cara menjalankan** lokal: prasyarat, clone, DB, `backend/.env` dari `.env.example`, `go run ./cmd/api`, frontend via `cd frontend && python -m http.server 5500`, akses `http://localhost:5500`.
   5. **URL deployment** frontend & backend.
   6. **Akun uji untuk setiap role** (akun demo): admin `admin@simorg.test` / `Admin12345!`, user `user@simorg.test` / `User12345!` (hanya akun demo; sesuaikan bila password produksi diubah).
   7. **Tabel dokumentasi API** (Method | Endpoint | Keterangan | Auth | Role) untuk semua endpoint §6.2, plus contoh format respons sukses/gagal dan query pagination/filter. Sebutkan juga `backend/docs/openapi.yaml`.
   8. Struktur proyek singkat & **tautan video YouTube** (placeholder bila belum ada).
2. **docs/checklist-integrasi.md**: salin daftar "Periksa sebelum mengumpulkan" dari dokumen responsi menjadi checklist centang + kolom bukti/URL; tambah baris "Registrasi publik tidak bisa menjadi admin", "403 diuji dengan akun non-admin", "tidak ada `.env` di repo (`git ls-files | grep .env`)", dan "binary backend dibuild dengan versi Go yang memenuhi go.mod".
3. **bahan-video.md**: file yang ditunjukkan (model/repo/service/handler/routes Kegiatan, `kegiatan.html/js`, `404.html`, README) dan poin penjelasan 5–8 per bagian: filter ganda + search, parsing tanggal & validasi `datetime`, `dibuat_oleh` dari JWT, hak akses user vs admin pada Kegiatan, cara frontend memanggil API produksi & CORS, deploy frontend di aaPanel (website statis, running directory `/frontend`, SSL) & kenapa tidak 404 saat refresh. Anda wajib bisa menjelaskan semuanya.
4. Verifikasi isi README terhadap kode sebenarnya (endpoint, status, role) — jangan menyalin dari spesifikasi tanpa mengecek.

## Commit & push
`git add README.md docs PRD/anggota-3 && git commit -m "docs(anggota-3): readme, checklist integrasi, bahan video [step-8]" && git push`

## Selesai jika
- [ ] README memuat seluruh 8 butir di atas dan akurat.
- [ ] Siap menjelaskan job desk sendiri di video (kode + cara kerja).
