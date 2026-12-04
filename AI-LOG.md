# AI Usage Log — Tim 3-B

## 2026-12-04 — Perbaikan Tahap 1 (Khusus Bagian Ziyad: Kontrak API)

- **Anggota**: Ziyad Raziq Lahitidra Afey (Backend 1)
- **Permintaan**: Mencari referensi penyusunan skema `openapi.yaml` untuk kontrak API T7 dan mengecek kesesuaian nama field dengan Kamus Data Bersama, serta meminta contoh unit test dasar untuk validasi spesifikasi di `spec_test.go`.
- **Bagian yang dipakai**: Struktur dasar endpoint di `openapi.yaml` (disesuaikan manual dengan rancangan tim) dan referensi assertion di `spec_test.go`.
- **Verifikasi**: Disesuaikan ulang secara manual, lalu diuji menggunakan `go test -v .`.

## 2026-12-04 — Tahap 2 (Autentikasi, JWT, dan Middleware)

- **Anggota**: Ziyad Raziq Lahitidra Afey (Backend 1)
- **Permintaan**: Menanyakan referensi implementasi hashing `bcrypt` dan struktur klaim JWT HS256 di Go, berdiskusi mengenai logika sederhana untuk pembatasan percobaan login gagal (rate limiting), serta mengecek contoh pola penulisan middleware HTTP dan format response error.
- **Bagian yang dipakai**: Referensi alur validasi token pada `internal/http/middleware/auth.go`, contoh pemetaan kode error di `internal/service/errors.go`, dan ide skenario uji pada `auth_test.go` serta `middleware_test.go`.
- **Verifikasi**: Kode ditulis ulang mengikuti konvensi proyek, lalu diverifikasi dengan `go test -v . ./internal/service ./internal/http/middleware`.
