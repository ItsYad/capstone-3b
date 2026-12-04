# Changelog Kontrak API — Tim 3-B (T7)


## [2.0.0] - 2026-12-04 (Tahap 1 — Kontrak API Awal)

### Ditambahkan

- Kontrak `openapi.yaml` (OpenAPI 3.0.3) untuk 24 endpoint Modul 3 (E3) beserta `spec.go` (`//go:embed`) dan `spec_test.go`.
- Endpoint `GET /api/v2/proyek` untuk jalur T7 (mengganti `sisa_kuota` menjadi boolean `tersedia`, dan `mitra` string menjadi objek `{ kode_mitra, nama }`) tanpa mengubah `/api/v1/proyek`.

### Penyelarasan dengan Kamus Data Bersama

- Format paginasi datar `{ data, halaman, per_halaman, total }`.
- Format error standar `{ error: { kode, pesan, detail } }` dengan kode umum kamus (`PERMINTAAN_RUSAK`, `TIDAK_TERAUTENTIKASI`, `DILARANG`, `TIDAK_DITEMUKAN`, `VALIDASI_GAGAL`, `TERLALU_BANYAK_PERMINTAAN`).
- Impor CSV (`M3-01`) memakai laporan parsial `{ diproses, berhasil, gagal }`.
