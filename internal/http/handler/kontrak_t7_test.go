package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	legacyrouter "github.com/getkin/kin-openapi/routers/legacy"
	"golang.org/x/crypto/bcrypt"

	capstone3b "github.com/ItsYad/capstone-3b"
	"github.com/ItsYad/capstone-3b/internal/http/middleware"
	"github.com/ItsYad/capstone-3b/internal/service"
)

type stubPingerT7 struct {
	err error
}

func (s stubPingerT7) PingContext(ctx context.Context) error {
	return s.err
}

type fakeRepoT7 struct {
	pengguna      map[string]service.Pengguna
	mitra         map[string]service.DataMitraImpor
	kelompok      map[string]service.DataKelompokImpor
	anggota       map[string]service.DataAnggotaImpor
	proyekMassal  map[string]service.InfoProyekMassal
	penugasanData []service.PenugasanItem
}

func baruFakeRepoT7(t *testing.T) *fakeRepoT7 {
	t.Helper()
	hash, _ := bcrypt.GenerateFromPassword([]byte("rahasia123"), bcrypt.MinCost)
	return &fakeRepoT7{
		pengguna: map[string]service.Pengguna{
			"KOOR01": {
				IDPengguna:    1,
				Identitas:     "KOOR01",
				Nama:          "Koordinator Capstone",
				Email:         "koor@if.its.test",
				Peran:         service.PeranKoordinator,
				KataSandiHash: string(hash),
			},
			"MTR-001": {
				IDPengguna:    2,
				Identitas:     "MTR-001",
				Nama:          "Bank Arta",
				Email:         "mitra@arta.test",
				Peran:         service.PeranMitra,
				KataSandiHash: string(hash),
			},
			"5025239233": {
				IDPengguna:    3,
				Identitas:     "5025239233",
				Nama:          "Fitri Firmansyah",
				Email:         "fitri@student.its.test",
				Peran:         service.PeranMahasiswa,
				KataSandiHash: string(hash),
			},
		},
		mitra:    map[string]service.DataMitraImpor{},
		kelompok: map[string]service.DataKelompokImpor{"CP-2026-1-01": {KodeKelompok: "CP-2026-1-01", NamaKelompok: "Tim 01"}},
		anggota:  map[string]service.DataAnggotaImpor{},
		proyekMassal: map[string]service.InfoProyekMassal{
			"PRJ-2026-1-001": {KodeProyek: "PRJ-2026-1-001", Status: service.StatusProyekTerbit},
		},
		penugasanData: []service.PenugasanItem{},
	}
}

func (f *fakeRepoT7) CariPenggunaByIdentitas(ctx context.Context, identitas string) (*service.Pengguna, error) {
	p, ok := f.pengguna[identitas]
	if !ok {
		return nil, nil
	}
	return &p, nil
}

func (f *fakeRepoT7) SimpanPengguna(ctx context.Context, p service.Pengguna) error {
	f.pengguna[p.Identitas] = p
	return nil
}

func (f *fakeRepoT7) SimpanMitra(ctx context.Context, m service.DataMitraImpor) error {
	f.mitra[m.KodeMitra] = m
	return nil
}

func (f *fakeRepoT7) SimpanKelompok(ctx context.Context, k service.DataKelompokImpor) error {
	f.kelompok[k.KodeKelompok] = k
	return nil
}

func (f *fakeRepoT7) CekKelompokAda(ctx context.Context, kode string) (bool, error) {
	_, ok := f.kelompok[kode]
	return ok, nil
}

func (f *fakeRepoT7) SimpanAnggotaKelompok(ctx context.Context, a service.DataAnggotaImpor) error {
	f.anggota[a.KodeKelompok+"|"+a.NRP] = a
	return nil
}

func (f *fakeRepoT7) JalankanTransaksiMassal(ctx context.Context, fn func(tx service.MassalTxRepository) error) error {
	return fn(f)
}

func (f *fakeRepoT7) KunciProyekBerurutan(ctx context.Context, daftar []string) (map[string]service.InfoProyekMassal, error) {
	res := map[string]service.InfoProyekMassal{}
	for _, k := range daftar {
		if info, ok := f.proyekMassal[k]; ok {
			res[k] = info
		}
	}
	return res, nil
}

func (f *fakeRepoT7) AmbilInfoKelompok(ctx context.Context, daftar []string) (map[string]service.InfoKelompokMassal, error) {
	res := map[string]service.InfoKelompokMassal{}
	for _, k := range daftar {
		if _, ok := f.kelompok[k]; ok {
			res[k] = service.InfoKelompokMassal{KodeKelompok: k, SudahDitugaskan: false}
		}
	}
	return res, nil
}

