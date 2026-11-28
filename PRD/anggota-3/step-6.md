# Anggota 3 — Step 6: Test Kegiatan (Nilai Tambah)

**Prasyarat:** Step 4; **CP-4** (`testutil`) sudah di-merge.

## File yang dibuat
`backend/internal/handler/kegiatan_handler_test.go` (**`package handler_test`**)

## Instruksi
Pakai `testutil.NewEnv(t)`, `env.Token(t, role)`, `env.Do(...)`. Skenario minimal:
1. Buat `Divisi` langsung lewat `env.DB`.
2. User biasa: create 201 (`dibuat_oleh` terisi), update 200, delete → **403**; list/detail 200.
3. Admin: delete 200, lalu detail 404.
4. Tanpa token → 401.
5. Validasi: body kosong → 422; `tanggal` format salah → 422; `status` di luar enum → 422; `divisi_id` tidak ada → 422.
6. Filter `status`, `divisi_id`, `search` mengembalikan subset benar; `meta.total` & `total_pages` sesuai.

## Verifikasi
`cd backend && go test ./... -count=1`

## Commit & push
`git add backend/internal/handler/kegiatan_handler_test.go && git commit -m "test(anggota-3): test handler kegiatan [step-6]" && git push`

## Selesai jika
- [ ] Test hijau tanpa mengubah file milik anggota lain.
