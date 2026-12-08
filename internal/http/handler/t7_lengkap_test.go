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

type serverUjiT7 struct {
	mux       *http.ServeMux
	router    *legacyrouter.Router
	authSvc   *service.AuthService
	proyek    *fakeProyekRepoHTTP
	penugasan *fakeRepoHTTP
	t7Repo    *fakeRepoT7
	tokenKoor string
	tokenMtr1 string
	tokenMtr2 string
	tokenDsn  string
	tokenMhs  string
}

func baruServerUjiT7(t *testing.T, dbSehat bool) *serverUjiT7 {
	t.Helper()

	openapi3filter.RegisterBodyDecoder("application/yaml", func(body io.Reader, header http.Header, schema *openapi3.SchemaRef, encFn openapi3filter.EncodingFn) (any, error) {
		b, err := io.ReadAll(body)
		if err != nil {
			return nil, err
		}
		return string(b), nil
	})
	openapi3filter.RegisterBodyDecoder("text/csv", func(body io.Reader, header http.Header, schema *openapi3.SchemaRef, encFn openapi3filter.EncodingFn) (any, error) {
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

	nowFn := func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }
	hash, _ := bcrypt.GenerateFromPassword([]byte("rahasia123"), bcrypt.MinCost)

	t7Repo := baruFakeRepoT7(t)
	t7Repo.pengguna["MTR-002"] = service.Pengguna{
		IDPengguna: 4, Identitas: "MTR-002", Nama: "CV Karya Data", Email: "mtr2@data.test", Peran: service.PeranMitra, KataSandiHash: string(hash),
	}
	t7Repo.pengguna["RWS"] = service.Pengguna{
		IDPengguna: 5, Identitas: "RWS", Nama: "Dr. Ratna", Email: "rws@if.its.test", Peran: service.PeranDosen, KataSandiHash: string(hash),
	}

	proyekRepo := newFakeProyekRepoHTTP()
	penugasanRepo := newFakeRepoHTTP()
	rekapRepo := &fakeRekapRepoHTTP{}

	authSvc, _ := service.NewAuthService(t7Repo, "kunci-rahasia-tim-3b-minimal-32-karakter", nowFn)
	imporSvc := service.NewImporService(t7Repo)
	proyekSvc := service.NewProyekService(proyekRepo, nowFn)
	rekapSvc := service.NewRekapService(rekapRepo)
	penugasanSvc := service.NewPenugasanService(penugasanRepo, nowFn)
	massalSvc := service.NewMassalService(t7Repo, nowFn)
	peranSvc := service.NewPenugasanPeranService(t7Repo)

	authMW := middleware.Auth(authSvc)
	wajibMitra := middleware.WajibPeran(service.PeranMitra)
	wajibKoor := middleware.WajibPeran(service.PeranKoordinator)

	var pinger DBPinger = stubPingerT7{}
	if !dbSehat {
		pinger = stubPingerT7{err: errors.New("koneksi database terputus")}
	}

	mux := http.NewServeMux()
	NewSystemHandler(pinger, nowFn).DaftarkanRute(mux)
	NewAuthHandler(authSvc).DaftarkanRute(mux)
	NewImporHandler(imporSvc).DaftarkanRute(mux, authMW, wajibKoor)
	NewProyekHandler(proyekSvc).DaftarkanRute(mux, authMW, wajibMitra, wajibKoor)
	NewRekapHandler(rekapSvc).DaftarkanRute(mux, authMW, wajibKoor)
	NewPenugasanHandler(penugasanSvc).DaftarkanRute(mux, authMW, wajibKoor)
	NewMassalPeranHandler(massalSvc, peranSvc).DaftarkanRute(mux, authMW, wajibKoor)

	login := func(id string) string {
		res, err := authSvc.Login(context.Background(), id, "rahasia123")
		if err != nil {
			t.Fatalf("login %s gagal: %v", id, err)
		}
		return res.Token
	}

	return &serverUjiT7{
		mux:       mux,
		router:    router.(*legacyrouter.Router),
		authSvc:   authSvc,
		proyek:    proyekRepo,
		penugasan: penugasanRepo,
		t7Repo:    t7Repo,
		tokenKoor: login("KOOR01"),
		tokenMtr1: login("MTR-001"),
		tokenMtr2: login("MTR-002"),
		tokenDsn:  login("RWS"),
		tokenMhs:  login("5025239233"),
	}
}

func (s *serverUjiT7) kirim(t *testing.T, method, path, token, contentType string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "http://localhost:8106"+path, bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	s.mux.ServeHTTP(rec, req)

	reqVal := httptest.NewRequest(method, "http://localhost:8106"+path, bytes.NewReader(body))
	if contentType != "" {
		reqVal.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		reqVal.Header.Set("Authorization", "Bearer "+token)
	}
	route, pathParams, err := s.router.FindRoute(reqVal)
	if err != nil {
		t.Fatalf("rute %s %s tidak ada di openapi.yaml: %v", method, path, err)
	}
	reqInput := &openapi3filter.RequestValidationInput{
		Request:    reqVal,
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
		t.Fatalf("respons %s %s (%d) melanggar openapi.yaml: %v\nbody: %s", method, path, rec.Code, err, rec.Body.String())
	}
	return rec
}

func buatBodyMultipartCSV(isi string) (string, []byte) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, _ := mw.CreateFormFile("file", "uji.csv")
	_, _ = part.Write([]byte(isi))
	_ = mw.Close()
	return mw.FormDataContentType(), buf.Bytes()
}

