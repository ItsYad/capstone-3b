# MyIF Capstone Modul 3 — Katalog Proyek Mitra dan Penugasan Kelompok (Tim 3-B)

Layanan backend Go untuk pengelolaan katalog proyek mitra dan penugasan kelompok mahasiswa Capstone Informatika ITS, dibangun dengan arsitektur berlapis (*handler → service → repository*), PostgreSQL 16, autentikasi JWT HS256, serta kontrak OpenAPI 3.0.3 (Jalur Tantangan **T7**).

---

## Alamat Layanan

| Lingkungan | URL |
|---|---|
| Server Publik (VPS) | `http://77.216.195.90:8106` |
| Lokal Docker Compose | `http://localhost:8106` |
| Healthcheck | `GET /healthz` |
| Spesifikasi OpenAPI | `GET /openapi.yaml` |

---

## Struktur Proyek

```text
capstone-3b/
├── cmd/
│   ├── server/          # Entrypoint HTTP server (24 endpoint)
│   └── impor/           # CLI impor CSV awal (M3-01)
├── db/
│   └── migrations/      # 001_skema.sql, 002_constraint.sql, 900_seed.sql
├── docs/                # integrasi.md, perubahan-kontrak.md, postman.json
├── internal/
│   ├── http/
│   │   ├── handler/     # HTTP handler & routing ServeMux
│   │   └── middleware/  # Auth JWT, WajibPeran, CORS, Logger
│   ├── repository/      # Implementasi PostgreSQL (pgx/v5), transaksi & FOR UPDATE
│   └── service/         # Logika bisnis, validasi, & kode galat Kamus Data Bersama
├── Dockerfile           # Multi-stage build (golang:1.26-alpine -> alpine:3.20)
├── docker-compose.yml   # Layanan db, app, db_test (profile test), frontend (profile frontend)
├── openapi.yaml         # Kontrak OpenAPI 3.0.3 (v1 & v2)
└── .env.example         # Contoh konfigurasi environment
```

---

## Menjalankan Secara Lokal dengan Docker Compose

### 1. Siapkan Berkas `.env`
Salin `.env.example` menjadi `.env` (atau gunakan berkas `env/3-B.env` dari koordinator), lalu isi nilai yang wajib:

```powershell
Copy-Item .env.example .env
```

Pastikan variabel berikut terisi untuk Tim 3-B:
```env
TIM=3-B
COMPOSE_PROJECT_NAME=capstone-m3b
APP_PORT=8106
DB_PORT=5506
TEST_DB_PORT=5606
FE_PORT=3106
DB_BIND=127.0.0.1
DB_USER=capstone
DB_PASSWORD=<isi-password-aman>
DB_NAME=capstone_m3b
JWT_SECRET=<isi-secret-minimal-32-karakter>
CORS_ALLOWED_ORIGINS=http://localhost:3106
GO_VERSION=1.26
MAIN_PKG=./cmd/server
```

### 2. Bangun dan Jalankan Aplikasi + PostgreSQL
```powershell
docker compose up -d --build --wait
```
Skrip migrasi di `db/migrations/` (`001_skema.sql`, `002_constraint.sql`, `900_seed.sql`) akan otomatis dijalankan saat volume database pertama kali dibuat.

### 3. Perintah Operasional Lainnya
```powershell
# Cek status container & healthcheck
docker compose ps

# Lihat log aplikasi
docker compose logs -f app

# Cek endpoint kesehatan
curl http://localhost:8106/healthz

# Matikan layanan tanpa menghapus data
docker compose down

# Matikan layanan DAN reset ulang database (jalankan migrasi dari awal)
docker compose down -v
```

### 4. Profile Tambahan
- **Menjalankan frontend hasil build** (letakkan hasil build di `./frontend/dist`):
  ```powershell
  docker compose --profile frontend up -d frontend
  ```
- **Menjalankan database khusus tes integrasi & konkurensi** (berbasis `tmpfs` di memori):
  ```powershell
  docker compose --profile test up -d --wait db_test
  ```

---

## Menjalankan Pengujian

### 1. Unit Test & Kontrak OpenAPI (tanpa database)
```powershell
go test -v ./...
```

### 2. Tes Integrasi & Konkurensi PostgreSQL
Nyalakan `db_test` terlebih dahulu, lalu jalankan `go test` dengan `TEST_DATABASE_URL`:
```powershell
docker compose --profile test up -d --wait db_test
$env:TEST_DATABASE_URL="postgres://capstone:<DB_PASSWORD>@127.0.0.1:5606/capstone_m3b_test?sslmode=disable"
go test -v ./internal/repository/...
```

Pengujian konkurensi di `internal/repository/penugasan_concurrency_test.go` memverifikasi:
- Beberapa kelompok berebut 1 proyek secara paralel (`1` sukses, sisanya `409 KUOTA_HABIS`).
- 1 kelompok ditugaskan ke 2 proyek berbeda secara paralel (`1` sukses, `1` `409 KELOMPOK_SUDAH_DITUGASKAN`).
- 2 penugasan aktif berebut pindah ke 1 proyek tujuan secara paralel (`1` sukses, `1` `409 KUOTA_HABIS` dengan rollback bersih).

---

## Panduan Deploy ke Server (VPS)

1. Pastikan Docker dan Docker Compose v2 terpasang di server.
2. Clone repository dan letakkan berkas `.env` produksi di akar repo dengan `JWT_SECRET` serta `DB_PASSWORD` acak yang kuat dan `DB_BIND=127.0.0.1` agar PostgreSQL tidak terekspos ke publik.
3. Jalankan build dan start container:
   ```bash
   docker compose up -d --build --wait
   ```
4. Verifikasi aplikasi sehat melalui `curl -s http://127.0.0.1:8106/healthz`.
5. Untuk impor data CSV lewat CLI (opsional):
   ```bash
   go run ./cmd/impor --jenis pengguna --file data.csv
   ```

---

## Dokumentasi Terkait
- Kontrak API: [`openapi.yaml`](openapi.yaml)
- Panduan Integrasi & Contoh `curl`: [`docs/integrasi.md`](docs/integrasi.md)
- Catatan Perubahan Kontrak (T7 v2): [`docs/perubahan-kontrak.md`](docs/perubahan-kontrak.md)
- Koleksi Postman: [`docs/postman.json`](docs/postman.json)
- Log Penggunaan AI: [`AI-LOG.md`](AI-LOG.md)
