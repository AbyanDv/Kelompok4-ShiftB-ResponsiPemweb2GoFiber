# Bahan Video A3 — CRUD Kegiatan, Deploy Frontend, Dokumentasi

Target durasi ±5 menit. Jangan tampilkan `.env`, token asli, atau secret di layar.

## Urutan tampil (ringkas)

1. `backend/internal/model/kegiatan.go`
2. `backend/internal/repository/kegiatan_repository.go`
3. `backend/internal/service/kegiatan_service.go`
4. `backend/internal/handler/kegiatan_handler.go`
5. `backend/internal/router/kegiatan_routes.go`
6. `backend/internal/handler/kegiatan_handler_test.go`
7. `frontend/kegiatan.html` + `frontend/js/kegiatan.js`
8. `frontend/404.html`, `deploy/frontend/DEPLOY-FRONTEND.md`, `README.md`

---

## 1. Model — `kegiatan.go` (30–40 detik)

- Field sesuai kontrak: `id, judul, deskripsi, lokasi, tanggal, status, divisi_id, divisi, dibuat_oleh, created_at, updated_at`.
- `Tanggal time.Time` dengan `gorm:"type:date"` → disimpan sebagai DATE; JSON tetap ISO.
- `Status` punya konstanta `rencana|berjalan|selesai|batal` dan default `rencana`.
- Relasi `Divisi` lewat `DivisiID` dengan constraint `OnDelete:RESTRICT` → divisi yang masih dipakai kegiatan tidak bisa dihapus.
- `DibuatOleh` **tanpa FK** (sesuai kontrak), diisi dari token.
- `TableName()` = `kegiatan`; `init()` memanggil `Register(&Kegiatan{})` agar ikut AutoMigrate.

## 2. Repository — `kegiatan_repository.go` (40–50 detik)

- Interface `KegiatanRepository` + konstruktor `NewKegiatanRepository(db)`.
- `List` memakai satu query builder:
  - search: `(LOWER(judul) LIKE LOWER(?) OR LOWER(lokasi) LIKE LOWER(?))` — **dalam kurung** supaya OR tidak mengalahkan filter.
  - filter `status` bila tidak kosong; filter `divisi_id` bila > 0.
  - `Count` **sebelum** `Limit/Offset` agar `meta.total` benar.
  - `Preload("Divisi")`, urut `tanggal DESC, id DESC`.
- `FindByID` juga Preload; `Create`/`Update` memuat ulang dengan Preload agar respons langsung berisi `divisi`.
- `Update` memakai `map[string]any` supaya `deskripsi` kosong tetap tersimpan; `dibuat_oleh` tidak ikut di-update.
- `DivisiExists` dipakai service untuk validasi `divisi_id`.

## 3. Service — `kegiatan_service.go` (40–50 detik)

- Menampung logika; handler tetap tipis.
- `Create(in, userID)`:
  - cek divisi ada → kalau tidak, `apperror.Validation({"divisi_id":"divisi tidak ditemukan"})` (422).
  - parse tanggal `time.Parse("2006-01-02")`; gagal → 422 `errors.tanggal`.
  - `TrimSpace` semua string; set `DibuatOleh = userID` dari JWT.
- `Update(id, in)`: cek data ada (404), cek divisi, parse tanggal, **tidak mengubah `dibuat_oleh`**.
- `Delete(id)`: cek ada (404) lalu hapus.
- `mapKegiatanError`: `gorm.ErrRecordNotFound` → 404 `"Kegiatan tidak ditemukan"`; sisanya 500 generik.

## 4. Handler — `kegiatan_handler.go` (40–50 detik)

- DTO `KegiatanRequest` dengan tag `validate` persis kontrak:
  `judul min=3 max=150`, `deskripsi max=1000`, `lokasi max=150`,
  `tanggal datetime=2006-01-02`, `status oneof=rencana berjalan selesai batal`, `divisi_id gt=0`.
- `List`: baca pagination, `search`, `status`, `divisi_id`.
  - `divisi_id` bukan angka → 400.
  - `status` di luar enum → **422** dengan `errors.status` (pilihan konsisten).
- `Create`: `BindAndValidate` → 400 body rusak / 422 validasi; `dibuat_oleh` dari `middleware.CurrentUserID(c)` — **tidak bisa dikirim klien**.
- `Detail`, `Update`, `Delete` memakai `ParseID` (400 bila ID salah) dan `response.OK/Created`.

