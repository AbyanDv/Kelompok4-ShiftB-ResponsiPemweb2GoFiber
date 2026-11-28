# Anggota 1 — Step 3: Model, Database, Seed

**Prasyarat:** Step 1–2 selesai; database lokal `simorg` ada.

## File yang dibuat
`backend/internal/model/registry.go`, `internal/model/user.go`, `internal/model/divisi.go`, `internal/database/database.go`

## Instruksi
1. **registry.go**: `var registry []any`; `Register(models ...any)` menambah ke registry; `Registered() []any`. Tambahkan konstanta `RoleAdmin`, `RoleUser`.
2. **user.go**: struct `User` (`ID uint gorm:"primaryKey"`, `Nama string size:100 not null`, `Email string size:100 uniqueIndex not null`, `Password string json:"-" not null`, `Role string size:20 default:user not null`, `CreatedAt`, `UpdatedAt`). `TableName()` → `"users"`. `init(){ Register(&User{}) }`. Tambahkan DTO respons `UserResponse{ID,Nama,Email,Role}` dan method `(u User) ToResponse()`.
3. **divisi.go**: struct `Divisi` (`ID`, `Nama size:100 uniqueIndex not null`, `Deskripsi type:text`, `CreatedAt`, `UpdatedAt`) dengan tag JSON snake_case sesuai §6.1. `TableName()` → `"divisi"`. `init(){ Register(&Divisi{}) }`.
4. **database.go**:
   - `Connect(cfg)`: pilih driver. MySQL DSN: `user:pass@tcp(host:port)/name?charset=utf8mb4&parseTime=True&loc=UTC`. Postgres DSN: `host=… user=… password=… dbname=… port=… sslmode=… TimeZone=UTC`. Pakai `&gorm.Config{TranslateError: true}`. Set pool wajar (`SetMaxOpenConns(25)`, `SetMaxIdleConns(5)`, `SetConnMaxLifetime(30m)`).
   - `Migrate(db)`: `db.AutoMigrate(model.Registered()...)` (GORM mengurutkan tabel sesuai dependensi FK).
   - `SeedUsers(db, cfg)`: untuk `cfg.Admin` (role admin) dan `cfg.DemoUser` (role user): jika `Email` env kosong lewati; jika email belum ada → hash bcrypt (`auth.HashPassword`) lalu insert. **Idempoten** (tidak menimpa data yang ada). Karena `auth` dibuat di step 4, buat `internal/auth/password.go` lebih dulu di sini bila perlu (`HashPassword`, `CheckPassword` dengan `bcrypt.DefaultCost`) — file itu tetap milik A1.

## Verifikasi
```bash
cd backend && go build ./... && go vet ./...
```
Setelah `main.go` ada (step 5), tabel `users` & `divisi` akan terbentuk dan admin/user ter-seed.

## Commit & push
`git add backend && git commit -m "feat(anggota-1): model user divisi, database, seed [step-3]" && git push`

## Selesai jika
- [ ] `model.Registered()` berisi `User` dan `Divisi`.
- [ ] Password tidak pernah ter-serialize (`json:"-"`).
- [ ] `Connect` memakai `TranslateError: true`.
