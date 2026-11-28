# Anggota 3 — Step 5: Frontend Halaman Kegiatan

**Prasyarat:** Step 4; **CP-3** (frontend fondasi) sudah di-merge.

## File yang dibuat
`frontend/kegiatan.html`, `frontend/js/kegiatan.js`

## Instruksi
Ikuti kerangka & API frontend §6.6 (jangan mengubah `ui.js/api.js/auth.js/style.css`).
1. **kegiatan.html**: toolbar (pencarian, `<select id="filterStatus">` semua/rencana/berjalan/selesai/batal, `<select id="filterDivisi">`, tombol "Tambah Kegiatan" — **tampil untuk semua pengguna login**), tabel (No, Judul, Tanggal, Lokasi, Divisi, Status, Aksi), pagination, `<dialog id="formDialog" class="modal">` dengan form: `judul`, `deskripsi` (textarea), `lokasi`, `tanggal` (`type="date"`), `status` (select), `divisi_id` (select).
2. **kegiatan.js**:
   - `auth.requireLogin(); ui.renderNav('kegiatan');`
   - Muat divisi (`GET /divisi?limit=100`) untuk filter & dropdown.
   - Daftar: `GET /kegiatan` dengan `page, limit, search (debounce 400ms), status, divisi_id`; status ditampilkan sebagai `badge` berwarna (rencana=info, berjalan=warning, selesai=success, batal=danger); tanggal via `ui.formatDate`; loading & pesan kosong.
   - Tambah/Edit (edit mengisi `tanggal` dengan `item.tanggal.slice(0,10)`); 422 → `ui.showFieldErrors`; sukses → toast + muat ulang.
   - **Edit: semua yang login. Hapus: hanya admin** (`auth.isAdmin()`), dengan `ui.confirm`. Backend tetap penentu 403.
   - Semua data dirender via `ui.escape`.

## Verifikasi (manual)
Login user: tambah & edit berhasil, tombol hapus tidak tampil. Login admin: hapus berhasil. Validasi (judul pendek, tanggal kosong) tampil di bawah field; filter, search, pagination bekerja; console bersih.

## Commit & push
`git add frontend/kegiatan.html frontend/js/kegiatan.js && git commit -m "feat(anggota-3): halaman kegiatan [step-5]" && git push`

## Selesai jika
- [ ] CRUD Kegiatan dapat dijalankan penuh dari browser dengan hak akses sesuai role.
