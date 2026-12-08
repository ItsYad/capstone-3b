package service

import (
	"context"
	"strings"
	"testing"
	"time"
)

type fakeMassalRepo struct {
	kelompok      map[string]InfoKelompokMassal
	proyek        map[string]InfoProyekMassal
	proyekDikunci []string
	tersimpan     []PenugasanItem
	errSimpan     error
}

func (f *fakeMassalRepo) JalankanTransaksiMassal(ctx context.Context, fn func(tx MassalTxRepository) error) error {
	// Salin state sementara agar rollback terasa nyata saat fn mengembalikan error.
	salinan := make([]PenugasanItem, len(f.tersimpan))
	copy(salinan, f.tersimpan)

	err := fn(f)
	if err != nil {
		f.tersimpan = salinan
		return err
	}
	return nil
}

func (f *fakeMassalRepo) KunciProyekBerurutan(ctx context.Context, daftarKodeProyek []string) (map[string]InfoProyekMassal, error) {
	f.proyekDikunci = append([]string(nil), daftarKodeProyek...)
	hasil := make(map[string]InfoProyekMassal)
	for _, k := range daftarKodeProyek {
		if info, ok := f.proyek[k]; ok {
			hasil[k] = info
		}
	}
	return hasil, nil
}

func (f *fakeMassalRepo) AmbilInfoKelompok(ctx context.Context, daftarKodeKelompok []string) (map[string]InfoKelompokMassal, error) {
	hasil := make(map[string]InfoKelompokMassal)
	for _, k := range daftarKodeKelompok {
		if info, ok := f.kelompok[k]; ok {
			hasil[k] = info
		}
	}
	return hasil, nil
}

func (f *fakeMassalRepo) SimpanPenugasanMassal(ctx context.Context, baris []BarisPenugasanMassal, idKoordinator int64, waktu time.Time) ([]PenugasanItem, error) {
	if f.errSimpan != nil {
		return nil, f.errSimpan
	}
	baru := make([]PenugasanItem, 0, len(baris))
	for idx, b := range baris {
		item := PenugasanItem{
			IDPenugasan:  int64(idx + 1),
			KodeKelompok: b.KodeKelompok,
			KodeProyek:   b.KodeProyek,
			Status:       StatusPenugasanDraf,
			DibuatPada:   waktu,
		}
		f.tersimpan = append(f.tersimpan, item)
		baru = append(baru, item)
	}
	return baru, nil
}

func buatRepoMassalSeed() *fakeMassalRepo {
	kelompok := make(map[string]InfoKelompokMassal)
	for _, k := range []string{
		"CP-2026-1-01", "CP-2026-1-02", "CP-2026-1-03",
		"CP-2026-1-04", "CP-2026-1-05", "CP-2026-1-06",
		"CP-2026-1-07", "CP-2026-1-08", "CP-2026-1-09",
	} {
		kelompok[k] = InfoKelompokMassal{KodeKelompok: k, SudahDitugaskan: false}
	}

	proyek := make(map[string]InfoProyekMassal)
	for _, p := range []string{
		"PRJ-2026-1-001", "PRJ-2026-1-002", "PRJ-2026-1-003",
		"PRJ-2026-1-004", "PRJ-2026-1-005", "PRJ-2026-1-006",
		"PRJ-2026-1-007", "PRJ-2026-1-008", "PRJ-2026-1-009",
		"PRJ-2026-1-010", "PRJ-2026-1-012",
	} {
		proyek[p] = InfoProyekMassal{KodeProyek: p, Status: StatusProyekTerbit}
	}

	return &fakeMassalRepo{kelompok: kelompok, proyek: proyek}
}

func TestTugaskanMassal_Berhasil9Baris(t *testing.T) {
	repo := buatRepoMassalSeed()
	sekarang := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	svc := NewMassalService(repo, func() time.Time { return sekarang })

	csvValid := strings.Join([]string{
		"kode_kelompok,kode_proyek",
		"CP-2026-1-01,PRJ-2026-1-001",
		"CP-2026-1-02,PRJ-2026-1-002",
		"CP-2026-1-03,PRJ-2026-1-003",
		"CP-2026-1-04,PRJ-2026-1-004",
		"CP-2026-1-05,PRJ-2026-1-005",
		"CP-2026-1-06,PRJ-2026-1-006",
		"CP-2026-1-07,PRJ-2026-1-007",
		"CP-2026-1-08,PRJ-2026-1-008",
		"CP-2026-1-09,PRJ-2026-1-009",
	}, "\n")

	hasil, err := svc.TugaskanMassal(context.Background(), 1, []byte(csvValid))
	if err != nil {
		t.Fatalf("TugaskanMassal seharusnya berhasil: %v", err)
	}
	if hasil.JumlahDibuat != 9 || len(repo.tersimpan) != 9 {
		t.Fatalf("jumlah dibuat = %d, tersimpan = %d, ingin 9", hasil.JumlahDibuat, len(repo.tersimpan))
	}
	if len(repo.proyekDikunci) != 9 || repo.proyekDikunci[0] != "PRJ-2026-1-001" {
		t.Fatalf("proyek tidak dikunci berurutan: %+v", repo.proyekDikunci)
	}
}

