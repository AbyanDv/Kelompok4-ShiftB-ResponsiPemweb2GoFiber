# Anggota 2 — Step 5: Frontend Halaman Pengurus

**Prasyarat:** Step 4; **CP-3** (frontend fondasi) sudah di-merge.

## File yang dibuat
`frontend/pengurus.html`, `frontend/js/pengurus.js`

## Instruksi
Ikuti kerangka & API frontend di §6.6 (jangan mengubah `ui.js/api.js/auth.js/style.css`).
1. **pengurus.html**: kerangka standar + toolbar (input pencarian, `<select id="filterDivisi">` "Semua divisi", tombol "Tambah Pengurus" yang hanya tampil untuk admin), tabel (No, Nama, NIM, Jabatan, Divisi, No HP, Aksi), container pagination, `<dialog id="formDialog" class="modal">` berisi form: `nama`, `nim`, `jabatan`, `no_hp`, `divisi_id` (`<select>`).
2. **pengurus.js**: 
   - Awal: `auth.requireLogin(); ui.renderNav('pengurus');`
   - Muat daftar divisi (`GET /divisi?limit=100`) untuk filter & dropdown form.
   - Muat daftar `GET /pengurus` dengan `page`, `limit`, `search` (debounce 400 ms), `divisi_id`; tampilkan `ui.setLoading`, baris kosong "Belum ada data" bila kosong; nama divisi dari `item.divisi.nama`.
   - Tambah/Edit di dialog (edit: isi form dari `GET /pengurus/:id`); simpan lewat `api.post/put`; sukses → tutup dialog, `ui.toast`, muat ulang; 422 → `ui.showFieldErrors(form, e.errors)`; 409 → toast pesan server.
   - Hapus: `ui.confirm` → `api.delete`.
   - Tombol Tambah/Edit/Hapus hanya untuk admin (`auth.isAdmin()`); backend tetap penentu 403.
   - Semua data yang dirender via `ui.escape`.

## Verifikasi (manual; backend & frontend lokal)
Login admin: CRUD lengkap, validasi tampil di bawah field, NIM ganda → toast error, filter divisi & pencarian & pagination bekerja. Login user: tombol aksi tidak tampil. Tanpa login → redirect ke `login.html`. Console bersih.

## Commit & push
`git add frontend/pengurus.html frontend/js/pengurus.js && git commit -m "feat(anggota-2): halaman pengurus [step-5]" && git push`

## Selesai jika
- [ ] CRUD Pengurus dapat dijalankan penuh dari browser.
- [ ] Ada status memuat serta pesan berhasil/gagal.
