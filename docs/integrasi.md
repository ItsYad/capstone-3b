# Panduan Integrasi API — MyIF Capstone Modul 3 (Tim 3-B)

Dokumen ini disiapkan sebagai bagian dari jalur tantangan **T7 (Kontrak API dan Dokumentasi)** agar tim frontend maupun pihak luar dapat mengintegrasikan seluruh endpoint tanpa perlu bertanya langsung ke backend.

## 1. Alamat Layanan & Konvensi Dasar

| Lingkungan | URL Dasar |
|---|---|
| Server Publik (VPS) | `http://77.216.195.90:8106` |
| Lokal Docker Compose | `http://localhost:8106` |
| Mock Server Prism (`openapi.yaml`) | `http://localhost:4010` |

- **Kontrak OpenAPI**: `GET /openapi.yaml`
- **Healthcheck**: `GET /healthz` (`200` saat database sehat, `503` saat terputus)
- **Format JSON**: `snake_case` berbahasa Indonesia, tanggal-waktu **RFC 3339** (`Asia/Jakarta`).
- **Autentikasi**: Header `Authorization: Bearer <token>` (JWT HS256 berlaku 2 jam).
- **Paginasi**: query `halaman` (mulai `1`) dan `per_halaman` (default `20`, maks `100`). Respons datar:
  ```json
  { "data": [], "halaman": 1, "per_halaman": 20, "total": 0 }
  ```

---

## 2. Tabel Kode Galat Standar (Kamus Data Bersama + Modul 3)

Format respons galat:
```json
{
  "error": {
    "kode": "VALIDASI_GAGAL",
    "pesan": "Data masukan tidak valid",
    "detail": { "judul": "minimal 3 karakter" }
  }
}
```

| Status HTTP | `error.kode` | Arti & Penyebab |
|---|---|---|
| `400` | `PERMINTAAN_RUSAK` | Body JSON rusak, tipe field salah, atau parameter path bukan angka |
| `401` | `TIDAK_TERAUTENTIKASI` | Belum login, header `Authorization` hilang, token salah, atau kedaluwarsa *(dikonfirmasi frontend, 14 Desember 2026)* |
| `403` | `DILARANG` | Peran atau kepemilikan data tidak diizinkan |
| `404` | `TIDAK_DITEMUKAN` | Data tidak ada (atau proyek belum terbit saat diminta mahasiswa/dosen) |
| `409` | `KUOTA_HABIS` | Proyek tujuan sudah berstatus `penuh` (sudah dipegang 1 kelompok) |
| `409` | `KELOMPOK_SUDAH_DITUGASKAN` | Kelompok sudah memiliki penugasan aktif |
| `409` | `PROYEK_BELUM_TERBIT` | Proyek belum berstatus `terbit` |
| `409` | `STATUS_TIDAK_VALID` | Transisi status proyek/penugasan tidak diperbolehkan |
| `409` | `TIDAK_ADA_PENUGASAN` | Tidak ada penugasan `draf` yang siap diumumkan |
| `422` | `VALIDASI_GAGAL` | JSON sah tetapi melanggar aturan validasi (atau baris CSV massal gagal) |
| `429` | `TERLALU_BANYAK_PERMINTAAN` | Terlalu banyak percobaan login gagal (maks. 5 kali per 15 menit) *(dikonfirmasi frontend, 14 Desember 2026)* |
| `503` | — (`healthz`) | Database tidak terjangkau dalam batas waktu 2 detik |

> **Catatan kode galat `401` dan `429`:** Pemakaian `TIDAK_TERAUTENTIKASI` (`401`) dan `TERLALU_BANYAK_PERMINTAAN` (`429`) sudah dikonfirmasi bersama frontend pada **14 Desember 2026**; penyelarasan akhir dengan Kamus Data Bersama masih dikonfirmasi.

---

## 3. Contoh `curl` untuk Seluruh 24 Endpoint

Ganti `BASE_URL=http://localhost:8106` (atau `http://77.216.195.90:8106`).

### A. Sistem & Autentikasi
```bash
# 1. Cek kesehatan
curl -s "$BASE_URL/healthz"

# 2. Unduh kontrak OpenAPI
curl -s "$BASE_URL/openapi.yaml"

# 3. Login (akun seed: KOOR01, RWS, MTR-001, 5025239233 | password: rahasia123)
curl -s -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"identitas":"KOOR01","kata_sandi":"rahasia123"}'
```

### B. Impor CSV (`koordinator`, M3-01)
```bash
# 4. Impor pengguna
curl -s -X POST "$BASE_URL/api/v1/impor/pengguna" \
  -H "Authorization: Bearer $TOKEN_KOOR" \
  -F "file=@mahasiswa.csv"

# 5. Impor mitra
curl -s -X POST "$BASE_URL/api/v1/impor/mitra" \
  -H "Authorization: Bearer $TOKEN_KOOR" \
  -F "file=@mitra.csv"

# 6. Impor kelompok
curl -s -X POST "$BASE_URL/api/v1/impor/kelompok" \
  -H "Authorization: Bearer $TOKEN_KOOR" \
  -F "file=@kelompok.csv"

# 7. Impor anggota kelompok
curl -s -X POST "$BASE_URL/api/v1/impor/anggota" \
  -H "Authorization: Bearer $TOKEN_KOOR" \
  -F "file=@anggota_kelompok.csv"
```

