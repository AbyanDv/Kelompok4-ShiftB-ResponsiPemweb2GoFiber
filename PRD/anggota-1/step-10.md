# Anggota 1 — Step 10: Halaman Frontend (Login, Register, Dashboard, Profil, Divisi)

**Prasyarat:** CP-3 selesai (step 8) dan Divisi API (step 7).

## File yang dibuat
`frontend/{login,register,index,profil,divisi}.html`, `frontend/js/{login,register,dashboard,profil,divisi}.js`

## Instruksi (semua halaman mengikuti kerangka §6.6)
1. **login.html / login.js** (publik): form email + password; tombol loading; sukses → `auth.saveSession(res.data)` → `index.html`. Gagal → toast + `showFieldErrors` bila 422. Jika sudah login → redirect `index.html`. Tautan ke register.
2. **register.html / register.js** (publik): form nama, email, password (+ konfirmasi password di sisi klien). Sukses → toast "Registrasi berhasil" → arahkan ke `login.html`. Tampilkan pesan validasi dari server di bawah field. **Tidak ada pilihan role.**
3. **index.html / dashboard.js** (terlindungi): sapaan "Halo, {nama} ({role})" dan kartu menu ke Divisi, Pengurus, Kegiatan. Boleh menampilkan jumlah data lewat `api.get('/divisi',{limit:1})` dst. → `meta.total` (gunakan `Promise.allSettled` agar halaman tetap tampil bila salah satu gagal).
4. **profil.html / profil.js** (terlindungi): ambil `GET /auth/profile`, tampilkan nama, email, role, tanggal bergabung. Tombol Logout.
5. **divisi.html / divisi.js** (terlindungi): tabel (No, Nama, Deskripsi, Aksi) + kolom pencarian (debounce ~400 ms) + pagination + status "Memuat…" + pesan kosong. Tombol **Tambah/Edit/Hapus hanya untuk admin** (`auth.isAdmin()`). Form di `<dialog id="formDialog" class="modal">`; simpan → `api.post/put`; 422 → `showFieldErrors`; 409 (nama ganda / divisi dipakai) → toast error; hapus → `ui.confirm`. Setelah aksi, muat ulang daftar & toast sukses.

## Verifikasi (manual, backend + frontend lokal)
- Register user baru → login → dashboard.
- Akses `divisi.html` tanpa login → diarahkan ke login. Hapus token manual (DevTools) lalu aksi apa pun → 401 → diarahkan ke login.
- Login `user@simorg.test`: tombol admin tidak tampil. Login `admin@simorg.test`: CRUD Divisi penuh, validasi tampil di bawah field.
- Console browser bersih dari error.

## Commit & push
`git add frontend && git commit -m "feat(anggota-1): halaman login register dashboard profil divisi [step-10]" && git push`

## Selesai jika
- [ ] Semua halaman berfungsi dan memakai API dari `config.js`.
- [ ] Semua data ke `innerHTML` melewati `ui.escape`.
