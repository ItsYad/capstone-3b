package capstone3b

import (
	"context"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// TestKontrakOpenAPI memastikan file openapi.yaml valid dan berisi semua endpoint E3.
func TestKontrakOpenAPI(t *testing.T) {
	if len(OpenAPISpec) == 0 {
		t.Fatal("file openapi.yaml masih kosong")
	}

	// Muat dan cek validitas format OpenAPI 3.0
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromData(OpenAPISpec)
	if err != nil {
		t.Fatalf("gagal membaca openapi.yaml: %v", err)
	}

	err = doc.Validate(context.Background())
	if err != nil {
		t.Fatalf("isi openapi.yaml tidak valid: %v", err)
	}

	// Daftar 24 endpoint wajib dari tabel E3 di proposal
	daftarEndpoint := []struct {
		metode string
		jalur  string
	}{
		{"POST", "/api/v1/auth/login"},
		{"GET", "/healthz"},
		{"GET", "/openapi.yaml"},
		{"POST", "/api/v1/impor/pengguna"},
		{"POST", "/api/v1/impor/mitra"},
		{"POST", "/api/v1/impor/kelompok"},
		{"POST", "/api/v1/impor/anggota"},
		{"POST", "/api/v1/proyek"},
		{"GET", "/api/v1/proyek"},
		{"GET", "/api/v1/proyek/{kode_proyek}"},
		{"PUT", "/api/v1/proyek/{kode_proyek}"},
		{"POST", "/api/v1/proyek/{kode_proyek}/ajukan"},
		{"POST", "/api/v1/proyek/{kode_proyek}/moderasi"},
		{"POST", "/api/v1/proyek/{kode_proyek}/tutup"},
		{"GET", "/api/v2/proyek"},
		{"GET", "/api/v1/rekap"},
		{"POST", "/api/v1/penugasan"},
		{"GET", "/api/v1/penugasan"},
		{"POST", "/api/v1/penugasan/massal"},
		{"POST", "/api/v1/penugasan/{id_penugasan}/pindah"},
		{"POST", "/api/v1/penugasan/{id_penugasan}/batal"},
		{"POST", "/api/v1/penugasan/umumkan"},
		{"GET", "/api/v1/penugasan/riwayat"},
		{"GET", "/api/v1/penugasan/ekspor"},
	}

	for _, ep := range daftarEndpoint {
		item := doc.Paths.Find(ep.jalur)
		if item == nil {
			t.Errorf("endpoint belum ada di openapi.yaml: %s %s", ep.metode, ep.jalur)
			continue
		}
		if item.GetOperation(ep.metode) == nil {
			t.Errorf("metode %s belum ada untuk jalur %s", ep.metode, ep.jalur)
		}
	}
}