// TestMatriksOtorisasiE5_24EndpointX4Peran menguji seluruh 24 endpoint x 4 peran sesuai matriks E5 & E9.
func TestMatriksOtorisasiE5_24EndpointX4Peran(t *testing.T) {
	s := baruServerUjiT7(t, true)
	waktu := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)

	// Siapkan data awal untuk rute yang memakai path parameter.
	s.proyek.proyek["PRJ-2026-1-001"] = &service.ProyekRecord{
		KodeProyek: "PRJ-2026-1-001", KodeMitra: "MTR-001", NamaMitra: "PT Nusantara Digital",
		Judul: "Proyek Draf Mitra 1", Deskripsi: "Deskripsi proyek draf minimal dua puluh karakter.",
		Teknologi: []string{"go"}, Status: service.StatusProyekDraf, DibuatPada: waktu,
	}
	s.proyek.proyek["PRJ-2026-1-002"] = &service.ProyekRecord{
		KodeProyek: "PRJ-2026-1-002", KodeMitra: "MTR-001", NamaMitra: "PT Nusantara Digital",
		Judul: "Proyek Diajukan Mitra 1", Deskripsi: "Deskripsi proyek diajukan minimal dua puluh karakter.",
		Teknologi: []string{"go"}, Status: service.StatusProyekDiajukan, DibuatPada: waktu,
	}
	s.proyek.proyek["PRJ-2026-1-003"] = &service.ProyekRecord{
		KodeProyek: "PRJ-2026-1-003", KodeMitra: "MTR-001", NamaMitra: "PT Nusantara Digital",
		Judul: "Proyek Terbit Mitra 1", Deskripsi: "Deskripsi proyek terbit minimal dua puluh karakter.",
		Teknologi: []string{"go"}, Status: service.StatusProyekTerbit, DibuatPada: waktu,
	}
	s.penugasan.penugasan[1] = &service.PenugasanItem{
		IDPenugasan: 1, KodeKelompok: "CP-2026-1-01", NamaKelompok: "Tim Garuda",
		KodeProyek: "PRJ-001", JudulProyek: "Proyek A", Status: service.StatusPenugasanDraf, DibuatPada: waktu,
		Anggota: []service.AnggotaPenugasan{},
	}

	type kasusEndpoint struct {
		nama   string
		method string
		path   string
		ct     string
		body   []byte
		boleh  map[string]bool // peran -> boleh akses (tidak 401/403)
	}

	ctCSV, bodyPengguna := buatBodyMultipartCSV("identitas,nama,email,peran\n")
	_, bodyMitra := buatBodyMultipartCSV("kode_mitra,nama,kontak_email\n")
	_, bodyKel := buatBodyMultipartCSV("kode_kelompok,nama,pembimbing\n")
	_, bodyAnggota := buatBodyMultipartCSV("kode_kelompok,nrp,nama\n")
	_, bodyMassal := buatBodyMultipartCSV("kode_kelompok,kode_proyek\n")

	semuaEndpoint := []kasusEndpoint{
		{"login", http.MethodPost, "/api/v1/auth/login", "application/json", []byte(`{"identitas":"KOOR01","kata_sandi":"rahasia123"}`), map[string]bool{"mahasiswa": true, "dosen": true, "mitra": true, "koordinator": true}},
		{"healthz", http.MethodGet, "/healthz", "", nil, map[string]bool{"mahasiswa": true, "dosen": true, "mitra": true, "koordinator": true}},
		{"openapi", http.MethodGet, "/openapi.yaml", "", nil, map[string]bool{"mahasiswa": true, "dosen": true, "mitra": true, "koordinator": true}},
		{"impor_pengguna", http.MethodPost, "/api/v1/impor/pengguna", ctCSV, bodyPengguna, map[string]bool{"koordinator": true}},
		{"impor_mitra", http.MethodPost, "/api/v1/impor/mitra", ctCSV, bodyMitra, map[string]bool{"koordinator": true}},
		{"impor_kelompok", http.MethodPost, "/api/v1/impor/kelompok", ctCSV, bodyKel, map[string]bool{"koordinator": true}},
		{"impor_anggota", http.MethodPost, "/api/v1/impor/anggota", ctCSV, bodyAnggota, map[string]bool{"koordinator": true}},
		{"proyek_buat", http.MethodPost, "/api/v1/proyek", "application/json", []byte(`{"judul":"Judul Proyek Uji","deskripsi":"Deskripsi proyek minimal dua puluh karakter."}`), map[string]bool{"mitra": true}},
		{"proyek_list_v1", http.MethodGet, "/api/v1/proyek", "", nil, map[string]bool{"mahasiswa": true, "dosen": true, "mitra": true, "koordinator": true}},
		{"proyek_detail", http.MethodGet, "/api/v1/proyek/PRJ-2026-1-003", "", nil, map[string]bool{"mahasiswa": true, "dosen": true, "mitra": true, "koordinator": true}},
		{"proyek_ubah", http.MethodPut, "/api/v1/proyek/PRJ-2026-1-001", "application/json", []byte(`{"judul":"Judul Proyek Diubah","deskripsi":"Deskripsi proyek diubah minimal dua puluh karakter."}`), map[string]bool{"mitra": true}},
		{"proyek_ajukan", http.MethodPost, "/api/v1/proyek/PRJ-2026-1-001/ajukan", "", nil, map[string]bool{"mitra": true}},
		{"proyek_moderasi", http.MethodPost, "/api/v1/proyek/PRJ-2026-1-002/moderasi", "application/json", []byte(`{"keputusan":"tolak","alasan_penolakan":"Alasan penolakan minimal sepuluh karakter."}`), map[string]bool{"koordinator": true}},
		{"proyek_tutup", http.MethodPost, "/api/v1/proyek/PRJ-2026-1-003/tutup", "", nil, map[string]bool{"koordinator": true}},
		{"proyek_list_v2", http.MethodGet, "/api/v2/proyek", "", nil, map[string]bool{"mahasiswa": true, "dosen": true, "mitra": true, "koordinator": true}},
		{"rekap", http.MethodGet, "/api/v1/rekap", "", nil, map[string]bool{"koordinator": true}},
		{"penugasan_buat", http.MethodPost, "/api/v1/penugasan", "application/json", []byte(`{"kode_kelompok":"CP-2026-1-01","kode_proyek":"PRJ-001"}`), map[string]bool{"koordinator": true}},
		{"penugasan_massal", http.MethodPost, "/api/v1/penugasan/massal", ctCSV, bodyMassal, map[string]bool{"koordinator": true}},
		{"penugasan_list", http.MethodGet, "/api/v1/penugasan", "", nil, map[string]bool{"mahasiswa": true, "dosen": true, "mitra": true, "koordinator": true}},
		{"penugasan_pindah", http.MethodPost, "/api/v1/penugasan/1/pindah", "application/json", []byte(`{"ke_kode_proyek":"PRJ-002","alasan":"Alasan pindah minimal lima karakter"}`), map[string]bool{"koordinator": true}},
		{"penugasan_batal", http.MethodPost, "/api/v1/penugasan/1/batal", "application/json", []byte(`{"alasan":"Alasan batal minimal lima karakter"}`), map[string]bool{"koordinator": true}},
		{"penugasan_umumkan", http.MethodPost, "/api/v1/penugasan/umumkan", "", nil, map[string]bool{"koordinator": true}},
		{"penugasan_riwayat", http.MethodGet, "/api/v1/penugasan/riwayat", "", nil, map[string]bool{"koordinator": true}},
		{"penugasan_ekspor", http.MethodGet, "/api/v1/penugasan/ekspor", "", nil, map[string]bool{"koordinator": true}},
	}

	peranToken := map[string]string{
		"mahasiswa":   s.tokenMhs,
		"dosen":       s.tokenDsn,
		"mitra":       s.tokenMtr1,
		"koordinator": s.tokenKoor,
	}

	for _, ep := range semuaEndpoint {
		for peran, token := range peranToken {
			t.Run(ep.nama+"_"+peran, func(t *testing.T) {
				// Kembalikan status agar tes berurutan tetap stabil pada proyek/penugasan yang sama.
				s.proyek.proyek["PRJ-2026-1-001"].Status = service.StatusProyekDraf
				s.proyek.proyek["PRJ-2026-1-002"].Status = service.StatusProyekDiajukan
				s.proyek.proyek["PRJ-2026-1-003"].Status = service.StatusProyekTerbit
				s.penugasan.penugasan[1].Status = service.StatusPenugasanDraf
				s.penugasan.proyek["PRJ-001"].Status = service.StatusProyekTerbit
				s.penugasan.proyek["PRJ-002"].Status = service.StatusProyekTerbit

				rec := s.kirim(t, ep.method, ep.path, token, ep.ct, ep.body)
				if ep.boleh[peran] {
					if rec.Code == http.StatusUnauthorized || rec.Code == http.StatusForbidden {
						t.Fatalf("%s oleh %s seharusnya diizinkan, dapat %d (%s)", ep.nama, peran, rec.Code, rec.Body.String())
					}
				} else {
					if rec.Code != http.StatusForbidden {
						t.Fatalf("%s oleh %s seharusnya 403 DILARANG, dapat %d (%s)", ep.nama, peran, rec.Code, rec.Body.String())
					}
				}
			})
		}
	}

	// Kepemilikan E5: Mitra 2 menyentuh proyek Mitra 1 -> 403 DILARANG; mahasiswa lihat proyek draf -> 404.
	if r := s.kirim(t, http.MethodGet, "/api/v1/proyek/PRJ-2026-1-001", s.tokenMtr2, "", nil); r.Code != http.StatusForbidden {
		t.Fatalf("mitra lain lihat proyek draf harus 403, dapat %d", r.Code)
	}
	if r := s.kirim(t, http.MethodGet, "/api/v1/proyek/PRJ-2026-1-001", s.tokenMhs, "", nil); r.Code != http.StatusNotFound {
		t.Fatalf("mahasiswa lihat proyek draf harus 404, dapat %d", r.Code)
	}
}

