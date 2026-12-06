package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ItsYad/capstone-3b/internal/http/middleware"
	"github.com/ItsYad/capstone-3b/internal/service"
)

type fakeTokenVerifier struct {
	klaim *service.KlaimPengguna
}

func (f *fakeTokenVerifier) VerifikasiToken(tokenString string) (*service.KlaimPengguna, error) {
	if tokenString == "token-koor" {
		return &service.KlaimPengguna{IDPengguna: 1, Identitas: "KOOR01", Peran: service.PeranKoordinator}, nil
	}
	if tokenString == "token-mhs" {
		return &service.KlaimPengguna{IDPengguna: 2, Identitas: "5025239233", Peran: service.PeranMahasiswa}, nil
	}
	return nil, &service.ErrorAPI{
		StatusHTTP: http.StatusUnauthorized,
		Kode:       service.KodeTidakTerautentikasi,
		Pesan:      "Token tidak valid",
	}
}

type fakeRepoHTTP struct {
	kelompok  map[string]*service.InfoKelompok
	proyek    map[string]*service.InfoProyek
	penugasan map[int64]*service.PenugasanItem
	riwayat   []service.RiwayatPenugasanItem
	nextID    int64
}

func newFakeRepoHTTP() *fakeRepoHTTP {
	return &fakeRepoHTTP{
		kelompok: map[string]*service.InfoKelompok{
			"CP-2026-1-01": {KodeKelompok: "CP-2026-1-01", NamaKelompok: "Tim Garuda"},
		},
		proyek: map[string]*service.InfoProyek{
			"PRJ-001": {KodeProyek: "PRJ-001", Judul: "Proyek A", Status: service.StatusProyekTerbit},
			"PRJ-002": {KodeProyek: "PRJ-002", Judul: "Proyek B", Status: service.StatusProyekTerbit},
		},
		penugasan: map[int64]*service.PenugasanItem{},
		riwayat:   []service.RiwayatPenugasanItem{},
		nextID:    1,
	}
}

func (f *fakeRepoHTTP) CariKelompokByKode(ctx context.Context, kode string) (*service.InfoKelompok, error) {
	return f.kelompok[kode], nil
}

func (f *fakeRepoHTTP) CariProyekByKode(ctx context.Context, kode string) (*service.InfoProyek, error) {
	return f.proyek[kode], nil
}

