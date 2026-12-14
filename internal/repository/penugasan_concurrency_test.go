package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ItsYad/capstone-3b/internal/service"
)

func bukaDBKonkurensi(t *testing.T) (*sql.DB, *PenugasanRepo) {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL belum diatur; lewati tes transaksi dan konkurensi PostgreSQL")
	}

	db, err := BukaPostgres(context.Background(), dsn)
	if err != nil {
		t.Fatalf("gagal membuka koneksi postgres tes: %v", err)
	}
	resetDatabaseTes(t, db)
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db, NewPenugasanRepo(db)
}

func siapkanFixtureKonkurensi(t *testing.T, db *sql.DB, jumlahKelompok, jumlahProyek int) (koorIdentitas string, daftarKelompok []string, daftarProyek []string) {
	t.Helper()
	ctx := context.Background()
	tag := fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)

	koorIdentitas = "KOORT" + tag
	mitraKode := "MTRT" + tag

	_, err := db.ExecContext(ctx, `
		INSERT INTO pengguna (identitas, nama, email, peran, kata_sandi_hash)
		VALUES
			($1, 'Koordinator Uji', $2, 'koordinator', '$2a$04$dummyhashuntukteskonkurensi0000000000000000000000'),
			($3, 'Mitra Uji', $4, 'mitra', '$2a$04$dummyhashuntukteskonkurensi0000000000000000000000')
	`, koorIdentitas, koorIdentitas+"@if.its.test", mitraKode, mitraKode+"@mitra.test")
	if err != nil {
		t.Fatalf("gagal insert pengguna fixture: %v", err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO mitra (kode_mitra, nama, kontak_email, deskripsi, status)
		VALUES ($1, 'PT Uji Konkurensi', $2, 'Mitra khusus pengujian transaksi dan konkurensi.', 'aktif')
	`, mitraKode, mitraKode+"@mitra.test")
	if err != nil {
		t.Fatalf("gagal insert mitra fixture: %v", err)
	}

	for i := 1; i <= jumlahKelompok; i++ {
		kode := fmt.Sprintf("CPT-%s-%d", tag, i)
		_, err := db.ExecContext(ctx, `
			INSERT INTO kelompok (kode_kelompok, nama_kelompok)
			VALUES ($1, $2)
		`, kode, fmt.Sprintf("Kelompok Uji %d", i))
		if err != nil {
			t.Fatalf("gagal insert kelompok fixture %s: %v", kode, err)
		}
		daftarKelompok = append(daftarKelompok, kode)
	}

	for i := 1; i <= jumlahProyek; i++ {
		kode := fmt.Sprintf("PRJT-%s-%d", tag, i)
		_, err := db.ExecContext(ctx, `
			INSERT INTO proyek (kode_proyek, kode_mitra, judul, deskripsi, teknologi, status)
			VALUES ($1, $2, $3, 'Deskripsi proyek uji konkurensi dan transaksi database PostgreSQL.', ARRAY['go','postgresql'], 'terbit')
		`, kode, mitraKode, fmt.Sprintf("Proyek Uji %d", i))
		if err != nil {
			t.Fatalf("gagal insert proyek fixture %s: %v", kode, err)
		}
		daftarProyek = append(daftarProyek, kode)
	}

	return koorIdentitas, daftarKelompok, daftarProyek
}

func TestKonkurensi_BuatPenugasanBerebutSatuProyek(t *testing.T) {
	db, repo := bukaDBKonkurensi(t)
	const jumlahKelompok = 20
	koor, kelompokList, proyekList := siapkanFixtureKonkurensi(t, db, jumlahKelompok, 1)
	kodeProyek := proyekList[0]

	svc := service.NewPenugasanService(repo, nil)
	ctx := context.Background()

	type hasilGoroutine struct {
		item *service.PenugasanItem
		err  error
	}

	mulai := make(chan struct{})
	hasilCh := make(chan hasilGoroutine, jumlahKelompok)
	var wg sync.WaitGroup

	for _, kodeKelompok := range kelompokList {
		wg.Add(1)
		go func(kk string) {
			defer wg.Done()
			<-mulai
			item, err := svc.BuatPenugasan(ctx, koor, kk, kodeProyek)
			hasilCh <- hasilGoroutine{item: item, err: err}
		}(kodeKelompok)
	}

	close(mulai)
	wg.Wait()
	close(hasilCh)

	sukses := 0
	kuotaHabis := 0
	for h := range hasilCh {
		if h.err == nil {
			sukses++
			continue
		}
		apiErr, ok := service.AmbilErrorAPI(h.err)
		if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != service.KodeKuotaHabis {
			t.Fatalf("error tak terduga saat perebutan proyek: %v", h.err)
		}
		kuotaHabis++
	}

	if sukses != 1 || kuotaHabis != jumlahKelompok-1 {
		t.Fatalf("harus tepat 1 sukses dan %d KUOTA_HABIS, dapat sukses=%d kuotaHabis=%d", jumlahKelompok-1, sukses, kuotaHabis)
	}

	var statusProyek string
	if err := db.QueryRowContext(ctx, `SELECT status FROM proyek WHERE kode_proyek = $1`, kodeProyek).Scan(&statusProyek); err != nil {
		t.Fatalf("gagal cek status proyek: %v", err)
	}
	if statusProyek != service.StatusProyekPenuh {
		t.Fatalf("status proyek harus penuh, dapat: %s", statusProyek)
	}

	var jumlahAktif int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM penugasan WHERE kode_proyek = $1 AND status <> 'dibatalkan'`, kodeProyek).Scan(&jumlahAktif); err != nil {
		t.Fatalf("gagal hitung penugasan aktif: %v", err)
	}
	if jumlahAktif != 1 {
		t.Fatalf("harus tepat 1 penugasan aktif di proyek, dapat: %d", jumlahAktif)
	}
}

