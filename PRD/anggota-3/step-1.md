# Anggota 3 — Step 1: Persiapan & Sinkronisasi

> Baca `PRD/spesification.md` penuh. Folder kerja Anda: `PRD/anggota-3/`. Anda memegang **CRUD Kegiatan** + **Deploy Frontend** + **README & dokumentasi**.
> Anda **tidak boleh** mengubah file milik A1/A2 (lihat §5) dan **tidak boleh** mengubah `go.mod`/`go.sum`.

## Instruksi
1. `git checkout main && git pull && git checkout -b anggota-3`.
2. Baca kontrak §6 dengan teliti, terutama §6.1 (model Kegiatan), §6.2 (validasi, filter, hak akses Kegiatan: **user boleh POST/PUT, hanya admin DELETE**), §6.5 (pola `*_routes.go`).
3. Baca (tanpa mengubah) `PRD/anggota-1/step-2.md` s.d. `step-5.md` untuk memahami paket yang akan Anda pakai.
4. Cek checkpoint: `git fetch origin && git log origin/anggota-1 --oneline | grep CHECKPOINT`.
   - Sudah ada `[CHECKPOINT-1]` → `git merge origin/anggota-1`.
   - Belum → tulis kode step 2–4 sesuai kontrak (tanpa kompilasi), cek lagi tiap selesai satu step, merge saat tersedia.
5. Siapkan `.env` lokal (salin dari `backend/.env.example`, **jangan commit**) dengan database lokal Anda sendiri.
6. Buat `PRD/anggota-3/catatan.md` berisi judul "Catatan A3".

## Verifikasi
Setelah CP-1 di-merge: `cd backend && go build ./...` sukses.

## Commit & push
`git add PRD/anggota-3 && git commit -m "chore(anggota-3): persiapan dan sinkronisasi [step-1]" && git push -u origin anggota-3`

## Selesai jika
- [ ] Branch `anggota-3` ada di GitHub.
- [ ] Memahami file apa saja yang menjadi milik Anda (§5).
