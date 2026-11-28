# Anggota 3 — Step 7: Fase 2 — Deploy Frontend di VPS dengan aaPanel (Pasca-Merge)

**Prasyarat:** `main` sudah berisi gabungan 3 anggota; `git checkout anggota-3 && git merge main`. **👤 MANUSIA** mengeksekusi langkah di aaPanel. Nama menu bisa sedikit berbeda antar versi.

## File yang dibuat
`frontend/404.html`, `deploy/frontend/DEPLOY-FRONTEND.md`

## Instruksi
1. **404.html**: halaman 404 sederhana bergaya `css/style.css` dengan tautan ke `index.html`.
2. **DEPLOY-FRONTEND.md** (aaPanel), urut:
   1. **Prasyarat:** domain/subdomain frontend (mis. `app.<domain>`) dengan A record → IP VPS; `frontend/js/config.js` sudah berisi URL API produksi (A1 step 11) — jika belum, minta A1 dan jangan deploy dulu.
   2. **Website:** *Website → Add site* → domain `app.<domain>`, tanpa PHP (*Pure static*), tanpa database.
   3. **Mengirim berkas (pilih satu):**
      - *Git di server:* `git clone <repo> /www/wwwroot/simorg` lalu di *Website → Settings → Site directory* set **Running directory** ke `/frontend` (sehingga hanya isi `frontend/` yang tampil di web; `backend/`, `PRD/`, `.git` tidak terekspos). Update: `git pull`.
      - *Upload manual:* upload **isi** folder `frontend/` ke root website lewat menu *Files* (tanpa folder `backend`/`PRD`).
   4. **HTTPS:** tab *SSL → Let's Encrypt* → centang domain → aktifkan *Force HTTPS*.
   5. **Halaman 404:** pada *Settings → Config* (atau *404 page* bila tersedia) pastikan `error_page 404 /404.html;`. Karena situs multi-halaman statis (satu `.html` per halaman) dengan tautan relatif, membuka/refresh `divisi.html`, `pengurus.html`, `kegiatan.html`, `profil.html` tidak menghasilkan 404.
   6. **Jangan** menambah header CORS atau proxy API di Nginx frontend; frontend memanggil API produksi langsung (`config.js`).
   7. 👤 Setelah URL frontend jadi, minta A2/manusia menambahkan `https://app.<domain>` ke `CORS_ALLOW_ORIGINS` di server backend lalu restart daemon.
   8. **Checklist uji dari URL produksi (jendela incognito):** login/register terbuka; register & login berhasil; tiap halaman bisa dibuka langsung & di-refresh tanpa 404; CRUD 3 resource; user biasa → tombol admin tersembunyi & aksi admin ditolak 403; hapus token → diarahkan ke login; **tab Network tidak ada request ke `localhost`**; console tanpa error CORS/mixed-content (semua HTTPS).
3. Pastikan tidak ada secret/berkas `.env` di web root frontend.

## Commit & push
`git add frontend/404.html deploy/frontend && git commit -m "chore(anggota-3): 404 dan panduan deploy frontend aaPanel [step-7]" && git push`

## Selesai jika
- [ ] 👤 Frontend online via HTTPS, memanggil API produksi, tanpa error CORS.
- [ ] Refresh halaman selain beranda tidak 404.