func TestTugaskanMassal_PenugasanMassalRusak_AC8(t *testing.T) {
	repo := buatRepoMassalSeed()
	svc := NewMassalService(repo, time.Now)

	// Sama persis dengan uji-galat/penugasan_massal_rusak.csv:
	// baris 6 ganda CP-2026-1-01, baris 9 PRJ-2026-1-099 tidak ada.
	csvRusak := strings.Join([]string{
		"kode_kelompok,kode_proyek",
		"CP-2026-1-01,PRJ-2026-1-001",
		"CP-2026-1-02,PRJ-2026-1-002",
		"CP-2026-1-03,PRJ-2026-1-003",
		"CP-2026-1-04,PRJ-2026-1-004",
		"CP-2026-1-01,PRJ-2026-1-010",
		"CP-2026-1-05,PRJ-2026-1-005",
		"CP-2026-1-06,PRJ-2026-1-006",
		"CP-2026-1-07,PRJ-2026-1-099",
		"CP-2026-1-08,PRJ-2026-1-008",
		"CP-2026-1-09,PRJ-2026-1-009",
	}, "\n")

	_, err := svc.TugaskanMassal(context.Background(), 1, []byte(csvRusak))
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 || apiErr.Kode != KodeValidasiGagal {
		t.Fatalf("harus 422 VALIDASI_GAGAL, dapat: %v", err)
	}
	if len(repo.tersimpan) != 0 {
		t.Fatalf("tidak boleh ada penugasan tersimpan saat gagal, dapat %d", len(repo.tersimpan))
	}

	barisGagal, ok := apiErr.Detail["baris_gagal"].([]BarisGagalImpor)
	if !ok || len(barisGagal) != 2 {
		t.Fatalf("laporan harus memuat tepat 2 baris gagal, dapat: %+v", apiErr.Detail["baris_gagal"])
	}
	if barisGagal[0].Baris != 6 || barisGagal[1].Baris != 9 {
		t.Fatalf("baris gagal harus 6 dan 9, dapat: %+v", barisGagal)
	}
}

func TestTugaskanMassal_ProyekGandaDanStatusBelumTerbit(t *testing.T) {
	repo := buatRepoMassalSeed()
	repo.proyek["PRJ-2026-1-005"] = InfoProyekMassal{KodeProyek: "PRJ-2026-1-005", Status: StatusProyekDiajukan}
	svc := NewMassalService(repo, time.Now)

	csvCampur := strings.Join([]string{
		"kode_kelompok,kode_proyek",
		"CP-2026-1-02,PRJ-2026-1-012",
		"CP-2026-1-03,PRJ-2026-1-012",
		"CP-2026-1-05,PRJ-2026-1-005",
	}, "\n")

	_, err := svc.TugaskanMassal(context.Background(), 1, []byte(csvCampur))
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 {
		t.Fatalf("harus 422, dapat: %v", err)
	}
	barisGagal := apiErr.Detail["baris_gagal"].([]BarisGagalImpor)
	if len(barisGagal) != 2 || barisGagal[0].Baris != 3 || barisGagal[1].Baris != 4 {
		t.Fatalf("baris gagal harus 3 dan 4, dapat: %+v", barisGagal)
	}
	if len(repo.tersimpan) != 0 {
		t.Fatal("tidak boleh ada data tersimpan")
	}
}

func TestTugaskanMassal_KonflikDBRollback(t *testing.T) {
	repo := buatRepoMassalSeed()
	repo.errSimpan = errKonflik(KodeKelompokSudahDitugaskan, "Kelompok sudah ditugaskan", nil)
	svc := NewMassalService(repo, time.Now)

	csvValid := "kode_kelompok,kode_proyek\nCP-2026-1-01,PRJ-2026-1-001\n"
	_, err := svc.TugaskanMassal(context.Background(), 1, []byte(csvValid))
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != KodeKelompokSudahDitugaskan {
		t.Fatalf("harus meneruskan 409 KELOMPOK_SUDAH_DITUGASKAN, dapat: %v", err)
	}
}
