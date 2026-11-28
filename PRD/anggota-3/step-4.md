# Anggota 3 — Step 4: Routes Kegiatan & Uji API

**Prasyarat:** Step 3; **CP-1** ter-merge. Uji butuh **CP-2** (login & Divisi).

## File yang dibuat
`backend/internal/router/kegiatan_routes.go`

## Instruksi
1. Tulis `kegiatan_routes.go` mengikuti pola §6.5 (grup `/kegiatan` + `middleware.Auth(d.Cfg)`):
   - `GET /`, `GET /:id` → semua yang login.
   - `POST /`, `PUT /:id` → semua yang login (tanpa `HanyaPeran`).
   - `DELETE /:id` → `middleware.HanyaPeran(model.RoleAdmin)` **sebelum** `h.Delete`.
2. Merge `origin/anggota-1` sampai CP-2 tersedia; jalankan `go run ./cmd/api`.

## Verifikasi (curl)
```bash
ADMIN=$(curl -s -X POST localhost:8080/api/auth/login -H 'Content-Type: application/json' -d '{"email":"admin@simorg.test","password":"Admin12345!"}' | jq -r .data.token)
USER=$(curl -s -X POST localhost:8080/api/auth/login -H 'Content-Type: application/json' -d '{"email":"user@simorg.test","password":"User12345!"}' | jq -r .data.token)
BODY='{"judul":"Rapat Pleno","lokasi":"Aula","tanggal":"2026-12-05","status":"rencana","divisi_id":1}'
curl -i -X POST localhost:8080/api/kegiatan -H "Authorization: Bearer $USER" -H 'Content-Type: application/json' -d "$BODY"   # 201, user boleh; dibuat_oleh = id user
curl -i -X POST localhost:8080/api/kegiatan -H "Authorization: Bearer $USER" -H 'Content-Type: application/json' -d '{"judul":"x","tanggal":"5-12-2026","status":"salah"}'   # 422 dgn errors per field
curl -i -X POST localhost:8080/api/kegiatan -H "Authorization: Bearer $USER" -H 'Content-Type: application/json' -d '{"judul":"Rapat Pleno","lokasi":"Aula","tanggal":"2026-12-05","status":"rencana","divisi_id":9999}'  # 422 divisi_id
curl -s "localhost:8080/api/kegiatan?page=1&limit=5&search=rapat&status=rencana&divisi_id=1" -H "Authorization: Bearer $USER"  # 200 + meta + divisi ter-preload
curl -i -X PUT localhost:8080/api/kegiatan/1 -H "Authorization: Bearer $USER" -H 'Content-Type: application/json' -d '{"judul":"Rapat Pleno 1","lokasi":"Aula","tanggal":"2026-12-06","status":"berjalan","divisi_id":1}'   # 200
curl -i -X DELETE localhost:8080/api/kegiatan/1 -H "Authorization: Bearer $USER"    # 403, data tetap ada
curl -i -X DELETE localhost:8080/api/kegiatan/1 -H "Authorization: Bearer $ADMIN"   # 200
curl -i -X GET localhost:8080/api/kegiatan/1 -H "Authorization: Bearer $ADMIN"      # 404
curl -i localhost:8080/api/kegiatan                                                  # 401
```

## Commit & push
`git add backend/internal/router/kegiatan_routes.go && git commit -m "feat(anggota-3): routes kegiatan dan verifikasi API [step-4]" && git push`

## Selesai jika
- [ ] Semua skenario menghasilkan status tepat; role user vs admin sesuai §6.2.
