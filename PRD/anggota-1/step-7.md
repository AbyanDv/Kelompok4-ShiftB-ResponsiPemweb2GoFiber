# Anggota 1 — Step 7: CRUD Divisi (Backend) → **CHECKPOINT-2**

**Prasyarat:** Step 6 selesai.

## File yang dibuat
`backend/internal/repository/divisi_repository.go`, `internal/service/divisi_service.go`, `internal/handler/divisi_handler.go`, `internal/router/divisi_routes.go`

## Instruksi
1. **divisi_repository.go**: `List(p pagination.Params, search string) ([]model.Divisi, int64, error)` (search `LOWER(nama) LIKE LOWER(?)`, `Count` lalu `Order("id DESC").Limit.Offset.Find`), `FindByID`, `Create`, `Update`, `Delete`.
2. **divisi_service.go**: logika & pemetaan error:
   - `ErrRecordNotFound` → `NotFound("Divisi tidak ditemukan")`.
   - `gorm.ErrDuplicatedKey` → `Conflict("Nama divisi sudah digunakan")`.
   - **Delete** gagal karena FK (`errors.Is(err, gorm.ErrForeignKeyViolated)` **atau** pesan error mengandung "foreign key" (case-insensitive) sebagai cadangan) → `Conflict("Divisi masih digunakan oleh pengurus atau kegiatan")`.
   - Update: cek ada dulu (404), lalu simpan.
3. **divisi_handler.go**: DTO `DivisiRequest{Nama, Deskripsi}` (tag §6.2). Method `List` (pakai `pagination.FromContext` + `response.List`), `Detail`, `Create` (201), `Update`, `Delete` (200 dengan pesan). Gunakan `ParseID` & `BindAndValidate`.
4. **divisi_routes.go** memakai pola kontrak §6.5: GET untuk semua yang login; POST/PUT/DELETE dengan `middleware.HanyaPeran(model.RoleAdmin)` **sebelum** handler. Handler harus mengakses `d.DB` hanya lewat repository.

## Verifikasi
```bash
ADMIN=$(curl -s -X POST localhost:8080/api/auth/login -H 'Content-Type: application/json' -d '{"email":"admin@simorg.test","password":"Admin12345!"}' | jq -r .data.token)
USER=$(curl -s -X POST localhost:8080/api/auth/login -H 'Content-Type: application/json' -d '{"email":"user@simorg.test","password":"User12345!"}' | jq -r .data.token)
curl -i -X POST localhost:8080/api/divisi -H "Authorization: Bearer $USER"  -H 'Content-Type: application/json' -d '{"nama":"Humas"}'   # 403
curl -i -X POST localhost:8080/api/divisi -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' -d '{"nama":"Humas","deskripsi":"Hubungan masyarakat"}'  # 201
curl -i -X POST localhost:8080/api/divisi -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' -d '{"nama":"H"}'   # 422
curl -s "localhost:8080/api/divisi?page=1&limit=5&search=hum" -H "Authorization: Bearer $USER"   # data + meta
curl -i -X DELETE localhost:8080/api/divisi/1 -H "Authorization: Bearer $USER"   # 403 (bukan 200/204!)
```
Pastikan uji 403 menghasilkan **403 dan data tidak terhapus** (bukti middleware di urutan benar).

## Commit & push — **CHECKPOINT-2**
```bash
git add backend && git commit -m "[CHECKPOINT-2] feat(anggota-1): auth dan CRUD divisi API siap [step-7]" && git push
```
👉 Beri tahu A2 & A3: token & endpoint Divisi sudah bisa dipakai.

## Selesai jika
- [ ] 5 endpoint Divisi berjalan dengan pagination + search.
- [ ] User biasa → 403 untuk POST/PUT/DELETE; tanpa token → 401.
