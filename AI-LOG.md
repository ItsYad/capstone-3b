# AI Usage Log — Tim 3-B

## 2026-12-04 — Perbaikan Tahap 1 (Khusus Bagian Ziyad: Kontrak API)
- **Anggota**: Ziyad Raziq Lahitidra Afey (Backend 1)
- **Permintaan**: Membersihkan berkas di luar pembagian tugas Tahap 1, lalu menyusun ulang `openapi.yaml`, `spec.go`, dan `spec_test.go` dengan gaya kode sederhana sesuai pembagian tugas Minggu 1 (kontrak API T7) dan Kamus Data Bersama.
- **Bagian yang dipakai**: `go.mod`, `openapi.yaml`, `spec.go`, `spec_test.go`, `CHANGELOG-API.md`
- **Verifikasi**: Dijalankan dengan `go test -v .`.

## 2026-12-04 — Tahap 2 (Autentikasi, JWT, dan Middleware)
- **Anggota**: Ziyad Raziq Lahitidra Afey (Backend 1)
- **Permintaan**: Membuat layanan autentikasi (`bcrypt`, JWT HS256 2 jam, batas percobaan gagal 5x/15 menit, cek kepemilikan proyek) dan middleware HTTP (`Auth`, `WajibPeran`, `CORS`, `Logger`) dengan format galat Kamus Data Bersama dan gaya kode pemula.
- **Bagian yang dipakai**: `internal/service/errors.go`, `internal/service/auth.go`, `internal/service/auth_test.go`, `internal/http/middleware/auth.go`, `internal/http/middleware/cors_logger.go`, `internal/http/middleware/middleware_test.go`
- **Verifikasi**: Dijalankan dengan `go test -v . ./internal/service ./internal/http/middleware`.

## 2026-12-06 — Tahap 3 (Impor CSV M3-01)
- **Anggota**: Ziyad Raziq Lahitidra Afey (Backend 1)
- **Permintaan**: Membuat layanan impor CSV parsial dan idempoten untuk pengguna, mitra, kelompok, dan anggota kelompok (`M3-01`) menggunakan `encoding/csv` sesuai Kamus Data Bersama §5 dan skenario `uji-galat/mahasiswa_42_baris_2_rusak.csv`.
- **Bagian yang dipakai**: `internal/service/impor.go`, `internal/service/impor_test.go`
- **Verifikasi**: Dijalankan dengan `go test -v . ./internal/service ./internal/http/middleware`.

## 2026-12-07 — Tahap 4 (Penugasan Massal M3-07 & Tampilan per Peran M3-09)
- **Anggota**: Ziyad Raziq Lahitidra Afey (Backend 1)
- **Permintaan**: Membuat layanan penugasan massal CSV all-or-nothing (`M3-07`) dengan penguncian berurutan serta layanan tampilan penugasan per peran (`M3-09`) yang menyembunyikan data sensitif mahasiswa dari mitra.
- **Bagian yang dipakai**: `internal/service/errors.go`, `internal/service/massal.go`, `internal/service/massal_test.go`, `internal/service/penugasan_peran.go`, `internal/service/penugasan_peran_test.go`
- **Verifikasi**: Dijalankan dengan `go test -v . ./internal/service ./internal/http/middleware`.

## 2026-12-08 — Penyelesaian Masalah Integrasi, Tahap 5 & Tahap 6 (T7 Lengkap)
- **Anggota**: Ziyad Raziq Lahitidra Afey (Ketua / Backend 1)
- **Permintaan**: Memperbaiki konflik merge dan duplikasi simbol, melengkapi handler & repository serta `cmd/server/main.go`, lalu menyelesaikan Tahap 5 (tes matriks otorisasi E5 24 endpoint x 4 peran, tes tabel galat Kamus Data, tes snapshot v1 & kompatibilitas `/api/v2/proyek`) dan Tahap 6 (koleksi Postman 3 alur inti dan laporan 1 halaman T7 di `docs/laporan-t7.md`).
- **Bagian yang dipakai**: `internal/http/handler/t7_lengkap_test.go`, `docs/integrasi.md`, `docs/perubahan-kontrak.md`, `docs/postman.json`, `docs/laporan-t7.md`, `cmd/server/main.go`
- **Verifikasi**: Dijalankan dengan `go test -v -count=1 ./...`, `go vet ./...`, dan `go build ./...`.

## 2026-12-08 — Pengujian Transaksi & Konkurensi, Docker Compose, dan README
- **Anggota**: Muhammad Alfaraldi Raihan (Backend 3)
- **Permintaan**: Menambahkan pengujian transaksi dan konkurensi PostgreSQL untuk penugasan (`BuatPenugasan` paralel, satu kelompok ke dua proyek paralel, dan `PindahPenugasan` paralel), menyelaraskan `GO_VERSION` pada `docker-compose.yml` dan `.env.example` ke `1.26`, serta menyusun `README.md` lengkap (instalasi lokal, Docker Compose, pengujian, dan deploy).
- **Bagian yang dipakai**: `internal/repository/penugasan_concurrency_test.go`, `docker-compose.yml`, `.env.example`, `README.md`
- **Verifikasi**: Dijalankan dengan `go test -v ./...`, `go vet ./...`, dan `go build ./...`.
