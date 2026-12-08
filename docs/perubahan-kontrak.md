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
| 2026-11-24 | (belum) | `openapi.yaml` di akar repo masih kosong; frontend memakai draf E3 (`frontend/openapi.draft.yaml`, v0.1.0-draf) | Tipe dibangkitkan dari draf |

## Usulan dari frontend

### U1. Service `frontend` di `docker-compose.yml` (untuk Ziyad)

Temuan: `docker-compose.yml` di repo terpotong di baris 54 (berhenti di tengah komentar `environment` service `app`). Tidak ada `ports`, `healthcheck`, `volumes`, atau service `frontend`. Mohon dilengkapi dari templat koordinator, lalu tambahkan service berikut (profil `frontend`, sesuai komentar di kepala berkas):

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
