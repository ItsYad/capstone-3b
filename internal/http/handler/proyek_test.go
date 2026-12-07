package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	legacyrouter "github.com/getkin/kin-openapi/routers/legacy"

	capstone3b "github.com/ItsYad/capstone-3b"
	"github.com/ItsYad/capstone-3b/internal/http/middleware"
	"github.com/ItsYad/capstone-3b/internal/service"
)

type proyekTokenVerifier struct{}

func (p *proyekTokenVerifier) VerifikasiToken(tokenString string) (*service.KlaimPengguna, error) {
	switch tokenString {
	case "token-koor":
		return &service.KlaimPengguna{IDPengguna: 1, Identitas: "KOOR01", Peran: service.PeranKoordinator}, nil
	case "token-mitra1":
		return &service.KlaimPengguna{IDPengguna: 2, Identitas: "MTR-001", Peran: service.PeranMitra}, nil
	case "token-mitra2":
		return &service.KlaimPengguna{IDPengguna: 3, Identitas: "MTR-002", Peran: service.PeranMitra}, nil
	case "token-mhs":
		return &service.KlaimPengguna{IDPengguna: 4, Identitas: "5025231001", Peran: service.PeranMahasiswa}, nil
	case "token-dosen":
		return &service.KlaimPengguna{IDPengguna: 5, Identitas: "DSN01", Peran: service.PeranDosen}, nil
	default:
		return nil, &service.ErrorAPI{
			StatusHTTP: http.StatusUnauthorized,
			Kode:       service.KodeTidakTerautentikasi,
			Pesan:      "Token tidak valid",
		}
	}
}

type fakeProyekRepoHTTP struct {
	proyek         map[string]*service.ProyekRecord
	namaMitra      map[string]string
	penugasanAktif map[string]bool
	urutan         int
}

func newFakeProyekRepoHTTP() *fakeProyekRepoHTTP {
	return &fakeProyekRepoHTTP{
		proyek: map[string]*service.ProyekRecord{},
		namaMitra: map[string]string{
			"MTR-001": "PT Nusantara Digital",
			"MTR-002": "CV Karya Data",
		},
		penugasanAktif: map[string]bool{},
	}
}

func (f *fakeProyekRepoHTTP) BuatProyek(ctx context.Context, in service.InputBuatProyek) (*service.ProyekRecord, error) {
	f.urutan++
	kode := fmt.Sprintf("PRJ-%03d", f.urutan)
	rec := &service.ProyekRecord{
		KodeProyek:   kode,
		KodeMitra:    in.KodeMitra,
		NamaMitra:    f.namaMitra[in.KodeMitra],
		Judul:        in.Judul,
		Deskripsi:    in.Deskripsi,
		KebutuhanTim: in.KebutuhanTim,
		Teknologi:    append([]string{}, in.Teknologi...),
		Status:       service.StatusProyekDraf,
		DibuatPada:   in.DibuatPada,
	}
	f.proyek[kode] = rec
	salinan := *rec
	return &salinan, nil
}

func (f *fakeProyekRepoHTTP) CariProyekLengkapByKode(ctx context.Context, kodeProyek string) (*service.ProyekRecord, error) {
	rec, ok := f.proyek[kodeProyek]
	if !ok {
		return nil, nil
	}
	salinan := *rec
	salinan.Teknologi = append([]string{}, rec.Teknologi...)
	return &salinan, nil
}

func (f *fakeProyekRepoHTTP) UbahProyek(ctx context.Context, in service.InputUbahProyek) (*service.ProyekRecord, error) {
	rec := f.proyek[in.KodeProyek]
	rec.Judul = in.Judul
	rec.Deskripsi = in.Deskripsi
	rec.KebutuhanTim = in.KebutuhanTim
	rec.Teknologi = append([]string{}, in.Teknologi...)
	salinan := *rec
	return &salinan, nil
}

func (f *fakeProyekRepoHTTP) UbahStatusProyek(ctx context.Context, kodeProyek, statusBaru string, alasanPenolakan *string) (*service.ProyekRecord, error) {
	rec := f.proyek[kodeProyek]
	rec.Status = statusBaru
	rec.AlasanPenolakan = alasanPenolakan
	salinan := *rec
	return &salinan, nil
}

func (f *fakeProyekRepoHTTP) CekProyekPunyaPenugasanAktif(ctx context.Context, kodeProyek string) (bool, error) {
	return f.penugasanAktif[kodeProyek], nil
}