func (f *fakeRepoHTTP) CekKelompokPunyaPenugasanAktif(ctx context.Context, kode string) (bool, error) {
	for _, p := range f.penugasan {
		if p.KodeKelompok == kode && p.Status != service.StatusPenugasanDibatalkan {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeRepoHTTP) CariPenugasanByID(ctx context.Context, id int64) (*service.PenugasanItem, error) {
	p, ok := f.penugasan[id]
	if !ok {
		return nil, nil
	}
	salinan := *p
	return &salinan, nil
}

func (f *fakeRepoHTTP) BuatPenugasan(ctx context.Context, in service.InputBuatPenugasan) (*service.PenugasanItem, error) {
	id := f.nextID
	f.nextID++
	f.proyek[in.KodeProyek].Status = service.StatusProyekPenuh
	item := &service.PenugasanItem{
		IDPenugasan:  id,
		KodeKelompok: in.KodeKelompok,
		NamaKelompok: f.kelompok[in.KodeKelompok].NamaKelompok,
		KodeProyek:   in.KodeProyek,
		JudulProyek:  f.proyek[in.KodeProyek].Judul,
		Status:       service.StatusPenugasanDraf,
		DibuatPada:   in.Waktu,
		Anggota:      []service.AnggotaPenugasan{},
	}
	f.penugasan[id] = item
	ke := in.KodeProyek
	f.riwayat = append(f.riwayat, service.RiwayatPenugasanItem{
		IDRiwayat: int64(len(f.riwayat) + 1), IDPenugasan: id, Aksi: service.AksiRiwayatBuat, KeKodeProyek: &ke, Oleh: in.Oleh, Waktu: in.Waktu,
	})
	salinan := *item
	return &salinan, nil
}

func (f *fakeRepoHTTP) PindahPenugasan(ctx context.Context, in service.InputPindahPenugasan) (*service.PenugasanItem, error) {
	lama := f.penugasan[in.IDPenugasan]
	alasan := in.Alasan
	lama.Status = service.StatusPenugasanDibatalkan
	lama.Alasan = &alasan
	f.proyek[in.DariKodeProyek].Status = service.StatusProyekTerbit

	idBaru := f.nextID
	f.nextID++
	f.proyek[in.KeKodeProyek].Status = service.StatusProyekPenuh
	baru := &service.PenugasanItem{
		IDPenugasan:  idBaru,
		KodeKelompok: lama.KodeKelompok,
		NamaKelompok: lama.NamaKelompok,
		KodeProyek:   in.KeKodeProyek,
		JudulProyek:  f.proyek[in.KeKodeProyek].Judul,
		Status:       service.StatusPenugasanDraf,
		Alasan:       &alasan,
		DibuatPada:   in.Waktu,
		Anggota:      []service.AnggotaPenugasan{},
	}
	f.penugasan[idBaru] = baru
	dari, ke := in.DariKodeProyek, in.KeKodeProyek
	f.riwayat = append(f.riwayat, service.RiwayatPenugasanItem{
		IDRiwayat: int64(len(f.riwayat) + 1), IDPenugasan: idBaru, Aksi: service.AksiRiwayatPindah, DariKodeProyek: &dari, KeKodeProyek: &ke, Alasan: &alasan, Oleh: in.Oleh, Waktu: in.Waktu,
	})
	salinan := *baru
	return &salinan, nil
}

func (f *fakeRepoHTTP) BatalPenugasan(ctx context.Context, in service.InputBatalPenugasan) (*service.PenugasanItem, error) {
	item := f.penugasan[in.IDPenugasan]
	alasan := in.Alasan
	item.Status = service.StatusPenugasanDibatalkan
	item.Alasan = &alasan
	f.proyek[in.KodeProyek].Status = service.StatusProyekTerbit
	dari := in.KodeProyek
	f.riwayat = append(f.riwayat, service.RiwayatPenugasanItem{
		IDRiwayat: int64(len(f.riwayat) + 1), IDPenugasan: in.IDPenugasan, Aksi: service.AksiRiwayatBatal, DariKodeProyek: &dari, Alasan: &alasan, Oleh: in.Oleh, Waktu: in.Waktu,
	})
	salinan := *item
	return &salinan, nil
}

func (f *fakeRepoHTTP) UmumkanSemuaDraf(ctx context.Context, oleh string, waktu time.Time) (int, error) {
	jumlah := 0
	for id := int64(1); id < f.nextID; id++ {
		p := f.penugasan[id]
		if p != nil && p.Status == service.StatusPenugasanDraf {
			p.Status = service.StatusPenugasanDiumumkan
			w := waktu
			p.DiumumkanPada = &w
			jumlah++
			f.riwayat = append(f.riwayat, service.RiwayatPenugasanItem{
				IDRiwayat: int64(len(f.riwayat) + 1), IDPenugasan: id, Aksi: service.AksiRiwayatUmumkan, Oleh: oleh, Waktu: waktu,
			})
		}
	}
	return jumlah, nil
}

func (f *fakeRepoHTTP) DaftarRiwayat(ctx context.Context, halaman, perHalaman int) ([]service.RiwayatPenugasanItem, int, error) {
	return f.riwayat, len(f.riwayat), nil
}

func TestPenugasanHandler_AlurLengkap(t *testing.T) {
	repo := newFakeRepoHTTP()
	svc := service.NewPenugasanService(repo, func() time.Time {
		return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	})
	h := NewPenugasanHandler(svc)

	mux := http.NewServeMux()
	h.DaftarkanRute(mux, middleware.Auth(&fakeTokenVerifier{}), middleware.WajibPeran(service.PeranKoordinator))

	kirim := func(method, path, token string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// Non-koordinator ditolak 403
	rec := kirim(http.MethodPost, "/api/v1/penugasan", "token-mhs", map[string]string{"kode_kelompok": "CP-2026-1-01", "kode_proyek": "PRJ-001"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("mahasiswa harus 403, dapat %d", rec.Code)
	}

	// Buat penugasan -> 201
	rec = kirim(http.MethodPost, "/api/v1/penugasan", "token-koor", map[string]string{"kode_kelompok": "CP-2026-1-01", "kode_proyek": "PRJ-001"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("buat penugasan harus 201, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	// Pindah penugasan -> 201
	rec = kirim(http.MethodPost, "/api/v1/penugasan/1/pindah", "token-koor", map[string]string{"ke_kode_proyek": "PRJ-002", "alasan": "Pindah proyek"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("pindah penugasan harus 201, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	// Umumkan -> 200
	rec = kirim(http.MethodPost, "/api/v1/penugasan/umumkan", "token-koor", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("umumkan harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	// Batal penugasan id=2 -> 200
	rec = kirim(http.MethodPost, "/api/v1/penugasan/2/batal", "token-koor", map[string]string{"alasan": "Batal"})
	if rec.Code != http.StatusOK {
		t.Fatalf("batal penugasan harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}

	// Riwayat -> 200
	rec = kirim(http.MethodGet, "/api/v1/penugasan/riwayat?halaman=1&per_halaman=10", "token-koor", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("riwayat harus 200, dapat %d (%s)", rec.Code, rec.Body.String())
	}
	var daftar service.DaftarRiwayatPenugasan
	if err := json.Unmarshal(rec.Body.Bytes(), &daftar); err != nil {
		t.Fatalf("gagal decode riwayat: %v", err)
	}
	if daftar.Total != 4 {
		t.Fatalf("total riwayat harus 4, dapat %d", daftar.Total)
	}
}