func TestKonkurensi_SatuKelompokKeDuaProyek(t *testing.T) {
	db, repo := bukaDBKonkurensi(t)
	koor, kelompokList, proyekList := siapkanFixtureKonkurensi(t, db, 1, 2)
	kodeKelompok := kelompokList[0]

	svc := service.NewPenugasanService(repo, nil)
	ctx := context.Background()

	mulai := make(chan struct{})
	errCh := make(chan error, len(proyekList))
	var wg sync.WaitGroup

	for _, kp := range proyekList {
		wg.Add(1)
		go func(kodeProyek string) {
			defer wg.Done()
			<-mulai
			_, err := svc.BuatPenugasan(ctx, koor, kodeKelompok, kodeProyek)
			errCh <- err
		}(kp)
	}

	close(mulai)
	wg.Wait()
	close(errCh)

	sukses := 0
	konflikKelompok := 0
	for err := range errCh {
		if err == nil {
			sukses++
			continue
		}
		apiErr, ok := service.AmbilErrorAPI(err)
		if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != service.KodeKelompokSudahDitugaskan {
			t.Fatalf("error tak terduga saat satu kelompok berebut 2 proyek: %v", err)
		}
		konflikKelompok++
	}

	if sukses != 1 || konflikKelompok != 1 {
		t.Fatalf("harus tepat 1 sukses dan 1 KELOMPOK_SUDAH_DITUGASKAN, dapat sukses=%d konflik=%d", sukses, konflikKelompok)
	}

	var jumlahTerbit int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM proyek WHERE kode_proyek = ANY($1) AND status = 'terbit'`, proyekList).Scan(&jumlahTerbit); err != nil {
		t.Fatalf("gagal cek proyek tersisa: %v", err)
	}
	if jumlahTerbit != 1 {
		t.Fatalf("proyek yang tidak terpilih harus tetap berstatus terbit, dapat jumlahTerbit=%d", jumlahTerbit)
	}
}

func TestKonkurensi_PindahBerebutProyekTujuan(t *testing.T) {
	db, repo := bukaDBKonkurensi(t)
	koor, kelompokList, proyekList := siapkanFixtureKonkurensi(t, db, 2, 3)

	svc := service.NewPenugasanService(repo, nil)
	ctx := context.Background()

	p1, err := svc.BuatPenugasan(ctx, koor, kelompokList[0], proyekList[0])
	if err != nil {
		t.Fatalf("BuatPenugasan 1 gagal: %v", err)
	}
	p2, err := svc.BuatPenugasan(ctx, koor, kelompokList[1], proyekList[1])
	if err != nil {
		t.Fatalf("BuatPenugasan 2 gagal: %v", err)
	}

	proyekTujuan := proyekList[2]
	mulai := make(chan struct{})
	errCh := make(chan error, 2)
	var wg sync.WaitGroup

	for _, id := range []int64{p1.IDPenugasan, p2.IDPenugasan} {
		wg.Add(1)
		go func(idPenugasan int64) {
			defer wg.Done()
			<-mulai
			_, err := svc.PindahPenugasan(ctx, koor, idPenugasan, proyekTujuan, "Uji konkurensi pindah")
			errCh <- err
		}(id)
	}

	close(mulai)
	wg.Wait()
	close(errCh)

	sukses := 0
	kuotaHabis := 0
	for err := range errCh {
		if err == nil {
			sukses++
			continue
		}
		apiErr, ok := service.AmbilErrorAPI(err)
		if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != service.KodeKuotaHabis {
			t.Fatalf("error tak terduga saat pindah paralel: %v", err)
		}
		kuotaHabis++
	}

	if sukses != 1 || kuotaHabis != 1 {
		t.Fatalf("harus 1 sukses pindah dan 1 KUOTA_HABIS, dapat sukses=%d kuotaHabis=%d", sukses, kuotaHabis)
	}

	// Pastikan tepat 2 penugasan aktif total (1 di proyekTujuan, 1 tetap di proyek asalnya karena transaksi gagal di-rollback).
	var jumlahAktif int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM penugasan
		WHERE kode_kelompok = ANY($1) AND status <> 'dibatalkan'
	`, kelompokList).Scan(&jumlahAktif); err != nil {
		t.Fatalf("gagal hitung penugasan aktif setelah pindah paralel: %v", err)
	}
	if jumlahAktif != 2 {
		t.Fatalf("harus tepat 2 penugasan aktif setelah rollback transaksi yang kalah, dapat: %d", jumlahAktif)
	}
}
