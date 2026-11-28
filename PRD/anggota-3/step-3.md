# Anggota 3 — Step 3: Service & Handler Kegiatan

**Prasyarat:** Step 2; paket bersama dari CP-1.

## File yang dibuat
`backend/internal/service/kegiatan_service.go`, `backend/internal/handler/kegiatan_handler.go`

## Instruksi
1. **kegiatan_service.go**: `NewKegiatanService(repo repository.KegiatanRepository, db *gorm.DB)` (cocok dengan pola routes §6.5).
   - `List`, `Detail` (`ErrRecordNotFound` → `NotFound("Kegiatan tidak ditemukan")`).
   - `Create(req, userID)`: cek `DivisiExists` (tidak ada → `apperror.Validation({"divisi_id":"divisi tidak ditemukan"})`); parse `tanggal` dengan `time.Parse("2006-01-02", ...)` (error → `Validation({"tanggal":"format tanggal harus YYYY-MM-DD"})`); set `DibuatOleh = userID`.
   - `Update(id, req)`: cek ada (404), cek divisi, parse tanggal; **`DibuatOleh` tidak berubah**.
   - `Delete(id)`: cek ada (404) lalu hapus.
   - `TrimSpace` pada string input.
2. **kegiatan_handler.go**: DTO sesuai §6.2:
   ```go
   type KegiatanRequest struct {
       Judul     string `json:"judul" validate:"required,min=3,max=150"`
       Deskripsi string `json:"deskripsi" validate:"omitempty,max=1000"`
       Lokasi    string `json:"lokasi" validate:"required,max=150"`
       Tanggal   string `json:"tanggal" validate:"required,datetime=2006-01-02"`
       Status    string `json:"status" validate:"required,oneof=rencana berjalan selesai batal"`
       DivisiID  uint   `json:"divisi_id" validate:"required,gt=0"`
   }
   ```
   Method `List` (query `search`, `status`, `divisi_id`, pagination), `Detail`, `Create` (201; user id dari `middleware.CurrentUserID(c)`), `Update`, `Delete`. Status filter yang tidak valid pada query → abaikan atau `422`; pilih satu dan konsisten (disarankan 422 dengan pesan di `errors.status`).

## Verifikasi
`cd backend && go build ./... && go vet ./...`

## Commit & push
`git add backend/internal/service/kegiatan_service.go backend/internal/handler/kegiatan_handler.go && git commit -m "feat(anggota-3): service dan handler kegiatan [step-3]" && git push`

## Selesai jika
- [ ] Handler tipis; logika di service; query hanya di repository.
- [ ] `dibuat_oleh` terisi dari token, tidak bisa dikirim klien.