func (f *fakeRepoT7) SimpanPenugasanMassal(ctx context.Context, baris []service.BarisPenugasanMassal, idKoor int64, waktu time.Time) ([]service.PenugasanItem, error) {
	angkatan := int16(2023)
	peranTim := "BE"
	out := make([]service.PenugasanItem, 0, len(baris))
	for i, b := range baris {
		item := service.PenugasanItem{
			IDPenugasan:  int64(i + 1),
			KodeKelompok: b.KodeKelompok,
			NamaKelompok: "Tim 01",
			KodeProyek:   b.KodeProyek,
			JudulProyek:  "Dasbor Monitoring",
			Status:       service.StatusPenugasanDiumumkan,
			DibuatPada:   waktu,
			Anggota: []service.AnggotaPenugasan{
				{NRP: "5025239233", Nama: "Fitri Firmansyah", Angkatan: &angkatan, PeranTim: &peranTim},
			},
		}
		f.penugasanData = append(f.penugasanData, item)
		out = append(out, item)
	}
	return out, nil
}

func (f *fakeRepoT7) AmbilPenugasanUntukPeran(ctx context.Context, filter service.FilterPenugasan) ([]service.PenugasanItem, int, error) {
	return f.penugasanData, len(f.penugasanData), nil
}

func TestKontrakT7_SystemAuthImporMassalDanPeran(t *testing.T) {
	openapi3filter.RegisterBodyDecoder("application/yaml", func(body io.Reader, header http.Header, schema *openapi3.SchemaRef, encFn openapi3filter.EncodingFn) (any, error) {
		b, err := io.ReadAll(body)
		if err != nil {
			return nil, err
		}
		return string(b), nil
	})
	openapi3filter.RegisterBodyDecoder("multipart/form-data", func(body io.Reader, header http.Header, schema *openapi3.SchemaRef, encFn openapi3filter.EncodingFn) (any, error) {
		return map[string]any{}, nil
	})

	doc, err := openapi3.NewLoader().LoadFromData(capstone3b.OpenAPISpec)
	if err != nil {
		t.Fatalf("gagal memuat openapi.yaml: %v", err)
	}
	router, err := legacyrouter.NewRouter(doc)
	if err != nil {
		t.Fatalf("gagal membuat router OpenAPI: %v", err)
	}

	repo := baruFakeRepoT7(t)
	nowFn := func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }
	authSvc, _ := service.NewAuthService(repo, "kunci-rahasia-tim-3b-minimal-32-karakter", nowFn)
	imporSvc := service.NewImporService(repo)
	massalSvc := service.NewMassalService(repo, nowFn)
	peranSvc := service.NewPenugasanPeranService(repo)

	authMW := middleware.Auth(authSvc)
	wajibKoor := middleware.WajibPeran(service.PeranKoordinator)

	mux := http.NewServeMux()
	NewSystemHandler(stubPingerT7{}, nowFn).DaftarkanRute(mux)
	NewAuthHandler(authSvc).DaftarkanRute(mux)
	NewImporHandler(imporSvc).DaftarkanRute(mux, authMW, wajibKoor)
	NewMassalPeranHandler(massalSvc, peranSvc).DaftarkanRute(mux, authMW, wajibKoor)

	validasiRespons := func(req *http.Request, rec *httptest.ResponseRecorder) {
		t.Helper()
		route, pathParams, err := router.FindRoute(req)
		if err != nil {
			t.Fatalf("rute %s %s tidak ada di openapi.yaml: %v", req.Method, req.URL.Path, err)
		}
		reqInput := &openapi3filter.RequestValidationInput{
			Request:    req,
			PathParams: pathParams,
			Route:      route,
			Options: &openapi3filter.Options{
				AuthenticationFunc: func(ctx context.Context, input *openapi3filter.AuthenticationInput) error { return nil },
			},
		}
		resInput := &openapi3filter.ResponseValidationInput{
			RequestValidationInput: reqInput,
			Status:                 rec.Code,
			Header:                 rec.Header(),
			Body:                   io.NopCloser(bytes.NewReader(rec.Body.Bytes())),
		}
		if err := openapi3filter.ValidateResponse(context.Background(), resInput); err != nil {
			t.Fatalf("respons %s %s (%d) melanggar openapi.yaml: %v\nbody: %s", req.Method, req.URL.Path, rec.Code, err, rec.Body.String())
		}
	}

	// 1. GET /healthz (200) dan /openapi.yaml (200)
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8106/healthz", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/healthz harus 200, dapat %d", rec.Code)
	}
	validasiRespons(req, rec)

	// DB down -> 503 sesuai openapi.yaml
	muxDown := http.NewServeMux()
	NewSystemHandler(stubPingerT7{err: errors.New("putus")}, nowFn).DaftarkanRute(muxDown)
	recDown := httptest.NewRecorder()
	muxDown.ServeHTTP(recDown, httptest.NewRequest(http.MethodGet, "http://localhost:8106/healthz", nil))
	if recDown.Code != http.StatusServiceUnavailable {
		t.Fatalf("/healthz putus harus 503, dapat %d", recDown.Code)
	}
	validasiRespons(httptest.NewRequest(http.MethodGet, "http://localhost:8106/healthz", nil), recDown)

	// 2. POST /api/v1/auth/login -> 200 untuk koordinator & mitra, 401 jika salah
	loginReqBody := `{"identitas":"KOOR01","kata_sandi":"rahasia123"}`
	reqLogin := httptest.NewRequest(http.MethodPost, "http://localhost:8106/api/v1/auth/login", strings.NewReader(loginReqBody))
	reqLogin.Header.Set("Content-Type", "application/json")
	recLogin := httptest.NewRecorder()
	mux.ServeHTTP(recLogin, reqLogin)
	if recLogin.Code != http.StatusOK {
		t.Fatalf("login koordinator harus 200, dapat %d (%s)", recLogin.Code, recLogin.Body.String())
	}
	validasiRespons(reqLogin, recLogin)
	var hasilKoor service.HasilLogin
	_ = json.Unmarshal(recLogin.Body.Bytes(), &hasilKoor)

	reqMitra := httptest.NewRequest(http.MethodPost, "http://localhost:8106/api/v1/auth/login", strings.NewReader(`{"identitas":"MTR-001","kata_sandi":"rahasia123"}`))
	reqMitra.Header.Set("Content-Type", "application/json")
	recMitra := httptest.NewRecorder()
	mux.ServeHTTP(recMitra, reqMitra)
	var hasilMitra service.HasilLogin
	_ = json.Unmarshal(recMitra.Body.Bytes(), &hasilMitra)

	// 3. Upload CSV impor mitra & penugasan massal lewat multipart/form-data
	kirimMultipart := func(path, token, csvIsi string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		part, _ := mw.CreateFormFile("file", "data.csv")
		_, _ = part.Write([]byte(csvIsi))
		_ = mw.Close()

		reqCSV := httptest.NewRequest(http.MethodPost, "http://localhost:8106"+path, &buf)
		reqCSV.Header.Set("Content-Type", mw.FormDataContentType())
		if token != "" {
			reqCSV.Header.Set("Authorization", "Bearer "+token)
		}
		recCSV := httptest.NewRecorder()
		mux.ServeHTTP(recCSV, reqCSV)
		validasiRespons(reqCSV, recCSV)
		return recCSV
	}

	// Mahasiswa akses impor -> 403 DILARANG
	reqMhs := httptest.NewRequest(http.MethodPost, "http://localhost:8106/api/v1/auth/login", strings.NewReader(`{"identitas":"5025239233","kata_sandi":"rahasia123"}`))
	reqMhs.Header.Set("Content-Type", "application/json")
	recMhs := httptest.NewRecorder()
	mux.ServeHTTP(recMhs, reqMhs)
	var hasilMhs service.HasilLogin
	_ = json.Unmarshal(recMhs.Body.Bytes(), &hasilMhs)

	if r := kirimMultipart("/api/v1/impor/mitra", hasilMhs.Token, "kode_mitra,nama,kontak_email\n"); r.Code != http.StatusForbidden {
		t.Fatalf("mahasiswa impor harus 403, dapat %d", r.Code)
	}
	if r := kirimMultipart("/api/v1/impor/mitra", hasilKoor.Token, "kode_mitra,nama,kontak_email\nMTR-002,Perpus,perpus@its.test\n"); r.Code != http.StatusOK {
		t.Fatalf("koordinator impor mitra harus 200, dapat %d (%s)", r.Code, r.Body.String())
	}
	if r := kirimMultipart("/api/v1/penugasan/massal", hasilKoor.Token, "kode_kelompok,kode_proyek\nCP-2026-1-01,PRJ-2026-1-001\n"); r.Code != http.StatusCreated {
		t.Fatalf("koordinator penugasan massal harus 201, dapat %d (%s)", r.Code, r.Body.String())
	}

	// 4. GET /api/v1/penugasan untuk mitra: kontrak valid dan NRP tidak bocor
	reqGetMitra := httptest.NewRequest(http.MethodGet, "http://localhost:8106/api/v1/penugasan", nil)
	reqGetMitra.Header.Set("Authorization", "Bearer "+hasilMitra.Token)
	recGetMitra := httptest.NewRecorder()
	mux.ServeHTTP(recGetMitra, reqGetMitra)
	if recGetMitra.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/penugasan mitra harus 200, dapat %d", recGetMitra.Code)
	}
	validasiRespons(reqGetMitra, recGetMitra)
	if strings.Contains(recGetMitra.Body.String(), "5025239233") {
		t.Fatalf("NRP tidak boleh muncul di respons mitra: %s", recGetMitra.Body.String())
	}
}