## 5. Routes — `kegiatan_routes.go` (30–40 detik)

- Mengikuti pola §6.5: `repo → svc → handler`, grup `/kegiatan` dengan `middleware.Auth`.
- `GET /`, `GET /:id` → semua yang login.
- `POST /`, `PUT /:id` → **semua yang login** (user boleh tambah/ubah).
- `DELETE /:id` → `middleware.HanyaPeran(model.RoleAdmin)` **ditulis sebelum** `h.Delete` (urutan Fiber v3).
- Tekankan perbedaan hak akses Kegiatan vs Pengurus/Divisi: hanya DELETE yang admin.

## 6. Test — `kegiatan_handler_test.go` (30–40 detik)

- `package handler_test`, memakai `testutil.NewEnv` (sqlite in-memory), `env.Do`.
- Skenario: login demo admin/user; create user 201 (`dibuat_oleh` = id user), update 200, delete user 403, delete admin 200 → detail 404.
- Validasi: body kosong 422 (cek field), tanggal salah 422, status di luar enum 422, `divisi_id` 9999 → 422.
- Filter: search judul/lokasi, `status`, `divisi_id`, kombinasi ketiganya, serta `meta.total`/`total_pages` dan urutan `tanggal DESC`.
- Jalankan `go test ./... -count=1` di video (hasil hijau).

## 7. Frontend — `kegiatan.html` + `kegiatan.js` (50–60 detik)

- `auth.requireLogin(); ui.renderNav('kegiatan');`
- Toolbar: search (debounce 400 ms), filter status, filter divisi; tombol **Tambah Kegiatan tampil untuk semua user login**.
- Tabel: No, Judul, Tanggal (`ui.formatDate`), Lokasi, Divisi (hasil Preload), Status sebagai badge:
  rencana=`badge-info`, berjalan=`badge-warning`, selesai=`badge-success`, batal=`badge-danger`.
- `muatDivisi()` mengambil `GET /divisi?limit=100` untuk filter + dropdown form.
- `muatData()` mengirim `page, limit, search, status, divisi_id`, render pagination, loading, dan pesan kosong.
- Form `<dialog id="formDialog" class="modal">`; field `name` = nama JSON.
- Edit mengisi `item.tanggal.slice(0,10)` agar cocok dengan `input type="date"`.
- 422 → `ui.showFieldErrors(form, err.errors)`; sukses → toast + reload.
- **Edit untuk semua user; tombol Hapus hanya dirender bila `auth.isAdmin()`**, tetap dengan `ui.confirm`; backend tetap penentu 403.
- Semua data lewat `ui.escape` untuk mencegah XSS.

## 8. Deploy frontend, 404, dan dokumentasi (40–50 detik)

- `frontend/404.html`: halaman statis bergaya `style.css`, tautan relatif ke `index.html`; dipasang lewat `error_page 404 /404.html;`.
- `deploy/frontend/DEPLOY-FRONTEND.md`:
  - website **Pure static** di aaPanel, domain + A record, SSL Let's Encrypt + Force HTTPS;
  - unggah **isi** `frontend/` saja, atau Git clone + **Running directory `/frontend`** supaya `backend/`, `PRD/`, `.git/` tidak terekspos;
  - jangan menambah header CORS di Nginx; API dipanggil langsung lewat `config.js` (`https://bb4.athafa.cloud/api`);
  - karena situs multi-halaman statis dengan tautan relatif, refresh `divisi.html`/`pengurus.html`/`kegiatan.html`/`profil.html` tidak 404.
- `docs/checklist-integrasi.md`: bukti tiap persyaratan responsi.
- `README.md`: job desk, akun uji, tabel API, cara menjalankan, URL, tautan video.

---

## Kalimat kunci yang perlu dijelaskan

- Kenapa search dibungkus kurung: agar `OR` tidak membatalkan filter `status`/`divisi_id`.
- Kenapa `Count` sebelum `Limit/Offset`: total harus jumlah seluruh baris, bukan jumlah halaman.
- Kenapa `dibuat_oleh` dari JWT: mencegah klien memalsukan pembuat data.
- Kenapa user boleh POST/PUT tapi tidak DELETE Kegiatan: aturan §6.2.
- Kenapa `Update` memakai map dan tidak menyentuh `dibuat_oleh`: field kosong tetap tersimpan, kepemilikan tidak berubah.
- Kenapa deploy memakai Running directory `/frontend`: keamanan, mencegah source/`.env`/PRD terekspos.
