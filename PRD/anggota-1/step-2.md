# Anggota 1 — Step 2: Paket Bersama (apperror, response, validation, pagination, helper handler)

**Prasyarat:** Step 1 selesai.

## File yang dibuat
`backend/internal/apperror/apperror.go`, `internal/response/response.go`, `internal/validation/validation.go`, `internal/pagination/pagination.go`, `internal/handler/helper.go`

## Instruksi
1. **apperror**: implementasikan persis kontrak §6.5. `Error()` mengembalikan `Message`. `Validation()` mengisi `Status=422`, `Message="Validasi gagal"`. `Internal(err)` menyimpan err di field privat/tak diekspor untuk logging (mis. `cause error`), `Message="Terjadi kesalahan pada server"`, dan menyediakan method `Unwrap()`.
2. **response**: struct `Body{Success bool; Message string; Data any; Errors map[string]string; Meta *Meta}` dengan tag JSON `success,message,data,errors,meta` (`omitempty` untuk `data/errors/meta`; **hati-hati**: `data` berisi array kosong harus tetap terkirim sebagai `[]` — pakai `any` non-nil, dan di `List` pastikan slice nil diganti slice kosong). Implementasikan `OK`, `Created`, `List`, `Fail`.
3. **validation**: pakai `validator/v10` singleton. `RegisterTagNameFunc` agar nama field = tag `json` (bukan nama field Go). `Struct(s)` mengembalikan `nil` (literal nil, bukan typed-nil!) atau `*apperror.AppError` berisi `map[string]string`. Terjemahkan tag ke Bahasa Indonesia: `required`→"wajib diisi", `email`→"format email tidak valid", `min`→"minimal {param} karakter" (untuk angka: "minimal {param}"), `max`→"maksimal {param} karakter", `oneof`→"harus salah satu dari: {param}", `gt`→"harus lebih dari {param}", `numeric`→"harus berupa angka", `datetime`→"format tanggal harus YYYY-MM-DD"; fallback: "tidak valid". Bedakan `min/max` untuk string vs angka via `fe.Kind()`.
4. **pagination**: `FromContext` membaca `page` & `limit` dari query (`strconv.Atoi`, nilai buruk → default), `Offset=(Page-1)*Limit`. `Meta(total)` menghitung `TotalPages = ceil(total/limit)`.
5. **handler/helper.go** (`package handler`): `ParseID` dan `BindAndValidate` sesuai kontrak. `BindAndValidate`: `c.Bind().Body(dst)` gagal → `apperror.BadRequest("Format body request tidak valid")`; lalu `validation.Struct(dst)`.

## Verifikasi
```bash
cd backend && go build ./... && go vet ./...
```
(Opsional) tulis test kecil sementara untuk `validation.Struct` dan hapus sebelum commit, atau simpan sebagai `internal/validation/validation_test.go` (milik A1).

## Commit & push
`git add backend && git commit -m "feat(anggota-1): paket bersama apperror response validation pagination [step-2]" && git push`

## Selesai jika
- [ ] Semua fungsi kontrak §6.5 ada dengan tanda tangan persis.
- [ ] Pesan validasi Bahasa Indonesia, nama field mengikuti tag json.
