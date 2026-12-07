package repository

import (
	"bytes"
	"context"
	"encoding/csv"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ItsYad/capstone-3b/internal/service"
)

func bukaDBIntegrasi(t *testing.T) (*ProyekRepo, *RekapRepo, func()) {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL belum diatur; lewati tes integrasi database")
	}

	ctx := context.Background()
	db, err := BukaPostgres(ctx, dsn)
	if err != nil {
		t.Fatalf("gagal membuka koneksi postgres tes: %v", err)
	}

	cleanup := func() {
		_ = db.Close()
	}
	return NewProyekRepo(db), NewRekapRepo(db), cleanup
}

func TestIntegrasiPostgres_KatalogDanRekapDariSeed(t *testing.T) {
	proyekRepo, rekapRepo, tutupDB := bukaDBIntegrasi(t)
	defer tutupDB()

	proyekSvc := service.NewProyekService(proyekRepo, nil)
	rekapSvc := service.NewRekapService(rekapRepo)
	ctx := context.Background()

	// 1. AC-1: Mahasiswa melihat 5 proyek tayang (3 terbit + 2 penuh), tidak melihat draf/diajukan/ditolak/ditutup
	katMhs, err := proyekSvc.KatalogV1(ctx, service.PeranMahasiswa, "5025231001", service.FilterKatalogInput{})
	if err != nil {
		t.Fatalf("KatalogV1 mahasiswa gagal: %v", err)
	}
	if katMhs.Total != 5 {
		t.Fatalf("berdasarkan 900_seed.sql mahasiswa harus melihat 5 proyek tayang, dapat %d", katMhs.Total)
	}

	// Mahasiswa akses PRJ-006 (draf) -> 404
	_, err = proyekSvc.DetailProyek(ctx, service.PeranMahasiswa, "5025231001", "PRJ-006")
	if apiErr, ok := service.AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 404 {
		t.Fatalf("akses proyek draf harus 404, dapat: %v", err)
	}

	// 2. AC-2: Filter multi-teknologi memakai indeks GIN (@>) dan pencarian kata kunci
	katGin, err := proyekSvc.KatalogV1(ctx, service.PeranDosen, "DSN01", service.FilterKatalogInput{
		Teknologi: []string{"go", "postgresql"},
		Urut:      service.UrutProyekJudul,
	})
	if err != nil {
		t.Fatalf("filter teknologi GIN gagal: %v", err)
	}
	if katGin.Total != 2 {
		t.Fatalf("filter go+postgresql harus menghasilkan 2 proyek (PRJ-001, PRJ-003), dapat %d", katGin.Total)
	}

	katCari, err := proyekSvc.KatalogV1(ctx, service.PeranMahasiswa, "5025231001", service.FilterKatalogInput{
		Teknologi: []string{"go"},
		KataKunci: "gudang",
	})
	if err != nil || katCari.Total != 1 || katCari.Data[0].KodeProyek != "PRJ-003" {
		t.Fatalf("filter go + kata kunci 'gudang' harus PRJ-003, dapat err=%v, hasil=%+v", err, katCari)
	}

	// 3. Katalog V2 dari Postgres
	katV2, err := proyekSvc.KatalogV2(ctx, service.PeranMahasiswa, "5025231001", service.FilterKatalogInput{
		KodeMitra: "MTR-001",
		Urut:      service.UrutProyekJudul,
	})
	if err != nil || katV2.Total != 2 {
		t.Fatalf("KatalogV2 MTR-001 harus 2 proyek tayang, dapat err=%v, hasil=%+v", err, katV2)
	}

	// 4. M3-11: Rekap koordinator dari 900_seed.sql
	rekap, err := rekapSvc.AmbilRekap(ctx, service.PeranKoordinator)
	if err != nil {
		t.Fatalf("AmbilRekap gagal: %v", err)
	}
	if len(rekap.KelompokBelumDitugaskan) != 2 {
		t.Fatalf("harus ada 2 kelompok belum ditugaskan (CP-2026-1-03 & 04), dapat %d", len(rekap.KelompokBelumDitugaskan))
	}
	if len(rekap.ProyekTersedia) != 3 {
		t.Fatalf("harus ada 3 proyek tersedia (PRJ-003..005), dapat %d", len(rekap.ProyekTersedia))
	}

	// 5. AC-10: Ekspor CSV penugasan aktif (CP-2026-1-01 & CP-2026-1-02; penugasan batal tidak ikut)
	csvBytes, err := rekapSvc.EksporPenugasanCSV(ctx, service.PeranKoordinator)
	if err != nil {
		t.Fatalf("EksporPenugasanCSV gagal: %v", err)
	}
	rows, err := csv.NewReader(bytes.NewReader(csvBytes)).ReadAll()
	if err != nil {
		t.Fatalf("gagal baca CSV ekspor: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("ekspor CSV harus berisi 1 header + 2 baris aktif, dapat %d baris", len(rows))
	}
}

func TestIntegrasiPostgres_SiklusProyekModerasiDanTutup(t *testing.T) {
	proyekRepo, _, tutupDB := bukaDBIntegrasi(t)
	defer tutupDB()

	svc := service.NewProyekService(proyekRepo, func() time.Time {
		return time.Date(2026, 12, 7, 16, 0, 0, 0, time.UTC)
	})
	ctx := context.Background()

	// 1. Mitra membuat proyek baru di PostgreSQL
	dibuat, err := svc.BuatProyek(ctx, service.PeranMitra, "MTR-001", service.InputProyek{
		Judul:     "Sistem Integrasi Uji PostgreSQL",
		Deskripsi: "Proyek uji integrasi langsung terhadap database PostgreSQL container.",
		Teknologi: []string{"Go", "PostgreSQL"},
	})
	if err != nil {
		t.Fatalf("BuatProyek postgres gagal: %v", err)
	}
	t.Cleanup(func() {
		_, _ = proyekRepo.db.ExecContext(context.Background(), `DELETE FROM proyek WHERE kode_proyek = $1`, dibuat.KodeProyek)
	})

	// 2. Mitra ubah & ajukan -> koordinator tolak -> mitra ajukan ulang -> koordinator terbitkan
	if _, err := svc.UbahProyek(ctx, service.PeranMitra, "MTR-001", dibuat.KodeProyek, service.InputProyek{
		Judul:     "Sistem Integrasi Uji PostgreSQL v2",
		Deskripsi: "Proyek uji integrasi langsung terhadap database PostgreSQL container revisi.",
		Teknologi: []string{"go", "postgresql", "docker"},
	}); err != nil {
		t.Fatalf("UbahProyek postgres gagal: %v", err)
	}

	if _, err := svc.AjukanProyek(ctx, service.PeranMitra, "MTR-001", dibuat.KodeProyek); err != nil {
		t.Fatalf("AjukanProyek postgres gagal: %v", err)
	}

	alasan := "Mohon tambahkan detail integrasi kontainer pada deskripsi."
	if _, err := svc.ModerasiProyek(ctx, service.PeranKoordinator, dibuat.KodeProyek, service.KeputusanTolak, &alasan); err != nil {
		t.Fatalf("ModerasiProyek tolak postgres gagal: %v", err)
	}

	if _, err := svc.AjukanProyek(ctx, service.PeranMitra, "MTR-001", dibuat.KodeProyek); err != nil {
		t.Fatalf("AjukanProyek ulang postgres gagal: %v", err)
	}

	terbit, err := svc.ModerasiProyek(ctx, service.PeranKoordinator, dibuat.KodeProyek, service.KeputusanTerbitkan, nil)
	if err != nil || terbit.Status != service.StatusProyekTerbit || terbit.SisaKuota != 1 {
		t.Fatalf("ModerasiProyek terbitkan postgres gagal: err=%v, hasil=%+v", err, terbit)
	}

	// 3. Tutup proyek yang baru diterbitkan (tidak punya penugasan aktif) -> ditutup
	ditutup, err := svc.TutupProyek(ctx, service.PeranKoordinator, dibuat.KodeProyek)
	if err != nil || ditutup.Status != service.StatusProyekDitutup {
		t.Fatalf("TutupProyek postgres gagal: err=%v, hasil=%+v", err, ditutup)
	}

	// 4. Proyek PRJ-001 (punya penugasan aktif di seed) tidak dapat ditutup -> 409
	_, err = svc.TutupProyek(ctx, service.PeranKoordinator, "PRJ-001")
	if apiErr, ok := service.AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 409 {
		t.Fatalf("tutup PRJ-001 yang punya penugasan aktif harus 409, dapat: %v", err)
	}
}