### C. Proyek & Katalog v1 / v2 (`M3-02`, `M3-03`, `M3-04`, `TMB-01`, `T7`)
```bash
# 8. Mitra membuat proyek draf
curl -s -X POST "$BASE_URL/api/v1/proyek" \
  -H "Authorization: Bearer $TOKEN_MITRA" \
  -H "Content-Type: application/json" \
  -d '{"judul":"Sistem Deteksi Dini","deskripsi":"Membangun sistem deteksi dini anomali operasional berbasis Go dan PostgreSQL.","kebutuhan_tim":"2 BE, 1 FE","teknologi":["go","postgresql"]}'

# 9. Katalog proyek v1 (dengan filter multi-teknologi, pencarian, urut, paginasi)
curl -s "$BASE_URL/api/v1/proyek?teknologi=go&teknologi=postgresql&q=dasbor&urut=judul&halaman=1&per_halaman=20" \
  -H "Authorization: Bearer $TOKEN_MHS"

# 10. Katalog proyek v2 (perubahan breaking: tersedia boolean & mitra objek)
curl -s "$BASE_URL/api/v2/proyek?teknologi=go&halaman=1&per_halaman=20" \
  -H "Authorization: Bearer $TOKEN_MHS"

# 11. Detail proyek
curl -s "$BASE_URL/api/v1/proyek/PRJ-2026-1-009" \
  -H "Authorization: Bearer $TOKEN_MHS"

# 12. Mitra mengubah proyek draf/ditolak
curl -s -X PUT "$BASE_URL/api/v1/proyek/PRJ-2026-1-016" \
  -H "Authorization: Bearer $TOKEN_MITRA" \
  -H "Content-Type: application/json" \
  -d '{"judul":"Verifikasi Parkir Kampus v2","deskripsi":"Pembaruan deskripsi sistem verifikasi kendaraan di gerbang kampus.","teknologi":["go","flutter"]}'

# 13. Mitra mengajukan proyek ke koordinator
curl -s -X POST "$BASE_URL/api/v1/proyek/PRJ-2026-1-016/ajukan" \
  -H "Authorization: Bearer $TOKEN_MITRA"

# 14. Koordinator memoderasi proyek (terbitkan / tolak)
curl -s -X POST "$BASE_URL/api/v1/proyek/PRJ-2026-1-017/moderasi" \
  -H "Authorization: Bearer $TOKEN_KOOR" \
  -H "Content-Type: application/json" \
  -d '{"keputusan":"terbitkan"}'

# 15. Koordinator menutup proyek (bila tidak ada penugasan aktif)
curl -s -X POST "$BASE_URL/api/v1/proyek/PRJ-2026-1-015/tutup" \
  -H "Authorization: Bearer $TOKEN_KOOR"
```

### D. Rekap, Penugasan, Massal, Riwayat & Ekspor (`M3-05`..`M3-11`)
```bash
# 16. Rekap koordinator
curl -s "$BASE_URL/api/v1/rekap" \
  -H "Authorization: Bearer $TOKEN_KOOR"

# 17. Penugasan tunggal (draf, atomik)
curl -s -X POST "$BASE_URL/api/v1/penugasan" \
  -H "Authorization: Bearer $TOKEN_KOOR" \
  -H "Content-Type: application/json" \
  -d '{"kode_kelompok":"CP-2026-1-09","kode_proyek":"PRJ-2026-1-009"}'

# 18. Penugasan massal CSV (all-or-nothing)
curl -s -X POST "$BASE_URL/api/v1/penugasan/massal" \
  -H "Authorization: Bearer $TOKEN_KOOR" \
  -F "file=@penugasan_massal.csv"

# 19. Daftar penugasan per peran (mahasiswa/dosen/mitra/koordinator)
curl -s "$BASE_URL/api/v1/penugasan?halaman=1&per_halaman=20" \
  -H "Authorization: Bearer $TOKEN_MITRA"

# 20. Pindah penugasan dengan alasan
curl -s -X POST "$BASE_URL/api/v1/penugasan/8/pindah" \
  -H "Authorization: Bearer $TOKEN_KOOR" \
  -H "Content-Type: application/json" \
  -d '{"ke_kode_proyek":"PRJ-2026-1-010","alasan":"Penyesuaian keahlian anggota kelompok"}'

# 21. Batal penugasan dengan alasan
curl -s -X POST "$BASE_URL/api/v1/penugasan/8/batal" \
  -H "Authorization: Bearer $TOKEN_KOOR" \
  -H "Content-Type: application/json" \
  -d '{"alasan":"Kelompok dipecah untuk evaluasi ulang"}'

# 22. Umumkan semua penugasan draf sekaligus
curl -s -X POST "$BASE_URL/api/v1/penugasan/umumkan" \
  -H "Authorization: Bearer $TOKEN_KOOR"

# 23. Riwayat penugasan (append-only)
curl -s "$BASE_URL/api/v1/penugasan/riwayat?halaman=1&per_halaman=20" \
  -H "Authorization: Bearer $TOKEN_KOOR"

# 24. Ekspor CSV penugasan aktif
curl -s "$BASE_URL/api/v1/penugasan/ekspor" \
  -H "Authorization: Bearer $TOKEN_KOOR"
```