// TestTabelGalatE3DanFormatKamusData memverifikasi seluruh pasangan status dan kode galat pada E3 dan Kamus Data Bersama.
func TestTabelGalatE3DanFormatKamusData(t *testing.T) {
	s := baruServerUjiT7(t, true)
	waktu := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)

	s.proyek.proyek["PRJ-2026-1-001"] = &service.ProyekRecord{
		KodeProyek: "PRJ-2026-1-001", KodeMitra: "MTR-001", NamaMitra: "PT Nusantara Digital",
		Judul: "Proyek Draf", Deskripsi: "Deskripsi proyek draf minimal dua puluh karakter.",
		Teknologi: []string{"go"}, Status: service.StatusProyekDraf, DibuatPada: waktu,
	}
	s.penugasan.proyek["PRJ-PENUH"] = &service.InfoProyek{KodeProyek: "PRJ-PENUH", Judul: "Penuh", Status: service.StatusProyekPenuh}
	s.penugasan.proyek["PRJ-DRAF"] = &service.InfoProyek{KodeProyek: "PRJ-DRAF", Judul: "Draf", Status: service.StatusProyekDraf}
	s.penugasan.kelompok["CP-2026-1-02"] = &service.InfoKelompok{KodeKelompok: "CP-2026-1-02", NamaKelompok: "Tim 02"}
	s.penugasan.penugasan[99] = &service.PenugasanItem{
		IDPenugasan: 99, KodeKelompok: "CP-2026-1-02", NamaKelompok: "Tim 02",
		KodeProyek: "PRJ-PENUH", JudulProyek: "Penuh", Status: service.StatusPenugasanDiumumkan, DibuatPada: waktu,
		Anggota: []service.AnggotaPenugasan{},
	}

	kasus := []struct {
		nama       string
		method     string
		path       string
		token      string
		body       string
		wantStatus int
		wantKode   string
	}{
		{"400 json rusak", http.MethodPost, "/api/v1/auth/login", "", "{rusak", http.StatusBadRequest, service.KodePermintaanRusak},
		{"401 tanpa token", http.MethodGet, "/api/v1/rekap", "", "", http.StatusUnauthorized, service.KodeTidakTerautentikasi},
		{"401 password salah", http.MethodPost, "/api/v1/auth/login", "", `{"identitas":"5025239233","kata_sandi":"salah"}`, http.StatusUnauthorized, service.KodeTidakTerautentikasi},
		{"403 peran dilarang", http.MethodGet, "/api/v1/rekap", s.tokenMhs, "", http.StatusForbidden, service.KodeDilarang},
		{"404 tidak ditemukan", http.MethodGet, "/api/v1/proyek/PRJ-2026-1-999", s.tokenKoor, "", http.StatusNotFound, service.KodeTidakDitemukan},
		{"409 status tidak valid", http.MethodPost, "/api/v1/proyek/PRJ-2026-1-001/tutup", s.tokenKoor, "", http.StatusConflict, service.KodeStatusTidakValid},
		{"409 kuota habis", http.MethodPost, "/api/v1/penugasan", s.tokenKoor, `{"kode_kelompok":"CP-2026-1-01","kode_proyek":"PRJ-PENUH"}`, http.StatusConflict, service.KodeKuotaHabis},
		{"409 kelompok sudah ditugaskan", http.MethodPost, "/api/v1/penugasan", s.tokenKoor, `{"kode_kelompok":"CP-2026-1-02","kode_proyek":"PRJ-001"}`, http.StatusConflict, service.KodeKelompokSudahDitugaskan},
		{"409 proyek belum terbit", http.MethodPost, "/api/v1/penugasan", s.tokenKoor, `{"kode_kelompok":"CP-2026-1-01","kode_proyek":"PRJ-DRAF"}`, http.StatusConflict, service.KodeProyekBelumTerbit},
		{"409 tidak ada penugasan", http.MethodPost, "/api/v1/penugasan/umumkan", s.tokenKoor, "", http.StatusConflict, service.KodeTidakAdaPenugasan},
		{"422 validasi gagal", http.MethodGet, "/api/v1/proyek?per_halaman=101", s.tokenMhs, "", http.StatusUnprocessableEntity, service.KodeValidasiGagal},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			ct := ""
			if tc.body != "" {
				ct = "application/json"
			}
			rec := s.kirim(t, tc.method, tc.path, tc.token, ct, []byte(tc.body))
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, ingin %d (%s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			var body map[string]map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("respons error bukan JSON: %v", err)
			}
			if body["error"]["kode"] != tc.wantKode {
				t.Fatalf("error.kode = %v, ingin %s", body["error"]["kode"], tc.wantKode)
			}
			if _, ok := body["error"]["pesan"].(string); !ok {
				t.Fatalf("error.pesan wajib string: %v", body["error"])
			}
		})
	}

	// 429 TERLALU_BANYAK_PERMINTAAN (setelah 5x gagal login pada 5025239233)
	for i := 0; i < 4; i++ {
		_ = s.kirim(t, http.MethodPost, "/api/v1/auth/login", "", "application/json", []byte(`{"identitas":"5025239233","kata_sandi":"salah"}`))
	}
	rec429 := s.kirim(t, http.MethodPost, "/api/v1/auth/login", "", "application/json", []byte(`{"identitas":"5025239233","kata_sandi":"rahasia123"}`))
	if rec429.Code != http.StatusTooManyRequests {
		t.Fatalf("percobaan ke-6 harus 429, dapat %d", rec429.Code)
	}
}