func (f *fakeProyekRepoHTTP) DaftarProyek(ctx context.Context, filter service.FilterKatalogProyek) ([]service.ProyekRecord, int, error) {
	hasil := make([]service.ProyekRecord, 0)
	for _, rec := range f.proyek {
		if len(filter.DaftarStatus) > 0 && !adaDiSlice(filter.DaftarStatus, rec.Status) {
			continue
		}
		if filter.KodeMitra != "" && rec.KodeMitra != filter.KodeMitra {
			continue
		}
		if len(filter.Teknologi) > 0 {
			cocokSemua := true
			for _, t := range filter.Teknologi {
				if !adaDiSlice(rec.Teknologi, t) {
					cocokSemua = false
					break
				}
			}
			if !cocokSemua {
				continue
			}
		}
		if filter.KataKunci != "" {
			q := strings.ToLower(filter.KataKunci)
			if !strings.Contains(strings.ToLower(rec.Judul), q) && !strings.Contains(strings.ToLower(rec.Deskripsi), q) {
				continue
			}
		}
		salinan := *rec
		salinan.Teknologi = append([]string{}, rec.Teknologi...)
		hasil = append(hasil, salinan)
	}

	sort.Slice(hasil, func(i, j int) bool {
		if filter.Urut == service.UrutProyekJudul {
			return strings.ToLower(hasil[i].Judul) < strings.ToLower(hasil[j].Judul)
		}
		if hasil[i].DibuatPada.Equal(hasil[j].DibuatPada) {
			return hasil[i].KodeProyek < hasil[j].KodeProyek
		}
		return hasil[i].DibuatPada.After(hasil[j].DibuatPada)
	})

	total := len(hasil)
	mulai := (filter.Halaman - 1) * filter.PerHalaman
	if mulai >= total {
		return []service.ProyekRecord{}, total, nil
	}
	akhir := mulai + filter.PerHalaman
	if akhir > total {
		akhir = total
	}
	return hasil[mulai:akhir], total, nil
}

