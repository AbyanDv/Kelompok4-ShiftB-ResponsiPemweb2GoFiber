# Anggota 2 — Step 8: openapi.yaml & Bahan Video

**Prasyarat:** `main` sudah berisi gabungan 3 anggota (lihat step 7).

## File yang dibuat
`backend/docs/openapi.yaml`, `PRD/anggota-2/bahan-video.md`

## Instruksi
1. **openapi.yaml** (OpenAPI 3.0): dokumentasikan **seluruh API** (baca kode & §6): server (localhost & produksi), skema `bearerAuth` (JWT), skema respons umum (`Success`, `Error`, `Meta`), skema `User`, `Divisi`, `Pengurus`, `Kegiatan` beserta request body (dengan batas validasi), semua endpoint di §6.2 dengan parameter `page/limit/search/divisi_id/status`, dan respons 200/201/400/401/403/404/409/422. Pastikan sesuai perilaku kode sebenarnya. Validasi sintaks: `npx @redocly/cli lint backend/docs/openapi.yaml` atau editor.swagger.io.
2. **bahan-video.md**: file yang akan ditunjukkan (model/repo/service/handler/routes Pengurus, `pengurus.html/js`, `openapi.yaml`, panduan deploy aaPanel) dan 5–8 poin penjelasan per bagian: alur request → middleware Auth → HanyaPeran → handler → service → repository; Preload relasi; pagination+search (kenapa `Count` sebelum `Limit`); validasi 422 & pemetaan error 409; urutan middleware role; cross-compile & Supervisor di aaPanel, Reverse Proxy + SSL, PORT dari env; konfigurasi CORS/HTTPS produksi. Anda wajib bisa menjelaskan semuanya.

## Verifikasi
YAML valid; setiap endpoint di §6.2 muncul di `openapi.yaml`.

## Commit & push
`git add backend/docs PRD/anggota-2 && git commit -m "docs(anggota-2): openapi dan bahan video [step-8]" && git push`

## Selesai jika
- [ ] `openapi.yaml` valid dan lengkap.
- [ ] Siap menjelaskan job desk sendiri di video (kode + cara kerja).
