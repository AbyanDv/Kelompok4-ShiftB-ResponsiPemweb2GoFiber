# Anggota 2 — Step 2: Model & Repository Pengurus

**Prasyarat:** Step 1. Membutuhkan `model.Divisi`, `model.Register`, `pagination.Params` dari CP-1.

## File yang dibuat
`backend/internal/model/pengurus.go`, `backend/internal/repository/pengurus_repository.go`

## Instruksi
1. **pengurus.go**:
   ```go
   type Pengurus struct {
       ID        uint      `gorm:"primaryKey" json:"id"`
       Nama      string    `gorm:"size:100;not null" json:"nama"`
       NIM       string    `gorm:"size:20;uniqueIndex;not null" json:"nim"`
       Jabatan   string    `gorm:"size:50;not null" json:"jabatan"`
       NoHP      string    `gorm:"size:20" json:"no_hp"`
       DivisiID  uint      `gorm:"not null;index" json:"divisi_id"`
       Divisi    Divisi    `gorm:"foreignKey:DivisiID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"divisi"`
       CreatedAt time.Time `json:"created_at"`
       UpdatedAt time.Time `json:"updated_at"`
   }
   func (Pengurus) TableName() string { return "pengurus" }
   func init() { Register(&Pengurus{}) }
   ```
2. **pengurus_repository.go**: interface `PengurusRepository` + implementasi GORM (konstruktor `NewPengurusRepository(db *gorm.DB)`):
   - `List(p pagination.Params, search string, divisiID uint) ([]model.Pengurus, int64, error)`: `Preload("Divisi")`; `search` → `LOWER(nama) LIKE LOWER(?) OR LOWER(nim) LIKE LOWER(?)` (**bungkus dengan tanda kurung** agar tidak merusak filter `divisi_id`); `divisiID>0` → `Where("divisi_id = ?")`; hitung `Count` **sebelum** `Limit/Offset`; `Order("id DESC")`.
   - `FindByID(id)` dengan `Preload("Divisi")`; `Create`; `Update`; `Delete`.
   - `DivisiExists(id uint) (bool, error)`: `db.Model(&model.Divisi{}).Where("id = ?", id).Count(...)`.
   - Setelah `Create/Update`, muat ulang dengan `Preload("Divisi")` agar respons memuat objek `divisi`.

## Verifikasi
`cd backend && go build ./... && go vet ./...`

## Commit & push
`git add backend/internal/model/pengurus.go backend/internal/repository/pengurus_repository.go && git commit -m "feat(anggota-2): model dan repository pengurus [step-2]" && git push`

## Selesai jika
- [ ] Tag GORM/JSON sesuai §6.1; FK `RESTRICT`.
- [ ] Preload `Divisi` di list, detail, dan hasil create/update.
