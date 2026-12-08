# Catatan Perubahan Kontrak API (`docs/perubahan-kontrak.md`)

Sesuai rencana mitigasi risiko bagian **H** pada proposal, setiap perubahan pada `openapi.yaml` dicatat dan disepakati bersama tim backend & frontend.

## Perubahan v1 -> v2 (Jalur Tantangan T7)
- **Endpoint terdampak**: `GET /api/v2/proyek` (endpoint `GET /api/v1/proyek` tetap dipertahankan tanpa perubahan).
- **Perubahan field**:
  1. `sisa_kuota` (`0` atau `1`) diganti menjadi `tersedia` (`boolean`).
  2. `mitra` (`string` nama mitra) dan `kode_mitra` terpisah diganti menjadi objek `mitra: { "kode_mitra": "...", "nama": "..." }`.
- **Dampak frontend**: Halaman katalog dapat bermigrasi bertahap ke `/api/v2/proyek` sementara integrasi awal tetap berjalan lancar di `/api/v1/proyek`.
