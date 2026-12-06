package service

import (
	"context"
	"testing"
	"time"
)

type fakePenugasanRepo struct {
	kelompok  map[string]*InfoKelompok
	proyek    map[string]*InfoProyek
	penugasan map[int64]*PenugasanItem
	riwayat   []RiwayatPenugasanItem
	nextID    int64
	nextRiwID int64
}

func newFakePenugasanRepo() *fakePenugasanRepo {
	return &fakePenugasanRepo{
		kelompok:  map[string]*InfoKelompok{},
		proyek:    map[string]*InfoProyek{},
		penugasan: map[int64]*PenugasanItem{},
		riwayat:   []RiwayatPenugasanItem{},
		nextID:    1,
		nextRiwID: 1,
	}
}

func (f *fakePenugasanRepo) CariKelompokByKode(ctx context.Context, kodeKelompok string) (*InfoKelompok, error) {
	k, ok := f.kelompok[kodeKelompok]
	if !ok {
		return nil, nil
	}
	return k, nil
}

func (f *fakePenugasanRepo) CariProyekByKode(ctx context.Context, kodeProyek string) (*InfoProyek, error) {
	p, ok := f.proyek[kodeProyek]
	if !ok {
		return nil, nil
	}
	return p, nil
}

func (f *fakePenugasanRepo) CekKelompokPunyaPenugasanAktif(ctx context.Context, kodeKelompok string) (bool, error) {
	for _, item := range f.penugasan {
		if item.KodeKelompok == kodeKelompok && item.Status != StatusPenugasanDibatalkan {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakePenugasanRepo) CariPenugasanByID(ctx context.Context, idPenugasan int64) (*PenugasanItem, error) {
	item, ok := f.penugasan[idPenugasan]
	if !ok {
		return nil, nil
	}
	salinan := *item
	return &salinan, nil
}

func (f *fakePenugasanRepo) BuatPenugasan(ctx context.Context, input InputBuatPenugasan) (*PenugasanItem, error) {
	id := f.nextID
	f.nextID++

	k := f.kelompok[input.KodeKelompok]
	p := f.proyek[input.KodeProyek]
	p.Status = StatusProyekPenuh

	item := &PenugasanItem{
		IDPenugasan:  id,
		KodeKelompok: k.KodeKelompok,
		NamaKelompok: k.NamaKelompok,
		Pembimbing:   k.Pembimbing,
		KodeProyek:   p.KodeProyek,
		JudulProyek:  p.Judul,
		KodeMitra:    p.KodeMitra,
		NamaMitra:    p.NamaMitra,
		Status:       StatusPenugasanDraf,
		DibuatPada:   input.Waktu,
		Anggota:      []AnggotaPenugasan{},
	}
	f.penugasan[id] = item

	ke := input.KodeProyek
	f.catatRiwayat(id, AksiRiwayatBuat, nil, &ke, nil, input.Oleh, input.Waktu)

	salinan := *item
	return &salinan, nil
}

func (f *fakePenugasanRepo) PindahPenugasan(ctx context.Context, input InputPindahPenugasan) (*PenugasanItem, error) {
	lama := f.penugasan[input.IDPenugasan]
	alasan := input.Alasan
	lama.Status = StatusPenugasanDibatalkan
	lama.Alasan = &alasan

	f.proyek[input.DariKodeProyek].Status = StatusProyekTerbit

	idBaru := f.nextID
	f.nextID++

	k := f.kelompok[lama.KodeKelompok]
	pBaru := f.proyek[input.KeKodeProyek]
	pBaru.Status = StatusProyekPenuh

	baru := &PenugasanItem{
		IDPenugasan:  idBaru,
		KodeKelompok: k.KodeKelompok,
		NamaKelompok: k.NamaKelompok,
		Pembimbing:   k.Pembimbing,
		KodeProyek:   pBaru.KodeProyek,
		JudulProyek:  pBaru.Judul,
		KodeMitra:    pBaru.KodeMitra,
		NamaMitra:    pBaru.NamaMitra,
		Status:       StatusPenugasanDraf,
		Alasan:       &alasan,
		DibuatPada:   input.Waktu,
		Anggota:      []AnggotaPenugasan{},
	}
	f.penugasan[idBaru] = baru

	dari := input.DariKodeProyek
	ke := input.KeKodeProyek
	f.catatRiwayat(idBaru, AksiRiwayatPindah, &dari, &ke, &alasan, input.Oleh, input.Waktu)

	salinan := *baru
	return &salinan, nil
}

func (f *fakePenugasanRepo) BatalPenugasan(ctx context.Context, input InputBatalPenugasan) (*PenugasanItem, error) {
	item := f.penugasan[input.IDPenugasan]
	alasan := input.Alasan
	item.Status = StatusPenugasanDibatalkan
	item.Alasan = &alasan

	f.proyek[input.KodeProyek].Status = StatusProyekTerbit

	dari := input.KodeProyek
	f.catatRiwayat(input.IDPenugasan, AksiRiwayatBatal, &dari, nil, &alasan, input.Oleh, input.Waktu)

	salinan := *item
	return &salinan, nil
}

func (f *fakePenugasanRepo) UmumkanSemuaDraf(ctx context.Context, oleh string, waktu time.Time) (int, error) {
	jumlah := 0
	for id := int64(1); id < f.nextID; id++ {
		item, ok := f.penugasan[id]
		if !ok || item.Status != StatusPenugasanDraf {
			continue
		}
		item.Status = StatusPenugasanDiumumkan
		w := waktu
		item.DiumumkanPada = &w
		jumlah++
		f.catatRiwayat(id, AksiRiwayatUmumkan, nil, nil, nil, oleh, waktu)
	}
	return jumlah, nil
}

func (f *fakePenugasanRepo) DaftarRiwayat(ctx context.Context, halaman, perHalaman int) ([]RiwayatPenugasanItem, int, error) {
	total := len(f.riwayat)
	mulai := (halaman - 1) * perHalaman
	if mulai >= total {
		return []RiwayatPenugasanItem{}, total, nil
	}
	akhir := mulai + perHalaman
	if akhir > total {
		akhir = total
	}
	hasil := make([]RiwayatPenugasanItem, akhir-mulai)
	copy(hasil, f.riwayat[mulai:akhir])
	return hasil, total, nil
}

func (f *fakePenugasanRepo) catatRiwayat(idPenugasan int64, aksi string, dari, ke, alasan *string, oleh string, waktu time.Time) {
	id := f.nextRiwID
	f.nextRiwID++
	f.riwayat = append(f.riwayat, RiwayatPenugasanItem{
		IDRiwayat:      id,
		IDPenugasan:    idPenugasan,
		Aksi:           aksi,
		DariKodeProyek: dari,
		KeKodeProyek:   ke,
		Alasan:         alasan,
		Oleh:           oleh,
		Waktu:          waktu,
	})
}

func setupRepoPenugasanUji() *fakePenugasanRepo {
	repo := newFakePenugasanRepo()
	kodeMitra := "MTR-001"
	namaMitra := "PT Nusantara Digital"
	pembimbing := "DOS01"

	repo.kelompok["CP-2026-1-01"] = &InfoKelompok{
		KodeKelompok: "CP-2026-1-01",
		NamaKelompok: "Tim Garuda",
		Pembimbing:   &pembimbing,
	}
	repo.kelompok["CP-2026-1-02"] = &InfoKelompok{
		KodeKelompok: "CP-2026-1-02",
		NamaKelompok: "Tim Elang",
		Pembimbing:   &pembimbing,
	}
	repo.proyek["PRJ-001"] = &InfoProyek{
		KodeProyek: "PRJ-001",
		Judul:      "Sistem Katalog Capstone",
		KodeMitra:  &kodeMitra,
		NamaMitra:  &namaMitra,
		Status:     StatusProyekTerbit,
	}
	repo.proyek["PRJ-002"] = &InfoProyek{
		KodeProyek: "PRJ-002",
		Judul:      "Dashboard Monitoring Mitra",
		KodeMitra:  &kodeMitra,
		NamaMitra:  &namaMitra,
		Status:     StatusProyekTerbit,
	}
	repo.proyek["PRJ-DRAF"] = &InfoProyek{
		KodeProyek: "PRJ-DRAF",
		Judul:      "Proyek Belum Moderasi",
		Status:     "draf",
	}
	return repo
}

func TestBuatPenugasan_ValidasiDanKonflik(t *testing.T) {
	repo := setupRepoPenugasanUji()
	waktu := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	svc := NewPenugasanService(repo, func() time.Time { return waktu })
	ctx := context.Background()

	// 1. Masukan kosong -> 422 VALIDASI_GAGAL
	_, err := svc.BuatPenugasan(ctx, "KOOR01", "", "")
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 || apiErr.Kode != KodeValidasiGagal {
		t.Fatalf("harus 422 VALIDASI_GAGAL, dapat: %v", err)
	}

	// 2. Kelompok tidak ada -> 404 TIDAK_DITEMUKAN
	_, err = svc.BuatPenugasan(ctx, "KOOR01", "CP-2026-1-99", "PRJ-001")
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 404 || apiErr.Kode != KodeTidakDitemukan {
		t.Fatalf("harus 404 TIDAK_DITEMUKAN, dapat: %v", err)
	}

	// 3. Proyek tidak ada -> 404 TIDAK_DITEMUKAN
	_, err = svc.BuatPenugasan(ctx, "KOOR01", "CP-2026-1-01", "PRJ-999")
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 404 || apiErr.Kode != KodeTidakDitemukan {
		t.Fatalf("harus 404 TIDAK_DITEMUKAN, dapat: %v", err)
	}

	// 4. Proyek belum terbit -> 409 PROYEK_BELUM_TERBIT
	_, err = svc.BuatPenugasan(ctx, "KOOR01", "CP-2026-1-01", "PRJ-DRAF")
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != KodeProyekBelumTerbit {
		t.Fatalf("harus 409 PROYEK_BELUM_TERBIT, dapat: %v", err)
	}

	// 5. Sukses -> 201 (status draf, proyek penuh)
	hasil, err := svc.BuatPenugasan(ctx, "KOOR01", "CP-2026-1-01", "PRJ-001")
	if err != nil {
		t.Fatalf("BuatPenugasan gagal: %v", err)
	}
	if hasil.Status != StatusPenugasanDraf || repo.proyek["PRJ-001"].Status != StatusProyekPenuh {
		t.Fatalf("status penugasan/proyek tidak sesuai: %+v / %s", hasil, repo.proyek["PRJ-001"].Status)
	}

	// 6. Kelompok yang sama ditugaskan lagi -> 409 KELOMPOK_SUDAH_DITUGASKAN
	_, err = svc.BuatPenugasan(ctx, "KOOR01", "CP-2026-1-01", "PRJ-002")
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != KodeKelompokSudahDitugaskan {
		t.Fatalf("harus 409 KELOMPOK_SUDAH_DITUGASKAN, dapat: %v", err)
	}

	// 7. Kelompok lain menugaskan ke proyek yang sudah penuh -> 409 KUOTA_HABIS
	_, err = svc.BuatPenugasan(ctx, "KOOR01", "CP-2026-1-02", "PRJ-001")
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != KodeKuotaHabis {
		t.Fatalf("harus 409 KUOTA_HABIS, dapat: %v", err)
	}
}

func TestPindahDanBatalPenugasan(t *testing.T) {
	repo := setupRepoPenugasanUji()
	waktu := time.Date(2026, 12, 6, 11, 0, 0, 0, time.UTC)
	svc := NewPenugasanService(repo, func() time.Time { return waktu })
	ctx := context.Background()

	awal, err := svc.BuatPenugasan(ctx, "KOOR01", "CP-2026-1-01", "PRJ-001")
	if err != nil {
		t.Fatalf("BuatPenugasan gagal: %v", err)
	}

	// Pindah ke proyek sama -> 422 VALIDASI_GAGAL
	_, err = svc.PindahPenugasan(ctx, "KOOR01", awal.IDPenugasan, "PRJ-001", "Salah pilih")
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 || apiErr.Kode != KodeValidasiGagal {
		t.Fatalf("harus 422 VALIDASI_GAGAL, dapat: %v", err)
	}

	// Pindah tanpa alasan -> 422 VALIDASI_GAGAL
	_, err = svc.PindahPenugasan(ctx, "KOOR01", awal.IDPenugasan, "PRJ-002", "   ")
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 || apiErr.Kode != KodeValidasiGagal {
		t.Fatalf("harus 422 VALIDASI_GAGAL, dapat: %v", err)
	}

	// Pindah sukses ke PRJ-002
	baru, err := svc.PindahPenugasan(ctx, "KOOR01", awal.IDPenugasan, "PRJ-002", "Penyesuaian keahlian tim")
	if err != nil {
		t.Fatalf("PindahPenugasan gagal: %v", err)
	}
	if baru.KodeProyek != "PRJ-002" || baru.Status != StatusPenugasanDraf {
		t.Fatalf("penugasan baru tidak sesuai: %+v", baru)
	}
	if repo.penugasan[awal.IDPenugasan].Status != StatusPenugasanDibatalkan {
		t.Fatalf("penugasan lama harus dibatalkan, dapat: %s", repo.penugasan[awal.IDPenugasan].Status)
	}
	if repo.proyek["PRJ-001"].Status != StatusProyekTerbit || repo.proyek["PRJ-002"].Status != StatusProyekPenuh {
		t.Fatalf("status proyek asal/tujuan tidak sesuai: %s / %s", repo.proyek["PRJ-001"].Status, repo.proyek["PRJ-002"].Status)
	}

	// Pindah penugasan yang sudah dibatalkan -> 409 STATUS_TIDAK_VALID
	_, err = svc.PindahPenugasan(ctx, "KOOR01", awal.IDPenugasan, "PRJ-001", "Ulang")
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != KodeStatusTidakValid {
		t.Fatalf("harus 409 STATUS_TIDAK_VALID, dapat: %v", err)
	}

	// Batal penugasan baru -> proyek PRJ-002 kembali terbit
	batal, err := svc.BatalPenugasan(ctx, "KOOR01", baru.IDPenugasan, "Kelompok mengundurkan diri")
	if err != nil {
		t.Fatalf("BatalPenugasan gagal: %v", err)
	}
	if batal.Status != StatusPenugasanDibatalkan || repo.proyek["PRJ-002"].Status != StatusProyekTerbit {
		t.Fatalf("hasil pembatalan tidak sesuai: %+v / %s", batal, repo.proyek["PRJ-002"].Status)
	}

	// Batal lagi -> 409 STATUS_TIDAK_VALID
	_, err = svc.BatalPenugasan(ctx, "KOOR01", baru.IDPenugasan, "Duplikat batal")
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != KodeStatusTidakValid {
		t.Fatalf("harus 409 STATUS_TIDAK_VALID, dapat: %v", err)
	}
}

func TestUmumkanDanDaftarRiwayat(t *testing.T) {
	repo := setupRepoPenugasanUji()
	waktu := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	svc := NewPenugasanService(repo, func() time.Time { return waktu })
	ctx := context.Background()

	// Belum ada penugasan draf -> 409 TIDAK_ADA_PENUGASAN
	_, err := svc.UmumkanPenugasan(ctx, "KOOR01")
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != KodeTidakAdaPenugasan {
		t.Fatalf("harus 409 TIDAK_ADA_PENUGASAN, dapat: %v", err)
	}

	if _, err := svc.BuatPenugasan(ctx, "KOOR01", "CP-2026-1-01", "PRJ-001"); err != nil {
		t.Fatalf("BuatPenugasan 1 gagal: %v", err)
	}
	if _, err := svc.BuatPenugasan(ctx, "KOOR01", "CP-2026-1-02", "PRJ-002"); err != nil {
		t.Fatalf("BuatPenugasan 2 gagal: %v", err)
	}

	resUmumkan, err := svc.UmumkanPenugasan(ctx, "KOOR01")
	if err != nil {
		t.Fatalf("UmumkanPenugasan gagal: %v", err)
	}
	if resUmumkan.JumlahDiumumkan != 2 || !resUmumkan.DiumumkanPada.Equal(waktu) {
		t.Fatalf("respons umumkan tidak sesuai: %+v", resUmumkan)
	}

	// Umumkan lagi -> 409 TIDAK_ADA_PENUGASAN
	_, err = svc.UmumkanPenugasan(ctx, "KOOR01")
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != KodeTidakAdaPenugasan {
		t.Fatalf("harus 409 TIDAK_ADA_PENUGASAN, dapat: %v", err)
	}

	// Daftar riwayat paginasi
	riw, err := svc.DaftarRiwayat(ctx, 1, 2)
	if err != nil {
		t.Fatalf("DaftarRiwayat gagal: %v", err)
	}
	if riw.Total != 4 || len(riw.Data) != 2 || riw.Halaman != 1 || riw.PerHalaman != 2 {
		t.Fatalf("paginasi riwayat tidak sesuai: %+v", riw)
	}

	// Paginasi tidak valid -> 422 VALIDASI_GAGAL
	_, err = svc.DaftarRiwayat(ctx, 1, 101)
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 || apiErr.Kode != KodeValidasiGagal {
		t.Fatalf("harus 422 VALIDASI_GAGAL, dapat: %v", err)
	}
}
