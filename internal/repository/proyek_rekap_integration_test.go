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
	resetDatabaseTes(t, db)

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

	// 1. AC-1: Mahasiswa melihat 15 proyek tayang (8 penuh + 7 terbit), tidak melihat draf/diajukan/ditolak
	katMhs, err := proyekSvc.KatalogV1(ctx, service.PeranMahasiswa, "5025239233", service.FilterKatalogInput{})
	if err != nil {
		t.Fatalf("KatalogV1 mahasiswa gagal: %v", err)
	}
	if katMhs.Total != 15 {
		t.Fatalf("berdasarkan data-seed mahasiswa harus melihat 15 proyek tayang, dapat %d", katMhs.Total)
	}

	// Mahasiswa akses PRJ-2026-1-016 (draf) -> 404
	_, err = proyekSvc.DetailProyek(ctx, service.PeranMahasiswa, "5025239233", "PRJ-2026-1-016")
	if apiErr, ok := service.AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 404 {
		t.Fatalf("akses proyek draf harus 404, dapat: %v", err)
	}

	// 2. AC-2: Filter multi-teknologi memakai indeks GIN (@>) dan pencarian kata kunci
	katGin, err := proyekSvc.KatalogV1(ctx, service.PeranDosen, "RWS", service.FilterKatalogInput{
		Teknologi: []string{"go", "postgresql"},
		Urut:      service.UrutProyekJudul,
	})
	if err != nil {
		t.Fatalf("filter teknologi GIN gagal: %v", err)
	}
	if katGin.Total != 5 {
		t.Fatalf("filter go+postgresql harus menghasilkan 5 proyek tayang (001, 006, 007, 009, 010), dapat %d", katGin.Total)
	}

	katCari, err := proyekSvc.KatalogV1(ctx, service.PeranMahasiswa, "5025239233", service.FilterKatalogInput{
		Teknologi: []string{"go"},
		KataKunci: "konseling",
	})
	if err != nil || katCari.Total != 1 || katCari.Data[0].KodeProyek != "PRJ-2026-1-009" {
		t.Fatalf("filter go + kata kunci 'konseling' harus PRJ-2026-1-009, dapat err=%v, hasil=%+v", err, katCari)
	}

	// 3. Katalog V2 dari Postgres (MTR-008 punya PRJ-2026-1-008 penuh & PRJ-2026-1-010 terbit)
	katV2, err := proyekSvc.KatalogV2(ctx, service.PeranMahasiswa, "5025239233", service.FilterKatalogInput{
		KodeMitra: "MTR-008",
		Urut:      service.UrutProyekJudul,
	})
	if err != nil || katV2.Total != 2 {
		t.Fatalf("KatalogV2 MTR-008 harus 2 proyek tayang, dapat err=%v, hasil=%+v", err, katV2)
	}

	// 4. M3-11: Rekap koordinator dari data-seed resmi
	rekap, err := rekapSvc.AmbilRekap(ctx, service.PeranKoordinator)
	if err != nil {
		t.Fatalf("AmbilRekap gagal: %v", err)
	}
	if len(rekap.KelompokBelumDitugaskan) != 1 || rekap.KelompokBelumDitugaskan[0].KodeKelompok != "CP-2026-1-09" {
		t.Fatalf("harus ada 1 kelompok belum ditugaskan (CP-2026-1-09), dapat %+v", rekap.KelompokBelumDitugaskan)
	}
	if len(rekap.ProyekTersedia) != 7 {
		t.Fatalf("harus ada 7 proyek tersedia (PRJ-2026-1-009..015), dapat %d", len(rekap.ProyekTersedia))
	}

	// 5. AC-10: Ekspor CSV penugasan aktif (CP-2026-1-01..08; penugasan batal CP-2026-1-09 tidak ikut)
	csvBytes, err := rekapSvc.EksporPenugasanCSV(ctx, service.PeranKoordinator)
	if err != nil {
		t.Fatalf("EksporPenugasanCSV gagal: %v", err)
	}
	rows, err := csv.NewReader(bytes.NewReader(csvBytes)).ReadAll()
	if err != nil {
		t.Fatalf("gagal baca CSV ekspor: %v", err)
	}
	if len(rows) != 9 {
		t.Fatalf("ekspor CSV harus berisi 1 header + 8 baris aktif, dapat %d baris", len(rows))
	}
}

func TestIntegrasiPostgres_SiklusProyekModerasiDanTutup(t *testing.T) {
	proyekRepo, _, tutupDB := bukaDBIntegrasi(t)
	defer tutupDB()

	svc := service.NewProyekService(proyekRepo, func() time.Time {
		return time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)
	})
	ctx := context.Background()

	// 1. Mitra membuat proyek baru di PostgreSQL (melanjutkan pola PRJ-2026-1-019)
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
	if dibuat.KodeProyek != "PRJ-2026-1-019" {
		t.Fatalf("kode proyek baru harus melanjutkan pola seed PRJ-2026-1-019, dapat: %s", dibuat.KodeProyek)
	}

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

	// 4. Proyek PRJ-2026-1-001 (punya penugasan aktif di seed) tidak dapat ditutup -> 409
	_, err = svc.TutupProyek(ctx, service.PeranKoordinator, "PRJ-2026-1-001")
	if apiErr, ok := service.AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 409 {
		t.Fatalf("tutup PRJ-2026-1-001 yang punya penugasan aktif harus 409, dapat: %v", err)
	}
}
