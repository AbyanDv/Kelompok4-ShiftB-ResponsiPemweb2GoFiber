# Anggota 1 — Step 8: Frontend Fondasi → **CHECKPOINT-3**

**Prasyarat:** CP-1 selesai (backend jalan). Kontrak frontend §6.6 adalah acuan utama.

## File yang dibuat
`frontend/css/style.css`, `frontend/js/config.js`, `frontend/js/ui.js`, `frontend/js/api.js`, `frontend/js/auth.js`

## Instruksi
1. **config.js**:
   ```js
   const isLocal = ["localhost", "127.0.0.1"].includes(location.hostname);
   window.APP_CONFIG = { API_URL: isLocal ? "http://localhost:8080/api" : "https://GANTI-DENGAN-URL-API-PRODUKSI/api" };
   ```
2. **api.js**: `fetch` dengan header `Content-Type: application/json` dan `Authorization: Bearer <token>` bila token ada (`localStorage` key `simorg_token`). Parsing query dari objek `params` (abaikan nilai kosong). Respons non-2xx → `throw new ApiError(status, message, errors)`. Gagal jaringan → `ApiError(0, "Tidak dapat terhubung ke server")`. Status **401** (kecuali permintaan login/register) → hapus sesi dan `location.href = "login.html"`.
3. **auth.js**: `saveSession({token, user})` (key `simorg_token`, `simorg_user`), `getToken`, `getUser`, `isLoggedIn`, `isAdmin` (`user.role === "admin"`), `requireLogin()` (redirect `login.html` bila belum), `logout()` (panggil `POST /auth/logout` best-effort, hapus sesi, redirect `login.html`).
4. **ui.js**: semua fungsi kontrak §6.6. `renderNav(active)` membuat navbar: brand SIMORG, tautan `index.html`, `divisi.html`, `pengurus.html`, `kegiatan.html`, `profil.html` (aktif diberi kelas `active`), nama & role pengguna, tombol Logout. `toast` menumpuk di pojok kanan atas dan hilang otomatis (~3 dtk). `showFieldErrors` menyisipkan `<small class="field-error">` setelah input ber-`name` yang sesuai dan juga menandai input. `confirm` memakai `<dialog>` sendiri (dibuat dinamis). `renderPagination` menampilkan Prev / nomor / Next + info "Halaman x dari y (total n)". `escape()` **wajib** dipakai saat memasukkan data ke `innerHTML` (cegah XSS). `formatDate` → format lokal Indonesia.
5. **style.css**: rapi & responsif, sederhana. Wajib menyediakan kelas kontrak: `container card toolbar table btn btn-primary btn-danger btn-sm form-group form-control field-error badge badge-info badge-success badge-warning badge-danger pagination modal loading`, gaya `dialog.modal` (+ `::backdrop`), `.toast-container`, `.nav` (+`.active`), tabel yang bisa di-scroll horizontal di layar kecil. Jangan bergantung pada CDN.

## Verifikasi
Buat halaman sementara (jangan di-commit) atau tunggu step 10. Minimal: `node --check frontend/js/*.js` bebas error sintaks. Layani statis: `cd frontend && python -m http.server 5500` (port 5500 sudah ada di CORS `.env.example`).

## Commit & push — **CHECKPOINT-3**
```bash
git add frontend && git commit -m "[CHECKPOINT-3] feat(anggota-1): frontend fondasi css ui api auth [step-8]" && git push
```
👉 Beri tahu A2 & A3.

## Selesai jika
- [ ] Semua fungsi `api`, `auth`, `ui` pada §6.6 ada dengan nama persis.
- [ ] Tidak ada URL API di-hardcode selain `config.js`.
