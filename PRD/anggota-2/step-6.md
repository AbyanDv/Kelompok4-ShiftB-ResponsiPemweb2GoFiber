# Anggota 2 — Step 6: Test Pengurus (Nilai Tambah)

**Prasyarat:** Step 4; **CP-4** (`testutil`) sudah di-merge.

## File yang dibuat
`backend/internal/handler/pengurus_handler_test.go` (**`package handler_test`**)

## Instruksi
Pakai `testutil.NewEnv(t)`, `env.Token(t, role)`, `env.Do(...)`. Skenario minimal:
1. Buat `Divisi` lewat `env.DB` langsung (agar tidak tergantung test A1).
2. Admin: create 201 (ada `data.divisi.nama`), list berisi data + `meta`, detail 200, update 200, delete 200 lalu detail 404.
3. User biasa: create/update/delete → 403; list/detail → 200.
4. Tanpa token → 401.
5. Validasi: body kosong → 422 dengan `errors` memuat `nama`, `nim`, `jabatan`, `divisi_id`.
6. NIM ganda → 409. `divisi_id` tidak ada → 422.
7. Filter `search` dan `divisi_id` mengembalikan subset yang benar.

## Verifikasi
`cd backend && go test ./... -count=1` (semua hijau, termasuk test A1).

## Commit & push
`git add backend/internal/handler/pengurus_handler_test.go && git commit -m "test(anggota-2): test handler pengurus [step-6]" && git push`

## Selesai jika
- [ ] Test hijau tanpa mengubah file milik A1.
