# Anggota 1 — Step 11: Fase 2 (Pasca-Merge): Integrasi, QA, Bahan Video

**Prasyarat:** Manusia sudah merge `anggota-1/2/3` ke `main` (§8). Lakukan `git checkout anggota-1 && git merge main`.

## File yang dibuat/diubah
`frontend/js/config.js` (hanya setelah URL produksi ada), `PRD/anggota-1/laporan-qa.md`, `PRD/anggota-1/bahan-video.md`, serta `backend/go.mod`/`go.sum` bila `go mod tidy` perlu menyesuaikan.

## Instruksi
1. `cd backend && go mod tidy && go build ./... && go vet ./... && go test ./... -count=1`. Commit perubahan `go.mod/go.sum` jika ada.
2. Jalankan backend + frontend lokal (gabungan 3 anggota). Uji skenario penuh: register, login admin & user, 3 CRUD dari UI, relasi Divisi tampil di Pengurus & Kegiatan, pagination/search/filter, 403 untuk user, 401 → login. Catat hasil di `laporan-qa.md` (tabel: skenario, hasil, catatan). Bug di file milik A2/A3 → **laporkan** ke manusia, jangan ubah.
3. **👤 MANUSIA** memberi URL API produksi (dari A2 Fase 2). Ganti placeholder `GANTI-DENGAN-URL-API-PRODUKSI` di `frontend/js/config.js` dengan URL tersebut (HTTPS, berakhiran `/api`). Commit & push; beri tahu A3 agar frontend dideploy ulang.
4. Setelah semua online, uji ulang di **jendela incognito** dari URL produksi (checklist `docs/checklist-integrasi.md` milik A3).
5. Tulis `bahan-video.md` (≤1 halaman) berisi: file kode yang akan ditunjukkan di video dan 5–8 poin penjelasan per file (alur register→login→JWT, bcrypt, middleware `Auth` & `HanyaPeran` + kenapa urutan di depan handler, error handler global, validasi 422, pagination, registry model/router, `api.js` & penanganan 401). Pastikan Anda bisa menjelaskan **semuanya**.

## Commit & push
`git add PRD/anggota-1 frontend backend && git commit -m "chore(anggota-1): QA pasca-merge, URL produksi, bahan video [step-11]" && git push`

## Selesai jika
- [ ] Frontend produksi memanggil API produksi (bukan localhost).
- [ ] `laporan-qa.md` terisi dan semua skenario lulus (atau bug sudah dilaporkan).
- [ ] Tidak ada `.env`/secret di repo maupun video.
