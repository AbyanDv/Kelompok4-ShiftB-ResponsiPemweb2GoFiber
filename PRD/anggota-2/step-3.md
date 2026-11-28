# Anggota 2 — Step 3: Service & Handler Pengurus

**Prasyarat:** Step 2; paket `apperror`, `handler.ParseID`, `handler.BindAndValidate`, `response`, `pagination` dari CP-1.

## File yang dibuat
`backend/internal/service/pengurus_service.go`, `backend/internal/handler/pengurus_handler.go`

## Instruksi
1. **pengurus_service.go**: `NewPengurusService(repo repository.PengurusRepository, db *gorm.DB)` (parameter `db` boleh tidak dipakai bila cukup lewat repo; pertahankan tanda tangan agar cocok dengan pola routes §6.5).
   - `List`, `Detail` (`ErrRecordNotFound` → `NotFound("Pengurus tidak ditemukan")`).
   - `Create/Update`: **cek `DivisiExists`** → tidak ada → `apperror.Validation(map[string]string{"divisi_id":"divisi tidak ditemukan"})`.
   - NIM ganda (`gorm.ErrDuplicatedKey`) → `Conflict("NIM sudah terdaftar")`.
   - `Update` cek data ada dulu (404). `Delete` cek ada dulu (404).
   - Sanitasi: `strings.TrimSpace` pada `nama`, `nim`, `jabatan`, `no_hp`.
2. **pengurus_handler.go**: `PengurusHandler` + `NewPengurusHandler(svc)`. DTO:
   ```go
   type PengurusRequest struct {
       Nama     string `json:"nama" validate:"required,min=3,max=100"`
       NIM      string `json:"nim" validate:"required,min=5,max=20"`
       Jabatan  string `json:"jabatan" validate:"required,max=50"`
       NoHP     string `json:"no_hp" validate:"omitempty,numeric,min=8,max=20"`
       DivisiID uint   `json:"divisi_id" validate:"required,gt=0"`
   }
   ```
   Method `List` (query `search`, `divisi_id`, pagination → `response.List`), `Detail`, `Create` (201), `Update`, `Delete`. Semua return `error` dari service apa adanya (ErrorHandler global yang memetakan).

## Verifikasi
`cd backend && go build ./... && go vet ./...`

## Commit & push
`git add backend/internal/service/pengurus_service.go backend/internal/handler/pengurus_handler.go && git commit -m "feat(anggota-2): service dan handler pengurus [step-3]" && git push`

## Selesai jika
- [ ] Handler tipis, logika di service, tidak ada query GORM di handler.
- [ ] Semua pesan untuk pengguna dalam Bahasa Indonesia.
