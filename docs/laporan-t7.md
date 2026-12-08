# Laporan Tantangan SE — Jalur T7: Kontrak API dan Dokumentasi (Tim 3-B)

- **Modul**: 3 — Katalog Proyek Mitra dan Penugasan Kelompok
- **Jalur Tantangan**: T7 Kontrak API dan Dokumentasi
- **Penanggung Jawab**: Ziyad Raziq Lahitidra Afey (Ketua / Backend 1)

---

## 1. Bukti Terukur Sesuai Rencana Bagian F Proposal

| Sasaran T7 | Cara Pembuktian | Hasil & Bukti di Repositori |
|---|---|---|
| `openapi.yaml` ditulis lebih dulu dan selalu sesuai dengan endpoint yang berjalan | Validasi struktur OpenAPI 3.0.3 dan kelengkapan seluruh 24 endpoint E3 menggunakan `kin-openapi`, serta validasi respons HTTP handler terhadap kontrak | **100% endpoint (24/24)** tercakup dan valid; `TestKontrakOpenAPI`, `TestKontrakT7_SystemAuthImporMassalDanPeran`, `TestProyekHandler_AlurLengkapDanKontrakOpenAPI`, dan `TestRekapHandler_RekapDanEksporKontrakOpenAPI` lulus dengan **0 ketidakcocokan** |
| Paginasi, penyaringan, dan format error sama persis dengan Kamus Data Bersama | Tes tabel memeriksa bentuk `{ data, halaman, per_halaman, total }`, parameter filter/paginasi, serta seluruh pasangan status dan kode galat pada E3 & E6 | `TestTabelGalatE3DanFormatKamusData` memverifikasi 12 kasus status & kode (`400`, `401`, `403`, `404`, `409` x5, `422`, `429`) + `503` `/healthz` dengan **0 penyimpangan dari kamus** |
| Otorisasi per peran lengkap | Tes tabel HTTP memeriksa seluruh matriks peran & endpoint E5 (`24 endpoint x 4 peran`) serta kasus kepemilikan lintas mitra dan visibilitas proyek draf | `TestMatriksOtorisasiE5_24EndpointX4Peran` (**96 sel matriks** + uji kepemilikan mitra/mahasiswa) **lulus 100%** |
| Perubahan *breaking* dilayani lewat `/api/v2` tanpa merusak `/api/v1` | `GET /api/v2/proyek` mengganti `sisa_kuota` (`0`/`1`) dengan `tersedia` (`boolean`) dan `mitra` string menjadi `{ kode_mitra, nama }`; respons v1 diuji terhadap snapshot | `TestSnapshotV1DanKompatibilitasV2_T7` membuktikan respons JSON `/api/v1/proyek` **identik dengan snapshot** sementara `/api/v2/proyek` lolos kontrak v2 |
| Panduan integrasi cukup bagi pihak luar & frontend | Panduan lengkap contoh `curl` 24 endpoint, tabel kode error, catatan perubahan kontrak, dan koleksi Postman siap jalan via Newman | Tersedia di `docs/integrasi.md`, `docs/perubahan-kontrak.md`, dan `docs/postman.json` (mencakup 3 alur inti: ajukan proyek, moderasi, tugaskan & umumkan) |

---

## 2. Daftar Berkas Bukti
- Kontrak & embed: `openapi.yaml`, `spec.go`, `spec_test.go`
- Tes kontrak, matriks E5, tabel galat, & snapshot v1/v2: `internal/http/handler/kontrak_t7_test.go`, `internal/http/handler/t7_lengkap_test.go`, `internal/http/handler/proyek_test.go`, `internal/http/handler/rekap_test.go`
- Dokumentasi integrasi & changelog: `docs/integrasi.md`, `docs/perubahan-kontrak.md`, `docs/postman.json`, `CHANGELOG-API.md`
