# Anggota 2 — Step 1: Persiapan & Sinkronisasi

> Baca `PRD/spesification.md` penuh. Folder kerja Anda: `PRD/anggota-2/`. Anda memegang **CRUD Pengurus** + **Deploy Backend** + **openapi.yaml**.
> Anda **tidak boleh** mengubah file milik A1/A3 (lihat §5) dan **tidak boleh** mengubah `go.mod`/`go.sum`.

## Instruksi
1. `git checkout main && git pull && git checkout -b anggota-2`.
2. Baca kontrak §6 dengan teliti, terutama §6.1 (model Pengurus), §6.2 (validasi & hak akses Pengurus), §6.5 (pola `*_routes.go`).
3. Baca (tanpa mengubah) step A1 untuk memahami paket yang akan Anda pakai: `PRD/anggota-1/step-2.md` s.d. `step-5.md`.
4. Cek checkpoint: `git fetch origin && git log origin/anggota-1 --oneline | grep CHECKPOINT`.
   - Sudah ada `[CHECKPOINT-1]` → `git merge origin/anggota-1`.
   - Belum ada → lanjut tulis kode step 2–4 sesuai kontrak (tanpa kompilasi); ulangi cek setiap selesai satu step, lalu merge saat tersedia.
5. Siapkan `.env` lokal (salin dari `backend/.env.example`, **jangan commit**) dengan database lokal Anda sendiri.
6. Buat `PRD/anggota-2/catatan.md` kosong berisi judul "Catatan A2" (untuk temuan/pertanyaan).

## Verifikasi
Setelah CP-1 di-merge: `cd backend && go build ./...` sukses.

## Commit & push
`git add PRD/anggota-2 && git commit -m "chore(anggota-2): persiapan dan sinkronisasi [step-1]" && git push -u origin anggota-2`

## Selesai jika
- [ ] Branch `anggota-2` ada di GitHub.
- [ ] Memahami file apa saja yang menjadi milik Anda (§5).
