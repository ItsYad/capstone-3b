# Catatan Perubahan Kontrak API (`docs/perubahan-kontrak.md`)

Sesuai rencana mitigasi risiko bagian **H** pada proposal, setiap perubahan pada `openapi.yaml` dicatat dan disepakati bersama tim backend & frontend.

## Perubahan v1 -> v2 (Jalur Tantangan T7)
- **Endpoint terdampak**: `GET /api/v2/proyek` (endpoint `GET /api/v1/proyek` tetap dipertahankan tanpa perubahan).
- **Perubahan field**:
  1. `sisa_kuota` (`0` atau `1`) diganti menjadi `tersedia` (`boolean`).
  2. `mitra` (`string` nama mitra) dan `kode_mitra` terpisah diganti menjadi objek `mitra: { "kode_mitra": "...", "nama": "..." }`.
- **Dampak frontend**: Halaman katalog dapat bermigrasi bertahap ke `/api/v2/proyek` sementara integrasi awal tetap berjalan lancar di `/api/v1/proyek`.


---

Dicatat oleh PIC kontrak (Ziyad). Frontend menjalankan `npm run gen:api` setelah tiap perubahan.

| Tanggal | Commit | Perubahan | Dampak ke frontend |
|---|---|---|---|
| 2026-11-24 | (awal) | `openapi.yaml` di akar repo masih kosong; frontend memakai draf E3 (`frontend/openapi.draft.yaml`, v0.1.0-draf) | Tipe dibangkitkan dari draf |
| 2026-12-04 | `a8e7c88` | `openapi.yaml` di akar repo sudah terisi (v2.0.0, 33 KB): auth, impor, proyek v1/v2, rekap, penugasan, riwayat, ekspor | `scripts/kontrak.mjs` kini memilih berkas ini otomatis, tetapi `src/api/schema.d.ts` masih dibangkitkan dari draf. Ada selisih, lihat bagian di bawah |

## Selisih draf E3 vs `openapi.yaml` resmi (dicek 2026-12-09)

Frontend (tipe `src/api/schema.d.ts`, kini dibangkitkan dari `openapi.yaml` resmi) sebelumnya mengikuti draf. Kontrak resmi menjadi acuan; frontend yang menyesuaikan (tugas D7 di `docs/PAPAN-PM.md`). Backend tidak diubah.

| # | Draf E3 (dipakai kode sekarang) | `openapi.yaml` resmi | Dampak di frontend |
|---|---|---|---|
| 1 | `Rekap.jumlah_penugasan_draf` | Tidak ada. `RekapResponse` hanya `kelompok_belum_ditugaskan`, `proyek_tersedia` | Kartu Umumkan, Rekap, dan kartu angka beranda menampilkan kosong. Hitung dari `GET /penugasan?status=draf` (`total`) **Sudah disesuaikan di frontend (2026-12-09).** |
| 2 | Pindah: body `kode_proyek_tujuan` | Body `ke_kode_proyek` | Aksi pindah ditolak 422 **Sudah disesuaikan di frontend (2026-12-09).** |
| 3 | Unggah CSV: field `berkas`; massal membalas `{dibuat}`; impor membalas `{diproses, dibuat, diperbarui}` | Field `file`; massal membalas `{jumlah_dibuat, penugasan[]}`; impor membalas `{diproses, berhasil, gagal[{baris, alasan}]}` | Unggah gagal 400/422; laporan impor salah baca **Sudah disesuaikan di frontend (2026-12-09).** |
| 4 | `proyek_tersedia[].mitra` (nama) | Hanya `kode_mitra` (tanpa nama) | "({p.mitra})" kosong di Rekap dan pilihan proyek penugasan. Tampilkan `kode_mitra` **Sudah disesuaikan di frontend (2026-12-09).** |
| 5 | `Penugasan.mitra` | `nama_mitra` dan `kode_mitra` (nullable) | Penugasan saya kosong. Pakai `nama_mitra` **Sudah disesuaikan di frontend (2026-12-09).** |
| 6 | `kelompok_belum_ditugaskan[].jumlah_anggota` | `pembimbing` (nullable) | Kolom anggota kosong **Sudah disesuaikan di frontend (2026-12-09).** |
| 7 | `pengguna.id_pengguna` (number) | `pengguna.email`; tanpa `id_pengguna` | Tipe store dan tes; tidak dipakai di UI **Sudah disesuaikan di frontend (2026-12-09).** |
| 8 | Enum `Peran`, `StatusProyek`, `StatusPenugasan` | `status` hanya `string`; enum peran hanya di login | Alias tipe di `api/tipe.ts` dibuat sendiri **Sudah disesuaikan di frontend (2026-12-09).** |
| 9 | Riwayat: filter `kode_kelompok` | Hanya `halaman`, `per_halaman` | Filter tidak berefek di server **Sudah disesuaikan di frontend (2026-12-09).** |
| 10 | Katalog `GET /proyek` (v1: `sisa_kuota`, `mitra` string) | v1 tetap ada; v2 `GET /api/v2/proyek` memakai `tersedia` dan `mitra{kode_mitra,nama}` | Tidak ada perubahan; frontend tetap di v1. **Dicek, tidak perlu disesuaikan (2026-12-09).** |
| 11 | `error.detail` array `[{field, pesan, baris}]` | Objek `{field: pesan}`; CSV massal 422 memakai `detail.baris_gagal[{baris, alasan}]` (dari kode Go; `openapi.yaml` hanya menyebut objek bebas) | Galat per field di formulir dan tabel baris massal tidak muncul. `ApiError.detail` kini objek; helper `pesanField` dan `barisGagal` di `api/client.ts`. **Sudah disesuaikan di frontend (2026-12-09).** |

