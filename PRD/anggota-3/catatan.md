# Catatan A3

Catatan masalah/konflik pada file milik anggota lain (baca saja, tidak diperbaiki di sini).

## Step 1

- Semua checkpoint A1 (CP-1 s.d. CP-4) sudah tersedia dan sudah di-merge ke branch `anggota-3`.
- Belum ada masalah kontrak yang ditemukan pada file A1/A2.
- **Lingkungan lokal:** `go.mod` A1 menargetkan Go `1.27.1`, sedangkan Go terpasang awalnya `1.27.0`. Build pertama gagal saat Go mencoba mengunduh toolchain `1.27.1` dari `sum.golang.org` (koneksi IPv6 terputus). `go.mod`/`go.sum` **tidak diubah**; workaround hanya pada env var per-perintah: `GOPROXY=https://goproxy.cn,https://proxy.golang.org,direct` dan `GOSUMDB=sum.golang.google.cn`. Setelah toolchain terunduh, `go version` di dalam `backend/` = `1.27.1`.