// TestSnapshotV1DanKompatibilitasV2_T7 memastikan respons /api/v1/proyek tetap stabil dan sesuai snapshot saat /api/v2/proyek berjalan.
func TestSnapshotV1DanKompatibilitasV2_T7(t *testing.T) {
	s := baruServerUjiT7(t, true)
	waktu := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)

	kebutuhan := "2 BE, 1 FE"
	s.proyek.proyek["PRJ-2026-1-001"] = &service.ProyekRecord{
		KodeProyek: "PRJ-2026-1-001", KodeMitra: "MTR-001", NamaMitra: "PT Nusantara Digital",
		Judul: "Alpha Monitoring", Deskripsi: "Deskripsi proyek alpha monitoring minimal dua puluh karakter.",
		KebutuhanTim: &kebutuhan, Teknologi: []string{"go", "postgresql"}, Status: service.StatusProyekTerbit, DibuatPada: waktu,
	}
	s.proyek.proyek["PRJ-2026-1-002"] = &service.ProyekRecord{
		KodeProyek: "PRJ-2026-1-002", KodeMitra: "MTR-002", NamaMitra: "CV Karya Data",
		Judul: "Beta Analytics", Deskripsi: "Deskripsi proyek beta analytics minimal dua puluh karakter.",
		Teknologi: []string{"python"}, Status: service.StatusProyekPenuh, DibuatPada: waktu,
	}

	recV1 := s.kirim(t, http.MethodGet, "/api/v1/proyek?urut=judul&halaman=1&per_halaman=20", s.tokenMhs, "", nil)
	if recV1.Code != http.StatusOK {
		t.Fatalf("v1 harus 200, dapat %d", recV1.Code)
	}

	snapshotV1 := `{"data":[{"kode_proyek":"PRJ-2026-1-001","kode_mitra":"MTR-001","mitra":"PT Nusantara Digital","judul":"Alpha Monitoring","deskripsi":"Deskripsi proyek alpha monitoring minimal dua puluh karakter.","kebutuhan_tim":"2 BE, 1 FE","teknologi":["go","postgresql"],"status":"terbit","sisa_kuota":1,"alasan_penolakan":null,"dibuat_pada":"2026-12-08T09:00:00Z"},{"kode_proyek":"PRJ-2026-1-002","kode_mitra":"MTR-002","mitra":"CV Karya Data","judul":"Beta Analytics","deskripsi":"Deskripsi proyek beta analytics minimal dua puluh karakter.","kebutuhan_tim":null,"teknologi":["python"],"status":"penuh","sisa_kuota":0,"alasan_penolakan":null,"dibuat_pada":"2026-12-08T09:00:00Z"}],"halaman":1,"per_halaman":20,"total":2}`
	gotV1 := strings.TrimSpace(recV1.Body.String())
	if gotV1 != snapshotV1 {
		t.Fatalf("respons /api/v1/proyek berubah dari snapshot!\ndapat : %s\ningin : %s", gotV1, snapshotV1)
	}

	recV2 := s.kirim(t, http.MethodGet, "/api/v2/proyek?urut=judul&halaman=1&per_halaman=20", s.tokenMhs, "", nil)
	if recV2.Code != http.StatusOK {
		t.Fatalf("v2 harus 200, dapat %d", recV2.Code)
	}
	if strings.Contains(recV2.Body.String(), `"sisa_kuota"`) {
		t.Fatalf("v2 tidak boleh memuat sisa_kuota: %s", recV2.Body.String())
	}

	var parsedV2 service.DaftarProyekV2
	if err := json.Unmarshal(recV2.Body.Bytes(), &parsedV2); err != nil {
		t.Fatalf("unmarshal v2 gagal: %v", err)
	}
	if !parsedV2.Data[0].Tersedia || parsedV2.Data[0].Mitra.KodeMitra != "MTR-001" || parsedV2.Data[1].Tersedia {
		t.Fatalf("isi v2 tidak sesuai kontrak T7: %+v", parsedV2)
	}
}