func adaDiSlice(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func TestProyekHandler_AlurLengkapDanKontrakOpenAPI(t *testing.T) {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromData(capstone3b.OpenAPISpec)
	if err != nil {
		t.Fatalf("gagal memuat openapi.yaml: %v", err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatalf("openapi.yaml tidak valid: %v", err)
	}
	router, err := legacyrouter.NewRouter(doc)
	if err != nil {
		t.Fatalf("gagal membuat router OpenAPI: %v", err)
	}

	repo := newFakeProyekRepoHTTP()
	svc := service.NewProyekService(repo, func() time.Time {
		return time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	})
	h := NewProyekHandler(svc)

	mux := http.NewServeMux()
	h.DaftarkanRute(
		mux,
		middleware.Auth(&proyekTokenVerifier{}),
		middleware.WajibPeran(service.PeranMitra),
		middleware.WajibPeran(service.PeranKoordinator),
	)

	kirimDenganOpsi := func(method, path, token string, body any, cekRequest bool) *httptest.ResponseRecorder {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, "http://localhost:8106"+path, bytes.NewReader(buf.Bytes()))
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		// Validasi kesesuaian request & response terhadap kontrak openapi.yaml (T7)
		reqVal := httptest.NewRequest(method, "http://localhost:8106"+path, bytes.NewReader(buf.Bytes()))
		if body != nil {
			reqVal.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			reqVal.Header.Set("Authorization", "Bearer "+token)
		}
		route, pathParams, err := router.FindRoute(reqVal)
		if err != nil {
			t.Fatalf("rute tidak ditemukan di openapi.yaml untuk %s %s: %v", method, path, err)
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
		if cekRequest {
			if err := openapi3filter.ValidateRequest(context.Background(), reqInput); err != nil {
				t.Fatalf("request %s %s melanggar openapi.yaml: %v", method, path, err)
			}
		}
		resInput := &openapi3filter.ResponseValidationInput{
			RequestValidationInput: reqInput,
			Status:                 rec.Code,
			Header:                 rec.Header(),
			Body:                   io.NopCloser(bytes.NewReader(rec.Body.Bytes())),
		}
		if err := openapi3filter.ValidateResponse(context.Background(), resInput); err != nil {
			t.Fatalf("respons %s %s (status %d) melanggar openapi.yaml: %v\nbody: %s", method, path, rec.Code, err, rec.Body.String())
		}
		return rec
	}
	kirim := func(method, path, token string, body any) *httptest.ResponseRecorder {
		t.Helper()
		return kirimDenganOpsi(method, path, token, body, true)
	}

	// 1. Mahasiswa tidak boleh membuat proyek -> 403
	rec := kirim(http.MethodPost, "/api/v1/proyek", "token-mhs", map[string]any{
		"judul":     "Proyek Dilarang",
		"deskripsi": "Deskripsi minimal dua puluh karakter untuk proyek mahasiswa.",
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("mahasiswa buat proyek harus 403, dapat %d", rec.Code)
	}

	// 2. Mitra 1 membuat proyek draf -> 201
	rec = kirim(http.MethodPost, "/api/v1/proyek", "token-mitra1", map[string]any{
		"judul":         "Platform Logistik Mikro",
		"deskripsi":     "Membangun platform manajemen stok gudang mikro dengan API Go.",
		"kebutuhan_tim": "2 Backend, 1 Frontend",
		"teknologi":     []string{"Go", "PostgreSQL"},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("buat proyek harus 201, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. AC-1: Sebelum diterbitkan, katalog mahasiswa kosong dan detail 404
	rec = kirim(http.MethodGet, "/api/v1/proyek", "token-mhs", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("katalog mahasiswa harus 200, dapat %d", rec.Code)
	}
	var katAwal service.DaftarProyekV1
	_ = json.Unmarshal(rec.Body.Bytes(), &katAwal)
	if katAwal.Total != 0 {
		t.Fatalf("proyek draf tidak boleh muncul di katalog mahasiswa, dapat total=%d", katAwal.Total)
	}

	rec = kirim(http.MethodGet, "/api/v1/proyek/PRJ-001", "token-mhs", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("detail proyek draf untuk mahasiswa harus 404, dapat %d", rec.Code)
	}

	// 4. Mitra 2 tidak boleh mengubah proyek Mitra 1 -> 403
	rec = kirim(http.MethodPut, "/api/v1/proyek/PRJ-001", "token-mitra2", map[string]any{
		"judul":     "Diubah Mitra Lain",
		"deskripsi": "Deskripsi minimal dua puluh karakter oleh mitra lain.",
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("mitra lain ubah proyek harus 403, dapat %d", rec.Code)
	}

	// 5. Mitra 1 ubah & ajukan -> 200
	rec = kirim(http.MethodPut, "/api/v1/proyek/PRJ-001", "token-mitra1", map[string]any{
		"judul":         "Platform Logistik Terpadu",
		"deskripsi":     "Membangun platform manajemen stok gudang mikro dengan API Go dan React.",
		"kebutuhan_tim": "2 Backend, 1 Frontend",
		"teknologi":     []string{"go", "postgresql", "react"},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("ubah proyek harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	rec = kirim(http.MethodPost, "/api/v1/proyek/PRJ-001/ajukan", "token-mitra1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("ajukan proyek harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	// 6. Koordinator moderasi tolak lalu mitra ajukan ulang lalu koordinator terbitkan -> 200
	rec = kirim(http.MethodPost, "/api/v1/proyek/PRJ-001/moderasi", "token-koor", map[string]any{
		"keputusan":        "tolak",
		"alasan_penolakan": "Mohon lengkapi skenario integrasi kurir pada deskripsi.",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("moderasi tolak harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	rec = kirim(http.MethodPost, "/api/v1/proyek/PRJ-001/ajukan", "token-mitra1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("ajukan ulang harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	rec = kirim(http.MethodPost, "/api/v1/proyek/PRJ-001/moderasi", "token-koor", map[string]any{
		"keputusan": "terbitkan",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("moderasi terbitkan harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	// 7. AC-1 & AC-2: Mahasiswa cari & filter di v1 dan v2 -> muncul 1 proyek
	rec = kirim(http.MethodGet, "/api/v1/proyek?teknologi=go&teknologi=react&q=logistik&urut=judul&halaman=1&per_halaman=10", "token-mhs", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("katalog v1 harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}
	var katV1 service.DaftarProyekV1
	_ = json.Unmarshal(rec.Body.Bytes(), &katV1)
	if katV1.Total != 1 || katV1.Data[0].SisaKuota != 1 {
		t.Fatalf("katalog v1 harus mengembalikan 1 proyek dengan sisa_kuota 1, dapat: %+v", katV1)
	}

	rec = kirim(http.MethodGet, "/api/v2/proyek?teknologi=go&halaman=1&per_halaman=10", "token-dosen", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("katalog v2 harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}
	var katV2 service.DaftarProyekV2
	_ = json.Unmarshal(rec.Body.Bytes(), &katV2)
	if katV2.Total != 1 || !katV2.Data[0].Tersedia || katV2.Data[0].Mitra.KodeMitra != "MTR-001" {
		t.Fatalf("katalog v2 tidak sesuai: %+v", katV2)
	}

	rec = kirim(http.MethodGet, "/api/v1/proyek/PRJ-001", "token-mhs", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("detail proyek terbit untuk mahasiswa harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	// 8. Koordinator tutup proyek -> 200; tutup ulang -> 409 STATUS_TIDAK_VALID
	rec = kirim(http.MethodPost, "/api/v1/proyek/PRJ-001/tutup", "token-koor", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("tutup proyek harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}
	rec = kirim(http.MethodPost, "/api/v1/proyek/PRJ-001/tutup", "token-koor", nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("tutup proyek yang sudah ditutup harus 409, dapat %d", rec.Code)
	}

	// 9. Validasi parameter paginasi non-angka -> 422 (request sengaja invalid, respons divalidasi ke openapi.yaml)
	rec = kirimDenganOpsi(http.MethodGet, "/api/v1/proyek?halaman=abc", "token-mhs", nil, false)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("halaman non-angka harus 422, dapat %d", rec.Code)
	}
}
