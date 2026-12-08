package handler

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	legacyrouter "github.com/getkin/kin-openapi/routers/legacy"

	capstone3b "github.com/ItsYad/capstone-3b"
	"github.com/ItsYad/capstone-3b/internal/http/middleware"
	"github.com/ItsYad/capstone-3b/internal/service"
)

type fakeRekapRepoHTTP struct{}

func (f *fakeRekapRepoHTTP) DaftarKelompokBelumDitugaskan(ctx context.Context) ([]service.KelompokBelumDitugaskan, error) {
	dsn := "DSN02"
	return []service.KelompokBelumDitugaskan{
		{KodeKelompok: "CP-2026-1-03", NamaKelompok: "Tim Rajawali", Pembimbing: &dsn},
	}, nil
}

func (f *fakeRekapRepoHTTP) DaftarProyekTersedia(ctx context.Context) ([]service.ProyekTersedia, error) {
	return []service.ProyekTersedia{
		{KodeProyek: "PRJ-003", Judul: "Platform Katalog Logistik", KodeMitra: "MTR-001"},
	}, nil
}

func (f *fakeRekapRepoHTTP) DaftarPenugasanAktifUntukEkspor(ctx context.Context) ([]service.BarisEksporPenugasan, error) {
	return []service.BarisEksporPenugasan{
		{KodeKelompok: "CP-2026-1-01", KodeProyek: "PRJ-001"},
		{KodeKelompok: "CP-2026-1-02", KodeProyek: "PRJ-002"},
	}, nil
}

func TestRekapHandler_RekapDanEksporKontrakOpenAPI(t *testing.T) {
	openapi3filter.RegisterBodyDecoder("text/csv", func(body io.Reader, header http.Header, schema *openapi3.SchemaRef, encFn openapi3filter.EncodingFn) (any, error) {
		b, err := io.ReadAll(body)
		if err != nil {
			return nil, err
		}
		return string(b), nil
	})

	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromData(capstone3b.OpenAPISpec)
	if err != nil {
		t.Fatalf("gagal memuat openapi.yaml: %v", err)
	}
	router, err := legacyrouter.NewRouter(doc)
	if err != nil {
		t.Fatalf("gagal membuat router OpenAPI: %v", err)
	}

	svc := service.NewRekapService(&fakeRekapRepoHTTP{})
	h := NewRekapHandler(svc)

	mux := http.NewServeMux()
	h.DaftarkanRute(mux, middleware.Auth(&proyekTokenVerifier{}), middleware.WajibPeran(service.PeranKoordinator))

	kirim := func(path, token string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "http://localhost:8106"+path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		reqVal := httptest.NewRequest(http.MethodGet, "http://localhost:8106"+path, nil)
		if token != "" {
			reqVal.Header.Set("Authorization", "Bearer "+token)
		}
		route, pathParams, err := router.FindRoute(reqVal)
		if err != nil {
			t.Fatalf("rute %s tidak ada di openapi.yaml: %v", path, err)
		}
		reqInput := &openapi3filter.RequestValidationInput{
			Request:    reqVal,
			PathParams: pathParams,
			Route:      route,
			Options: &openapi3filter.Options{
				AuthenticationFunc: func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
					return nil
				},
			},
		}
		if err := openapi3filter.ValidateRequest(context.Background(), reqInput); err != nil {
			t.Fatalf("request %s melanggar openapi.yaml: %v", path, err)
		}
		resInput := &openapi3filter.ResponseValidationInput{
			RequestValidationInput: reqInput,
			Status:                 rec.Code,
			Header:                 rec.Header(),
			Body:                   io.NopCloser(bytes.NewReader(rec.Body.Bytes())),
		}
		if err := openapi3filter.ValidateResponse(context.Background(), resInput); err != nil {
			t.Fatalf("respons %s (status %d) melanggar openapi.yaml: %v\nbody: %s", path, rec.Code, err, rec.Body.String())
		}
		return rec
	}

	// 1. Tanpa token -> 401; non-koordinator -> 403
	if rec := kirim("/api/v1/rekap", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa token harus 401, dapat %d", rec.Code)
	}
	if rec := kirim("/api/v1/rekap", "token-mitra1"); rec.Code != http.StatusForbidden {
		t.Fatalf("mitra akses rekap harus 403, dapat %d", rec.Code)
	}
	if rec := kirim("/api/v1/penugasan/ekspor", "token-mhs"); rec.Code != http.StatusForbidden {
		t.Fatalf("mahasiswa ekspor CSV harus 403, dapat %d", rec.Code)
	}

	// 2. Koordinator ambil rekap -> 200
	rec := kirim("/api/v1/rekap", "token-koor")
	if rec.Code != http.StatusOK {
		t.Fatalf("rekap koordinator harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}
	var rekap service.RekapResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &rekap); err != nil {
		t.Fatalf("gagal decode rekap: %v", err)
	}
	if len(rekap.KelompokBelumDitugaskan) != 1 || len(rekap.ProyekTersedia) != 1 {
		t.Fatalf("isi rekap tidak sesuai: %+v", rekap)
	}

	// 3. Koordinator ekspor CSV -> 200 text/csv (AC-10)
	rec = kirim("/api/v1/penugasan/ekspor", "token-koor")
	if rec.Code != http.StatusOK {
		t.Fatalf("ekspor CSV harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("Content-Type harus text/csv, dapat: %s", rec.Header().Get("Content-Type"))
	}
	rows, err := csv.NewReader(bytes.NewReader(rec.Body.Bytes())).ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatalf("isi CSV tidak valid: err=%v, rows=%v", err, rows)
	}
}