Catatan: nama field multipart (`file`) dan beberapa bentuk respons perlu dibuktikan lewat uji ke backend asli (T2); bila handler berbeda dari `openapi.yaml`, itu dicatat sebagai temuan untuk Ziyad.

## Usulan dari frontend

### U1. Service `frontend` di `docker-compose.yml` (untuk Ziyad)

**Status 2026-12-09: sudah dikerjakan.** `docker-compose.yml` kini lengkap (103 baris) dan memuat service `frontend` serta `CORS_ALLOWED_ORIGINS`. Sisa: pastikan `.env` server memuat origin frontend (U2). Usulan awal (sebagai arsip), saat berkas masih terpotong di baris 54:

```yaml
  frontend:
    profiles: ["frontend"]
    image: nginx:1.27-alpine
    container_name: ${COMPOSE_PROJECT_NAME}-frontend
    restart: unless-stopped
    ports:
      - "${FE_PORT:?}:80"
    volumes:
      - ./frontend/dist:/usr/share/nginx/html:ro
```

- Frontend memakai hash router (`/#/katalog`), jadi nginx tidak perlu aturan fallback `index.html`.
- `frontend/dist` dibangun di luar Docker: `cd frontend && VITE_API_URL=http://77.216.195.90:8106 npm run build`. Folder `dist` tidak di-commit (di `.gitignore`), jadi dibangun di server atau disalin ke server sebelum `docker compose --profile frontend up -d frontend`.

### U2. CORS

Tambahkan origin frontend ke `CORS_ALLOWED_ORIGINS` di `.env` server: `http://77.216.195.90:3106` (dan `http://localhost:3106` untuk uji lokal). Tanpa ini browser memblokir semua panggilan API dari frontend.

### U3. Kode 401

- Samakan kode 401 dengan Kamus Data (`TOKEN_TIDAK_VALID` atau `TIDAK_TERAUTENTIKASI`). UI bercabang pada status 401, jadi tidak terdampak.
### U3. Kode 401 dan 429

- **Keputusan (dikonfirmasi frontend, 14 Desember 2026):** HTTP `401` memakai kode `TIDAK_TERAUTENTIKASI` dan HTTP `429` memakai kode `TERLALU_BANYAK_PERMINTAAN`. UI bercabang pada status HTTP dan selaras dengan kedua kode tersebut.
- **Catatan:** Penyelarasan akhir kode galat `401` dan `429` terhadap Kamus Data Bersama masih dikonfirmasi.
