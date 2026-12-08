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

<<<<<<< HEAD
## 2026-12-07 — Tahap 4 (Penugasan Massal M3-07 & Tampilan per Peran M3-09)
- **Anggota**: Ziyad Raziq Lahitidra Afey (Backend 1)
- **Permintaan**: Membuat layanan penugasan massal CSV all-or-nothing (`M3-07`) dengan penguncian berurutan serta layanan tampilan penugasan per peran (`M3-09`) yang menyembunyikan data sensitif mahasiswa dari mitra.
- **Bagian yang dipakai**: `internal/service/errors.go`, `internal/service/massal.go`, `internal/service/massal_test.go`, `internal/service/penugasan_peran.go`, `internal/service/penugasan_peran_test.go`
- **Verifikasi**: Dijalankan dengan `go test -v . ./internal/service ./internal/http/middleware`.
=======
## 2026-12-07 — Skema Database, Constraint, Seed, dan Docker Compose
- **Anggota**: Ledwino Galih Wandhanu (Backend 2)
- **Permintaan**: Lengkapi `docker-compose.yml` yang terpotong serta menyusun skema 7 tabel (`001_skema.sql`), indeks/unique index parsial/trigger append-only (`002_constraint.sql`), dan data seed fiktif dengan hash `bcrypt` (`900_seed.sql`) sesuai Proposal E2, `impor.go`, `penugasan.go`, dan `openapi.yaml`.
- **Bagian yang dipakai**: `docker-compose.yml`, `db/migrations/001_skema.sql`, `db/migrations/002_constraint.sql`, `db/migrations/900_seed.sql`
- **Verifikasi**: Dijalankan dengan `docker compose down -v` lalu `docker compose up -d --wait db`, serta pengecekan tabel dan data seed memakai `docker compose exec db psql -U capstone -d capstone_m3b` (7 tabel terbentuk, 9 proyek dan 3 penugasan tersimpan).

## 2026-12-07 — Service, Handler, Repository PostgreSQL, dan Tes Proyek, Katalog, Rekap, Ekspor
- **Anggota**: Ledwino Galih Wandhanu (Backend 2)
- **Permintaan**: Mengimplementasikan service, HTTP handler, unit test, validasi kontrak `openapi.yaml` (`kin-openapi/openapi3filter`), serta repository PostgreSQL (`pgx/v5`) dan tes integrasi database untuk proyek/moderasi/tutup/katalog v1 & v2 (`M3-02`, `M3-03`, `M3-04`, `TMB-01`) dan rekap/ekspor CSV (`M3-11`).
- **Bagian yang dipakai**: `go.mod`, `go.sum`, `internal/service/proyek.go`, `internal/service/proyek_test.go`, `internal/service/rekap.go`, `internal/service/rekap_test.go`, `internal/http/handler/proyek.go`, `internal/http/handler/proyek_test.go`, `internal/http/handler/rekap.go`, `internal/http/handler/rekap_test.go`, `internal/repository/postgres.go`, `internal/repository/proyek.go`, `internal/repository/rekap.go`, `internal/repository/proyek_rekap_integration_test.go`
- **Verifikasi**: Dijalankan di container `golang:1.26-alpine` terhadap `db_test` dengan `TEST_DATABASE_URL=... go test -v . ./internal/...` (oruh unit test, uji kontrak OpenAPI, dan 2 tes integrasi PostgreSQL lulus).


>>>>>>> 261c873c6adbb6f23dff0688aa4e83d5b99f54f7
