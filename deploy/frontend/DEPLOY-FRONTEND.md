# Deploy Frontend SIMORG di aaPanel (VPS)

> Panduan ini disiapkan oleh A3. Langkah yang menyentuh akun/server ditandai **👤 MANUSIA**.
> Nama menu aaPanel dapat sedikit berbeda antar versi.

## 0. Ringkasan

Frontend SIMORG adalah kumpulan berkas statis (HTML/CSS/JS, tanpa build tool) di folder
`frontend/`. Frontend memanggil API produksi langsung dari `frontend/js/config.js`.

Keadaan saat ini (sudah di-commit A1):

```js
// frontend/js/config.js
window.APP_CONFIG = {
  API_URL: isLocal
    ? "http://localhost:8080/api"
    : "https://bb4.athafa.cloud/api",
};
```

Artinya backend produksi berada di `https://bb4.athafa.cloud/api`. Jika nanti domain
berubah, minta A1 memperbarui `config.js` lebih dulu; **jangan** deploy dengan URL
`localhost` atau placeholder.

## 1. Prasyarat

- 👤 VPS dengan aaPanel terpasang dan dapat diakses.
- 👤 Domain/subdomain frontend sudah dibuat (mis. `app.<domain>` atau
  `bb4.athafa.cloud`) dengan **A record** mengarah ke IP VPS.
- 👤 Backend sudah online dan `GET https://bb4.athafa.cloud/api/status` mengembalikan
  `200` (milik A2).
- `frontend/js/config.js` sudah berisi URL API produksi (sudah, lihat bagian 0).
- Tidak ada berkas `.env`/secret yang akan diunggah.

## 2. Tambah website statis

👤 Di aaPanel:

1. Buka **Website → Add site**.
2. Isi **Domain** dengan domain frontend.
3. Pilih **Pure static** (tanpa PHP) dan **jangan** buat database.
4. Catat **Root directory** yang dibuat panel, mis. `/www/wwwroot/simorg-app`.

## 3. Mengirim berkas frontend (pilih salah satu)

Yang boleh tampil di web **hanya isi folder `frontend/`**. Folder `backend/`, `PRD/`,
`deploy/`, dan `.git/` tidak boleh berada di web root.

### Opsi A — Git di server (disarankan)

```bash
# 👤 jalankan di VPS
cd /www/wwwroot
git clone https://github.com/AbyanDv/Kelompok4-ShiftB-ResponsiPemweb2GoFiber.git simorg
```

Lalu di **Website → Settings → Site directory**:

- set **Running directory** ke `/frontend` (sehingga web root efektif adalah isi
  `frontend/`, bukan root repo).

Update berikutnya cukup:

```bash
cd /www/wwwroot/simorg
git pull
```

### Opsi B — Upload manual

👤 Buka **Files**, masuk ke root website, lalu unggah **isi** folder `frontend/`
(`index.html`, `login.html`, `register.html`, `profil.html`, `divisi.html`,
`pengurus.html`, `kegiatan.html`, `404.html`, `css/`, `js/`) — bukan folder
`frontend` itu sendiri dan bukan folder `backend/`/`PRD/`.

## 4. HTTPS

👤 Di **Website → Settings → SSL**:

1. Pilih **Let's Encrypt**.
2. Centang domain frontend.
3. Klik **Apply/Issue** dan tunggu sampai sertifikat aktif.
4. Aktifkan **Force HTTPS**.

## 5. Halaman 404

👤 Di **Website → Settings → Config** (atau menu **404 page** bila tersedia), pastikan
konfigurasi Nginx memuat:

```nginx
error_page 404 /404.html;
```

Situs ini multi-halaman statis (satu `.html` per halaman) dengan tautan relatif, jadi
membuka/refresh `divisi.html`, `pengurus.html`, `kegiatan.html`, `profil.html` langsung
tidak menghasilkan 404. Yang diarahkan ke `404.html` hanya alamat yang memang tidak ada.

## 6. Integrasi API, CORS, dan header

- Frontend memanggil API produksi langsung melalui `config.js`; **jangan** menambah
  header CORS di Nginx frontend (header ganda menyebabkan error CORS).
- **Satu domain (kondisi `config.js` saat ini):** API berada di path `/api` pada domain
  yang sama, sehingga perlu reverse proxy `location /api` ke backend. Aturan proxy ini
  milik pemilik backend (A1/A2) — **bukan** bagian website statis frontend. Minta
  A1/A2 menambahkannya lalu restart backend/daemon.
- **Subdomain terpisah (mis. frontend `app.<domain>`, API `api.<domain>`):** minta A1
  mengubah `config.js` ke `https://api.<domain>/api` **dan** minta A2 menambahkan
  `https://app.<domain>` ke `CORS_ALLOW_ORIGINS` di `.env` backend, lalu restart daemon.
- Jangan mencampur HTTP dan HTTPS (mixed content akan diblokir browser).

## 7. Checklist uji dari URL produksi (jendela incognito)

- [ ] `https://<domain-frontend>/login.html` dan `register.html` terbuka.
- [ ] Register akun baru berhasil, lalu login berhasil.
- [ ] Setiap halaman (`index.html`, `divisi.html`, `pengurus.html`, `kegiatan.html`,
      `profil.html`) bisa dibuka langsung dan di-refresh tanpa 404.
- [ ] CRUD Divisi, Pengurus, dan Kegiatan berjalan dari browser.
- [ ] Login sebagai user biasa: tombol aksi admin tersembunyi; aksi admin (POST/PUT/DELETE
      yang khusus admin) ditolak `403` oleh backend.
- [ ] Hapus token dari `localStorage` lalu buka halaman terlindungi → diarahkan ke
      `login.html`.
- [ ] Tab **Network**: tidak ada request ke `localhost`/`127.0.0.1`.
- [ ] Console: tidak ada error CORS atau mixed-content; semua request HTTPS.
- [ ] Halaman tidak dikenal menampilkan `404.html`.

## 8. Keamanan web root

- [ ] `git ls-files | findstr /I ".env"` di repo hanya menemukan `.env.example`
      (di repo lokal; di server jalankan `git ls-files | grep -i "\.env"`).
- [ ] Tidak ada `.env`, `go.sum` credential, atau berkas secret di web root frontend.
- [ ] `backend/`, `PRD/`, dan `.git/` tidak dapat diakses lewat URL frontend.

## 9. Update aplikasi

```bash
# 👤 Opsi Git
cd /www/wwwroot/simorg
git pull
# tidak perlu restart: berkas statis langsung terpakai (hard refresh browser bila perlu)
```

Untuk unggah manual, timpa berkas lama dengan isi `frontend/` terbaru.

## 10. Troubleshooting singkat

| Gejala | Penyebab umum | Tindakan |
|---|---|---|
| Semua request API gagal / CORS | `config.js` masih localhost/placeholder, atau origin belum diizinkan | Perbarui `config.js` (A1) / `CORS_ALLOW_ORIGINS` (A2) |
| `404` saat refresh halaman | `error_page 404 /404.html;` salah/berkas tidak ada | Perbaiki konfigurasi dan pastikan `404.html` terunggah |
| Mixed content | Halaman HTTPS memanggil API HTTP | Pastikan API juga HTTPS |
| Halaman menampilkan daftar folder | Running directory menunjuk root repo | Set ke `/frontend` atau unggah isi `frontend/` saja |
| CORS error ganda | Header CORS ditambahkan di Nginx **dan** aplikasi | Hapus header CORS dari Nginx |
