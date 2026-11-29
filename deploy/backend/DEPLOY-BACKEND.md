# Deploy Backend SIMORG di aaPanel (VPS)

> Panduan ini disiapkan oleh A2. Langkah yang menyentuh akun/server ditandai **👤 MANUSIA**.
> Nama menu aaPanel dapat sedikit berbeda antar versi.

## 0. Ringkasan arsitektur

Backend SIMORG adalah satu binary Go (Fiber v3) yang mendengar di `127.0.0.1:8080`.
Aplikasi membaca `.env` dari **working directory** proses, bukan dari lokasi binary.

Konfigurasi produksi saat ini memakai **satu domain**:

| Komponen | URL |
|---|---|
| Frontend | `https://bb4.athafa.cloud` |
| API | `https://bb4.athafa.cloud/api` |

Jadi Nginx melayani website statis sekaligus mem-proxy path `/api` ke `http://127.0.0.1:8080`.
CORS diatur oleh aplikasi Go melalui `CORS_ALLOW_ORIGINS`; **jangan** menambah header
`Access-Control-*` di Nginx karena header ganda akan ditolak browser.

Jika suatu hari memakai subdomain terpisah (`app.<domain>` dan `api.<domain>`), minta A1
mengubah `frontend/js/config.js` dan sesuaikan `CORS_ALLOW_ORIGINS` di sini.

## 1. Prasyarat

- 👤 VPS dengan aaPanel, Nginx, dan MySQL/MariaDB terpasang.
- 👤 Domain `bb4.athafa.cloud` sudah memiliki A record ke IP VPS.
- 👤 Supervisor/Go Project tersedia di aaPanel. Bila tidak ada, pakai `simorg-api.service`.
- Go lokal **minimal 1.27.1** untuk build (sesuai `backend/go.mod`).
- `frontend/js/config.js` sudah menunjuk ke `https://bb4.athafa.cloud/api` (sudah, dari A1).

## 2. Build binary dari laptop

Dari root repo:

```bash
bash deploy/backend/build.sh
```

Untuk VPS ARM64:

```bash
bash deploy/backend/build.sh arm64
```

Hasilnya adalah `deploy/backend/simorg-api`. Binary ini **jangan di-commit** dan jangan
dimasukkan ke folder web root frontend. Setelah di-upload ke VPS, binary lokal boleh dihapus.

## 3. Database

👤 Di aaPanel, buka **Database → Add database**:

1. Nama database: `simorg`.
2. Buat user khusus, misalnya `simorg`, dengan password kuat.
3. Akses dibatasi **Local server**.
4. Jangan buka port `3306` ke publik.

Tabel (`users`, `divisi`, `pengurus`, `kegiatan`) dan akun contoh dibuat otomatis saat
backend pertama kali berjalan.

## 4. Upload binary dan environment

👤 Buka **Files** dan buat folder aplikasi, misalnya:

```text
/www/wwwroot/simorg-api/
```

Folder ini **bukan document root website mana pun**, supaya `.env` tidak bisa diunduh
lewat browser.

1. Upload `deploy/backend/simorg-api` ke folder tersebut, lalu beri izin eksekusi:

   ```bash
   chmod +x /www/wwwroot/simorg-api/simorg-api
   ```

2. Salin `deploy/backend/.env.production.example` menjadi `.env` di folder yang sama,
   lalu isi nilai aslinya:

   ```bash
   cd /www/wwwroot/simorg-api
   cp .env.production.example .env
   chmod 600 .env
   openssl rand -hex 32
   ```

3. Gunakan hasil `openssl rand -hex 32` sebagai `JWT_SECRET`.
4. Isi `DB_*`, `ADMIN_PASSWORD`, dan `USER_PASSWORD` dengan nilai kuat milik sendiri.
5. Pastikan `CORS_ALLOW_ORIGINS=https://bb4.athafa.cloud` tanpa `/` di akhir.
6. Pastikan pemilik `.env` dan binary adalah user yang menjalankan proses (`www`).

> Jangan pernah menampilkan `.env`, token, atau password asli di video/laporan.

## 5. Menjalankan proses

### Opsi A — Supervisor / Go Project di aaPanel (disarankan)

👤 Buka **Supervisor Manager** atau **Go Project → Add daemon**:

| Kolom | Nilai |
|---|---|
| Name | `simorg-api` |
| Run user | `www` (non-root) |
| Run directory | `/www/wwwroot/simorg-api` |
| Start command | `/www/wwwroot/simorg-api/simorg-api` |
| Autostart | aktif |
| Autorestart | aktif |

