package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type fakePenugasanPeranRepo struct {
	filterTerakhir FilterPenugasan
	hasil          []PenugasanItem
	total          int
}

func (f *fakePenugasanPeranRepo) AmbilPenugasanUntukPeran(ctx context.Context, filter FilterPenugasan) ([]PenugasanItem, int, error) {
	f.filterTerakhir = filter
	return f.hasil, f.total, nil
}

func contohItemPenugasan() PenugasanItem {
	angkatan := int16(2023)
	peranTim := "BE"
	pembimbing := "RWS"
	alasan := "Penempatan awal"
	kodeMitra := "MTR-001"
	namaMitra := "Bank Arta Nusantara"
	diumumkan := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	return PenugasanItem{
		IDPenugasan:   1,
		KodeKelompok:  "CP-2026-1-01",
		NamaKelompok:  "Tim 01",
		Pembimbing:    &pembimbing,
		KodeProyek:    "PRJ-2026-1-001",
		JudulProyek:   "Dasbor Monitoring Kinerja",
		KodeMitra:     &kodeMitra,
		NamaMitra:     &namaMitra,
		Status:        StatusPenugasanDiumumkan,
		Alasan:        &alasan,
		DibuatPada:    diumumkan,
		DiumumkanPada: &diumumkan,
		Anggota: []AnggotaPenugasan{
			{
				NRP:      "5025239233",
				Nama:     "Fitri Firmansyah",
				Angkatan: &angkatan,
				PeranTim: &peranTim,
			},
		},
	}
}

func TestDaftarPenugasan_PerPeranDanPrivasiMitra(t *testing.T) {
	ctx := context.Background()

	t.Run("mahasiswa hanya melihat status diumumkan", func(t *testing.T) {
		repo := &fakePenugasanPeranRepo{
			hasil: []PenugasanItem{contohItemPenugasan()},
			total: 1,
		}
		svc := NewPenugasanPeranService(repo)

		// Meskipun mengirim filter "draf", mahasiswa tetap dipaksa melihat "diumumkan" saja.
		res, err := svc.DaftarPenugasan(ctx, &KlaimPengguna{
			Identitas: "5025239233",
			Peran:     PeranMahasiswa,
		}, "draf", 1, 20)
		if err != nil {
			t.Fatalf("DaftarPenugasan mahasiswa gagal: %v", err)
		}
		if repo.filterTerakhir.Status != StatusPenugasanDiumumkan {
			t.Fatalf("status filter harus dipaksa diumumkan, dapat: %q", repo.filterTerakhir.Status)
		}
		if res.Data[0].Anggota[0].NRP != "5025239233" {
			t.Fatal("mahasiswa tetap bisa melihat NRP anggota kelompoknya")
		}
	})

	t.Run("dosen difilter identitas pembimbing dan status diumumkan", func(t *testing.T) {
		repo := &fakePenugasanPeranRepo{
			hasil: []PenugasanItem{contohItemPenugasan()},
			total: 1,
		}
		svc := NewPenugasanPeranService(repo)

		_, err := svc.DaftarPenugasan(ctx, &KlaimPengguna{
			Identitas: "RWS",
			Peran:     PeranDosen,
		}, "", 1, 20)
		if err != nil {
			t.Fatalf("DaftarPenugasan dosen gagal: %v", err)
		}
		if repo.filterTerakhir.Identitas != "RWS" || repo.filterTerakhir.Status != StatusPenugasanDiumumkan {
			t.Fatalf("filter dosen tidak sesuai: %+v", repo.filterTerakhir)
		}
	})

	t.Run("mitra tidak boleh melihat NRP atau peran_tim mahasiswa", func(t *testing.T) {
		repo := &fakePenugasanPeranRepo{
			hasil: []PenugasanItem{contohItemPenugasan()},
			total: 1,
		}
		svc := NewPenugasanPeranService(repo)

		res, err := svc.DaftarPenugasan(ctx, &KlaimPengguna{
			Identitas: "MTR-001",
			Peran:     PeranMitra,
		}, "", 1, 20)
		if err != nil {
			t.Fatalf("DaftarPenugasan mitra gagal: %v", err)
		}

		jsonBytes, err := json.Marshal(res)
		if err != nil {
			t.Fatalf("marshal json gagal: %v", err)
		}
		teksJSON := string(jsonBytes)
		if strings.Contains(teksJSON, "5025239233") || strings.Contains(teksJSON, `"nrp"`) || strings.Contains(teksJSON, `"peran_tim"`) {
			t.Fatalf("data sensitif bocor ke respons mitra: %s", teksJSON)
		}
		if !strings.Contains(teksJSON, "Fitri Firmansyah") || !strings.Contains(teksJSON, "2023") {
			t.Fatalf("nama dan angkatan anggota harus tetap tampil untuk mitra: %s", teksJSON)
		}
	})

	t.Run("koordinator bisa filter status draf dan ditolak jika status ngawur", func(t *testing.T) {
		repo := &fakePenugasanPeranRepo{
			hasil: []PenugasanItem{},
			total: 0,
		}
		svc := NewPenugasanPeranService(repo)

		_, err := svc.DaftarPenugasan(ctx, &KlaimPengguna{
			Identitas: "KOOR01",
			Peran:     PeranKoordinator,
		}, "draf", 1, 20)
		if err != nil {
			t.Fatalf("koordinator filter draf gagal: %v", err)
		}
		if repo.filterTerakhir.Status != "draf" {
			t.Fatalf("filter koordinator harus draf, dapat: %q", repo.filterTerakhir.Status)
		}

		_, err = svc.DaftarPenugasan(ctx, &KlaimPengguna{
			Identitas: "KOOR01",
			Peran:     PeranKoordinator,
		}, "status_ngawur", 1, 20)
		apiErr, ok := AmbilErrorAPI(err)
		if !ok || apiErr.StatusHTTP != 422 {
			t.Fatalf("status tidak dikenal harus 422 VALIDASI_GAGAL, dapat: %v", err)
		}
	})
}

func TestDaftarPenugasan_PaginasiDanBelumLogin(t *testing.T) {
	svc := NewPenugasanPeranService(&fakePenugasanPeranRepo{})

	if _, err := svc.DaftarPenugasan(context.Background(), nil, "", 1, 20); err == nil {
		t.Fatal("harus gagal jika pemanggil nil")
	}

	_, err := svc.DaftarPenugasan(context.Background(), &KlaimPengguna{Identitas: "KOOR01", Peran: PeranKoordinator}, "", 1, 101)
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 || apiErr.Kode != KodeValidasiGagal {
		t.Fatalf("per_halaman > 100 harus 422 VALIDASI_GAGAL, dapat: %v", err)
	}
}
