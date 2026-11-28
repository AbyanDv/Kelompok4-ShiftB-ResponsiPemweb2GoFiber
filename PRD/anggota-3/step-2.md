# Anggota 3 — Step 2: Model & Repository Kegiatan

**Prasyarat:** Step 1. Membutuhkan `model.Divisi`, `model.Register`, `pagination.Params` dari CP-1.

## File yang dibuat
`backend/internal/model/kegiatan.go`, `backend/internal/repository/kegiatan_repository.go`

## Instruksi
1. **kegiatan.go**:
   ```go
   const (
       StatusRencana  = "rencana"
       StatusBerjalan = "berjalan"
       StatusSelesai  = "selesai"
       StatusBatal    = "batal"
   )
   type Kegiatan struct {
       ID         uint      `gorm:"primaryKey" json:"id"`
       Judul      string    `gorm:"size:150;not null" json:"judul"`
       Deskripsi  string    `gorm:"type:text" json:"deskripsi"`
       Lokasi     string    `gorm:"size:150;not null" json:"lokasi"`
       Tanggal    time.Time `gorm:"type:date;not null" json:"tanggal"`
       Status     string    `gorm:"size:20;not null;default:rencana;index" json:"status"`
       DivisiID   uint      `gorm:"not null;index" json:"divisi_id"`
       Divisi     Divisi    `gorm:"foreignKey:DivisiID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"divisi"`
       DibuatOleh uint      `gorm:"not null" json:"dibuat_oleh"`
       CreatedAt  time.Time `json:"created_at"`
       UpdatedAt  time.Time `json:"updated_at"`
   }
   func (Kegiatan) TableName() string { return "kegiatan" }
   func init() { Register(&Kegiatan{}) }
   ```
2. **kegiatan_repository.go**: `KegiatanRepository` (interface) + `NewKegiatanRepository(db *gorm.DB)`:
   - `List(p pagination.Params, search, status string, divisiID uint) ([]model.Kegiatan, int64, error)`: `Preload("Divisi")`; search `(LOWER(judul) LIKE LOWER(?) OR LOWER(lokasi) LIKE LOWER(?))` (**dalam kurung**); filter `status` bila tidak kosong; filter `divisi_id` bila >0; `Count` sebelum `Limit/Offset`; `Order("tanggal DESC, id DESC")`.
   - `FindByID` (Preload), `Create`, `Update`, `Delete`, `DivisiExists(id uint) (bool, error)`.
   - Muat ulang dengan Preload setelah Create/Update.

## Verifikasi
`cd backend && go build ./... && go vet ./...`

## Commit & push
`git add backend/internal/model/kegiatan.go backend/internal/repository/kegiatan_repository.go && git commit -m "feat(anggota-3): model dan repository kegiatan [step-2]" && git push`

## Selesai jika
- [ ] Tag GORM/JSON sesuai §6.1; filter `status` & `divisi_id` + search bekerja.
