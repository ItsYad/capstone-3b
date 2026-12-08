package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"testing"
)

type fakeRekapRepo struct {
	kelompok []KelompokBelumDitugaskan
	proyek   []ProyekTersedia
	ekspor   []BarisEksporPenugasan
}

func (f *fakeRekapRepo) DaftarKelompokBelumDitugaskan(ctx context.Context) ([]KelompokBelumDitugaskan, error) {
	return f.kelompok, nil
}

func (f *fakeRekapRepo) DaftarProyekTersedia(ctx context.Context) ([]ProyekTersedia, error) {
	return f.proyek, nil
}

func (f *fakeRekapRepo) DaftarPenugasanAktifUntukEkspor(ctx context.Context) ([]BarisEksporPenugasan, error) {
	return f.ekspor, nil
}

func TestRekapService_AmbilRekapDanEkspor(t *testing.T) {
	dsn := "DSN02"
	repo := &fakeRekapRepo{
		kelompok: []KelompokBelumDitugaskan{
			{KodeKelompok: "CP-2026-1-03", NamaKelompok: "Tim Rajawali", Pembimbing: &dsn},
			{KodeKelompok: "CP-2026-1-04", NamaKelompok: "Tim Cendrawasih", Pembimbing: nil},
		},
		proyek: []ProyekTersedia{
			{KodeProyek: "PRJ-003", Judul: "Platform Katalog Logistik", KodeMitra: "MTR-001"},
		},
		ekspor: []BarisEksporPenugasan{
			{KodeKelompok: "CP-2026-1-01", KodeProyek: "PRJ-001"},
			{KodeKelompok: "CP-2026-1-02", KodeProyek: "PRJ-002"},
		},
	}

	svc := NewRekapService(repo)
	ctx := context.Background()

	// 1. Non-koordinator ditolak 403
	_, err := svc.AmbilRekap(ctx, PeranMahasiswa)
	if apiErr, ok := AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 403 {
		t.Fatalf("non-koordinator ambil rekap harus 403, dapat: %v", err)
	}
	_, err = svc.EksporPenugasanCSV(ctx, PeranMitra)
	if apiErr, ok := AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 403 {
		t.Fatalf("non-koordinator ekspor CSV harus 403, dapat: %v", err)
	}

	// 2. Koordinator ambil rekap berhasil
	rekap, err := svc.AmbilRekap(ctx, PeranKoordinator)
	if err != nil {
		t.Fatalf("AmbilRekap gagal: %v", err)
	}
	if len(rekap.KelompokBelumDitugaskan) != 2 || len(rekap.ProyekTersedia) != 1 {
		t.Fatalf("isi rekap tidak sesuai: %+v", rekap)
	}

	// 3. Ekspor CSV memuat header kode_kelompok,kode_proyek + semua penugasan aktif (AC-10)
	csvData, err := svc.EksporPenugasanCSV(ctx, PeranKoordinator)
	if err != nil {
		t.Fatalf("EksporPenugasanCSV gagal: %v", err)
	}
	rows, err := csv.NewReader(bytes.NewReader(csvData)).ReadAll()
	if err != nil {
		t.Fatalf("gagal membaca CSV ekspor: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("harus ada 3 baris (1 header + 2 data), dapat %d", len(rows))
	}
	if rows[0][0] != "kode_kelompok" || rows[0][1] != "kode_proyek" {
		t.Fatalf("header CSV tidak sesuai: %v", rows[0])
	}
	if rows[1][0] != "CP-2026-1-01" || rows[1][1] != "PRJ-001" {
		t.Fatalf("baris data pertama tidak sesuai: %v", rows[1])
	}
	if rows[2][0] != "CP-2026-1-02" || rows[2][1] != "PRJ-002" {
		t.Fatalf("baris data kedua tidak sesuai: %v", rows[2])
	}
}

func TestRekapService_SliceKosongTidakNil(t *testing.T) {
	svc := NewRekapService(&fakeRekapRepo{})
	rekap, err := svc.AmbilRekap(context.Background(), PeranKoordinator)
	if err != nil {
		t.Fatalf("AmbilRekap gagal: %v", err)
	}
	if rekap.KelompokBelumDitugaskan == nil || rekap.ProyekTersedia == nil {
		t.Fatalf("slice rekap kosong tidak boleh nil: %+v", rekap)
	}
}
