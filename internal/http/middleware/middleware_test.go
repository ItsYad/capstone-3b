package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ItsYad/capstone-3b/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type repoPalsu struct {
	data map[string]*service.Pengguna
}

func (r *repoPalsu) CariPenggunaByIdentitas(ctx context.Context, identitas string) (*service.Pengguna, error) {
	return r.data[identitas], nil
}

func buatAuthServiceTes(t *testing.T) *service.AuthService {
	t.Helper()
	hash, _ := bcrypt.GenerateFromPassword([]byte("rahasia123"), bcrypt.MinCost)
	repo := &repoPalsu{
		data: map[string]*service.Pengguna{
			"KOOR01": {
				IDPengguna:    1,
				Identitas:     "KOOR01",
				Nama:          "Koordinator Satu",
				Email:         "koor@if.its.test",
				Peran:         service.PeranKoordinator,
				KataSandiHash: string(hash),
			},
			"5025239233": {
				IDPengguna:    2,
				Identitas:     "5025239233",
				Nama:          "Fitri Firmansyah",
				Email:         "fitri@student.its.test",
				Peran:         service.PeranMahasiswa,
				KataSandiHash: string(hash),
			},
		},
	}

	svc, err := service.NewAuthService(repo, "kunci-rahasia-tim-3b-minimal-32-karakter", time.Now)
	if err != nil {
		t.Fatalf("gagal membuat AuthService: %v", err)
	}
	return svc
}

func TestMiddlewareAuthDanWajibPeran(t *testing.T) {
	svc := buatAuthServiceTes(t)

	loginKoor, err := svc.Login(context.Background(), "KOOR01", "rahasia123")
	if err != nil {
		t.Fatalf("login koordinator gagal: %v", err)
	}
	loginMhs, err := svc.Login(context.Background(), "5025239233", "rahasia123")
	if err != nil {
		t.Fatalf("login mahasiswa gagal: %v", err)
	}

	handlerAkhir := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := AmbilPengguna(r.Context())
		if !ok {
			t.Fatal("pengguna tidak ditemukan di context")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(p.Identitas))
	})

	rantai := Auth(svc)(WajibPeran(service.PeranKoordinator)(handlerAkhir))

	t.Run("tanpa header authorization -> 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/rekap", nil)
		rec := httptest.NewRecorder()
		rantai.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, ingin 401", rec.Code)
		}
		var body map[string]map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json tidak valid: %v", err)
		}
		if body["error"]["kode"] != service.KodeTidakTerautentikasi {
			t.Fatalf("kode error = %q, ingin %s", body["error"]["kode"], service.KodeTidakTerautentikasi)
		}
	})

	t.Run("token salah -> 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/rekap", nil)
		req.Header.Set("Authorization", "Bearer token.palsu.123")
		rec := httptest.NewRecorder()
		rantai.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, ingin 401", rec.Code)
		}
	})

	t.Run("peran mahasiswa akses endpoint koordinator -> 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/rekap", nil)
		req.Header.Set("Authorization", "Bearer "+loginMhs.Token)
		rec := httptest.NewRecorder()
		rantai.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, ingin 403", rec.Code)
		}
		var body map[string]map[string]string
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body["error"]["kode"] != service.KodeDilarang {
			t.Fatalf("kode error = %q, ingin %s", body["error"]["kode"], service.KodeDilarang)
		}
	})

	t.Run("koordinator akses endpoint koordinator -> 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/rekap", nil)
		req.Header.Set("Authorization", "Bearer "+loginKoor.Token)
		rec := httptest.NewRecorder()
		rantai.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, ingin 200", rec.Code)
		}
		if rec.Body.String() != "KOOR01" {
			t.Fatalf("body = %q, ingin KOOR01", rec.Body.String())
		}
	})
}

func TestMiddlewareCORS(t *testing.T) {
	handler := CORS([]string{"http://localhost:3106"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/proyek", nil)
	req.Header.Set("Origin", "http://localhost:3106")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status preflight = %d, ingin 204", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3106" {
		t.Fatalf("header CORS tidak sesuai: %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestMiddlewareLogger(t *testing.T) {
	handler := Logger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, ingin 201", rec.Code)
	}
}