Simpan, lalu cek log daemon. Jika berhasil, tabel dan seeder dibuat otomatis.

### Opsi B — systemd (cadangan)

👤 Salin `deploy/backend/simorg-api.service` ke `/etc/systemd/system/simorg-api.service`,
sesuaikan `User`, `WorkingDirectory`, dan `ExecStart` bila path berbeda, lalu:

```bash
systemctl daemon-reload
systemctl enable --now simorg-api
systemctl status simorg-api
```

`EnvironmentFile` tidak diperlukan karena aplikasi membaca `.env` dari
`WorkingDirectory`.

## 6. Domain, reverse proxy `/api`, dan HTTPS

👤 Pakai **website yang sama dengan frontend** (`bb4.athafa.cloud`), lalu tambahkan
reverse proxy untuk path `/api`.

Di **Website → Settings → Reverse proxy → Add proxy**:

| Kolom | Nilai |
|---|---|
| Proxy name | `simorg-api` |
| Domain | `bb4.athafa.cloud` |
| Proxy path | `/api` |
| Target URL | `http://127.0.0.1:8080` |
| Host / Send host | `$host` |

Contoh konfigurasi Nginx yang setara:

```nginx
location /api/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

`proxy_pass` sengaja tanpa akhiran `/api` agar path asli (`/api/status`, dll.) diteruskan
utuh ke Fiber.

Lalu di tab **SSL**:

1. Pilih **Let's Encrypt**, centang domain.
2. Klik **Apply/Issue** dan tunggu aktif (port 80 harus terbuka saat issue).
3. Aktifkan **Force HTTPS**.

Jangan menambah `add_header Access-Control-Allow-Origin ...` di Nginx.

## 7. Firewall

👤 Di aaPanel **Security** dan security group penyedia VPS:

- Buka: `80`, `443`, port SSH, port panel.
- Tutup: `8080`, `3306`.

## 8. Checklist verifikasi produksi (👤 MANUSIA)

- [ ] `curl https://bb4.athafa.cloud/api/status` mengembalikan `200` dan
      `{ "success": true, "message": "API berjalan", "data": { "status": "ok", "env": "production" } }`.
- [ ] Login admin dan user berhasil; profil dan logout berhasil.
- [ ] CRUD Divisi, Pengurus, dan Kegiatan berjalan dari browser.
- [ ] Tanpa token → `401`; user biasa melakukan aksi admin → `403`.
- [ ] Tabel `users`, `divisi`, `pengurus`, `kegiatan` ada dan berisi seeder.
- [ ] `JWT_SECRET` bukan nilai contoh dan panjangnya minimal 32 karakter.
- [ ] CORS mengizinkan `https://bb4.athafa.cloud`, tanpa header ganda di response.
- [ ] Log aplikasi tidak menunjukkan error saat startup dan saat request.
- [ ] Port `8080` dan `3306` tidak bisa diakses dari luar.
- [ ] Tidak ada request ke `localhost`/`127.0.0.1` di tab Network frontend.

## 9. Update aplikasi

```bash
bash deploy/backend/build.sh
```

👤 Upload binary baru ke `/www/wwwroot/simorg-api/simorg-api`, lalu restart daemon:

```bash
systemctl restart simorg-api
```

Bila hanya mengubah `.env`, cukup restart daemon. Bila mengubah kode frontend, ikuti
`deploy/frontend/DEPLOY-FRONTEND.md`.

## 10. Troubleshooting singkat

| Gejala | Penyebab umum | Tindakan |
|---|---|---|
| `502 Bad Gateway` pada `/api` | Proses tidak jalan atau port salah | Cek log daemon, `curl http://127.0.0.1:8080/api/status` di VPS |
| `404` pada `/api/status` | Proxy path/target salah | Pastikan target `http://127.0.0.1:8080` tanpa `/api` |
| CORS error | Origin belum terdaftar atau header ganda | Perbarui `CORS_ALLOW_ORIGINS`, restart; hapus header CORS di Nginx |
| Mixed content | Frontend HTTPS memanggil API HTTP | Pastikan semua request ke `https://bb4.athafa.cloud/api` |
| Environment tidak terbaca | Working directory proses salah | Set run directory ke `/www/wwwroot/simorg-api` |
| Build gagal di VPS arsitektur ARM | Binary di-build untuk amd64 | Jalankan `bash deploy/backend/build.sh arm64` |
| `.env` bisa diunduh | Folder aplikasi masuk web root | Pindahkan keluar dari document root frontend, `chmod 600` |
