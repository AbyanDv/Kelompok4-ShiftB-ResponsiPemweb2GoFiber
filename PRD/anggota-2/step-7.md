# Anggota 2 — Step 7: Fase 2 — Deploy Backend di VPS dengan aaPanel (Pasca-Merge)

**Prasyarat:** `main` sudah berisi gabungan 3 anggota; `git checkout anggota-2 && git merge main`.
Langkah bertanda **👤 MANUSIA** dilakukan manusia di aaPanel/VPS (agen menyiapkan berkas & panduan). Nama menu aaPanel bisa sedikit berbeda antar versi; tulis panduan generik tetapi jelas.

## File yang dibuat
`deploy/backend/build.sh`, `deploy/backend/.env.production.example`, `deploy/backend/DEPLOY-BACKEND.md`, `deploy/backend/simorg-api.service` (cadangan bila Supervisor tidak ada)

## Instruksi
1. **`build.sh`**: cross-compile dari laptop (baca baris `go` di `backend/go.mod` — Go lokal harus memenuhinya):
   ```bash
   cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ../deploy/backend/simorg-api ./cmd/api
   ```
   Tambahkan `deploy/backend/simorg-api` ke daftar yang **tidak** di-commit (jangan ubah `.gitignore` milik A1; cukup tulis di panduan "jangan commit binary", atau hapus setelah upload). Sesuaikan `GOARCH` (`arm64`) bila VPS ARM.
2. **`.env.production.example`**: seperti `backend/.env.example` tetapi `APP_ENV=production`, `PORT=8080` (port lokal, bukan publik), `DB_HOST=127.0.0.1`, `JWT_SECRET=<hasil: openssl rand -hex 32>`, `CORS_ALLOW_ORIGINS=https://app.<domain-anda>` (tanpa `/` di akhir), password DB & admin kuat. Hanya placeholder, **tanpa nilai asli**.
3. **`DEPLOY-BACKEND.md`** (aaPanel), urut:
   1. **Prasyarat:** VPS dengan aaPanel terpasang; domain/subdomain API (mis. `api.<domain>`) dengan A record → IP VPS; di aaPanel *App Store* pasang **MySQL/MariaDB** dan **Nginx** (serta **Supervisor** bila ada).
   2. **Database** (menu *Database → Add database*): nama `simorg`, user khusus + password kuat, akses *Local server*. Jangan buka port 3306 ke publik.
   3. **Upload binary & env** (menu *Files*): folder `/www/wwwroot/simorg-api/` → upload `simorg-api`, `chmod +x`, buat `.env` dari `.env.production.example` (isi nilai asli) dengan `chmod 600` dan pemilik user yang menjalankan aplikasi. **Folder ini bukan document root website mana pun** (agar `.env` tidak bisa diakses lewat web). Catatan: aplikasi memuat `.env` dari *working directory*, jadi *run directory* proses = folder ini.
   4. **Menjalankan proses (pilih satu):**
      - *Supervisor Manager* / *Go Project* aaPanel: *Add daemon* → name `simorg-api`, run user non-root (mis. `www`), run directory `/www/wwwroot/simorg-api`, start command `/www/wwwroot/simorg-api/simorg-api`, autostart & autorestart aktif. Cek log; tabel `users`/`divisi`/`pengurus`/`kegiatan` terbentuk dan admin/user ter-seed otomatis.
      - Cadangan: `systemd` memakai `simorg-api.service` (sediakan berkasnya: `User=www`, `WorkingDirectory=/www/wwwroot/simorg-api`, `ExecStart=...`, `Restart=always`, `EnvironmentFile` tidak perlu karena `.env` dimuat aplikasi).
   5. **Domain + Reverse Proxy + HTTPS:** *Website → Add site* untuk `api.<domain>` (PHP: *Pure static*/tanpa PHP) → *Reverse proxy → Add proxy* ke `http://127.0.0.1:8080` (target URL), host `$host`; lalu tab *SSL → Let's Encrypt* (centang domain, pastikan DNS sudah mengarah & port 80 terbuka) → aktifkan *Force HTTPS*. **Jangan** menambah header `Access-Control-*` di Nginx — CORS sudah diurus aplikasi; header ganda membuat browser menolak.
   6. **Firewall:** aaPanel *Security*: buka hanya 80, 443, port SSH, dan port panel; tutup 8080 dan 3306. Samakan dengan firewall/security group di dasbor penyedia VPS.
   7. **Update versi:** build ulang → upload binary baru → restart daemon di Supervisor.
4. **Checklist verifikasi produksi** (👤 MANUSIA, dari URL produksi; sertakan di panduan): `GET https://api.<domain>/api/status` → 200; login admin & user; CRUD 3 resource; user → 403; tanpa token → 401; CORS mengizinkan origin frontend produksi dan menolak origin lain (cek header `Access-Control-Allow-Origin`, tidak ganda); tabel & seed ada; `JWT_SECRET` bukan nilai contoh; log aplikasi tanpa error; port 8080/3306 tidak bisa diakses dari luar.
5. Setelah API online: 👤 MANUSIA menyerahkan URL API (`https://api.<domain>/api`) ke A1 (untuk `config.js`) dan A3 (README & deploy frontend). Setelah URL frontend ada, pastikan origin-nya masuk `CORS_ALLOW_ORIGINS` di `.env` server, lalu restart daemon.

## Commit & push
`git add deploy/backend && git commit -m "chore(anggota-2): berkas dan panduan deploy backend aaPanel [step-7]" && git push`

## Selesai jika
- [ ] Berkas deploy lengkap, tanpa secret asli dan tanpa binary di commit.
- [ ] 👤 API online via HTTPS, `/api/status` 200.
