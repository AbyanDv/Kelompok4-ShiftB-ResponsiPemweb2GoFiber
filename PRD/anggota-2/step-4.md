# Anggota 2 — Step 4: Routes Pengurus & Uji API

**Prasyarat:** Step 3; **CP-1** ter-merge. Untuk uji butuh **CP-2** (login & Divisi).

## File yang dibuat
`backend/internal/router/pengurus_routes.go`

## Instruksi
1. Tulis `pengurus_routes.go` mengikuti **persis** pola §6.5 (grup `/pengurus` dengan `middleware.Auth(d.Cfg)`; GET untuk semua yang login; POST/PUT/DELETE dengan `middleware.HanyaPeran(model.RoleAdmin)` **sebelum** handler).
2. `git fetch && git merge origin/anggota-1` sampai CP-2 tersedia. Jalankan server (`go run ./cmd/api`) dengan `.env` lokal.

## Verifikasi (curl) — semua harus sesuai
```bash
ADMIN=$(curl -s -X POST localhost:8080/api/auth/login -H 'Content-Type: application/json' -d '{"email":"admin@simorg.test","password":"Admin12345!"}' | jq -r .data.token)
USER=$(curl -s -X POST localhost:8080/api/auth/login -H 'Content-Type: application/json' -d '{"email":"user@simorg.test","password":"User12345!"}' | jq -r .data.token)
# buat divisi dulu (admin), lalu:
curl -i -X POST localhost:8080/api/pengurus -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' -d '{"nama":"Siti Aminah","nim":"H1H024001","jabatan":"Ketua","divisi_id":1}'   # 201, ada objek "divisi"
curl -i -X POST localhost:8080/api/pengurus -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' -d '{"nama":"S","nim":"1"}'          # 422 dgn errors per field
curl -i -X POST localhost:8080/api/pengurus -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' -d '{"nama":"Budi Santoso","nim":"H1H024001","jabatan":"Staf","divisi_id":1}'   # 409 NIM ganda
curl -i -X POST localhost:8080/api/pengurus -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' -d '{"nama":"Budi Santoso","nim":"H1H024002","jabatan":"Staf","divisi_id":9999}' # 422 divisi_id
curl -i -X POST localhost:8080/api/pengurus -H "Authorization: Bearer $USER"  -H 'Content-Type: application/json' -d '{"nama":"Budi Santoso","nim":"H1H024003","jabatan":"Staf","divisi_id":1}'   # 403
curl -s "localhost:8080/api/pengurus?page=1&limit=5&search=siti&divisi_id=1" -H "Authorization: Bearer $USER"   # 200 + meta
curl -i localhost:8080/api/pengurus                    # 401
curl -i -X DELETE localhost:8080/api/pengurus/1 -H "Authorization: Bearer $USER"   # 403, data tetap ada
curl -i -X DELETE localhost:8080/api/divisi/1 -H "Authorization: Bearer $ADMIN"    # 409 (masih dipakai pengurus)
```

## Commit & push
`git add backend/internal/router/pengurus_routes.go && git commit -m "feat(anggota-2): routes pengurus dan verifikasi API [step-4]" && git push`

## Selesai jika
- [ ] Seluruh skenario di atas menghasilkan status yang tepat.
- [ ] Hapus Divisi yang dipakai Pengurus → 409.
