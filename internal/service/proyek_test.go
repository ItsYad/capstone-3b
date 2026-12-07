package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"
)

type fakeProyekRepo struct {
	proyek         map[string]*ProyekRecord
	namaMitra      map[string]string
	penugasanAktif map[string]bool
	urutan         int
}

func newFakeProyekRepo() *fakeProyekRepo {
	return &fakeProyekRepo{
		proyek: map[string]*ProyekRecord{},
		namaMitra: map[string]string{
			"MTR-001": "PT Nusantara Digital",
			"MTR-002": "CV Karya Data",
		},
		penugasanAktif: map[string]bool{},
		urutan:         0,
	}
}

func (f *fakeProyekRepo) BuatProyek(ctx context.Context, in InputBuatProyek) (*ProyekRecord, error) {
	f.urutan++
	kode := fmt.Sprintf("PRJ-%03d", f.urutan)
	rec := &ProyekRecord{
		KodeProyek:   kode,
		KodeMitra:    in.KodeMitra,
		NamaMitra:    f.namaMitra[in.KodeMitra],
		Judul:        in.Judul,
		Deskripsi:    in.Deskripsi,
		KebutuhanTim: in.KebutuhanTim,
		Teknologi:    salinTeknologi(in.Teknologi),
		Status:       StatusProyekDraf,
		DibuatPada:   in.DibuatPada,
	}
	f.proyek[kode] = rec
	salinan := *rec
	salinan.Teknologi = salinTeknologi(rec.Teknologi)
	return &salinan, nil
}

func (f *fakeProyekRepo) CariProyekLengkapByKode(ctx context.Context, kodeProyek string) (*ProyekRecord, error) {
	rec, ok := f.proyek[kodeProyek]
	if !ok {
		return nil, nil
	}
	salinan := *rec
	salinan.Teknologi = salinTeknologi(rec.Teknologi)
	return &salinan, nil
}

func (f *fakeProyekRepo) UbahProyek(ctx context.Context, in InputUbahProyek) (*ProyekRecord, error) {
	rec := f.proyek[in.KodeProyek]
	rec.Judul = in.Judul
	rec.Deskripsi = in.Deskripsi
	rec.KebutuhanTim = in.KebutuhanTim
	rec.Teknologi = salinTeknologi(in.Teknologi)
	salinan := *rec
	salinan.Teknologi = salinTeknologi(rec.Teknologi)
	return &salinan, nil
}

func (f *fakeProyekRepo) UbahStatusProyek(ctx context.Context, kodeProyek, statusBaru string, alasanPenolakan *string) (*ProyekRecord, error) {
	rec := f.proyek[kodeProyek]
	rec.Status = statusBaru
	rec.AlasanPenolakan = alasanPenolakan
	salinan := *rec
	salinan.Teknologi = salinTeknologi(rec.Teknologi)
	return &salinan, nil
}

func (f *fakeProyekRepo) CekProyekPunyaPenugasanAktif(ctx context.Context, kodeProyek string) (bool, error) {
	return f.penugasanAktif[kodeProyek], nil
}

func (f *fakeProyekRepo) DaftarProyek(ctx context.Context, filter FilterKatalogProyek) ([]ProyekRecord, int, error) {
	cocok := make([]ProyekRecord, 0)
	for _, rec := range f.proyek {
		if len(filter.DaftarStatus) > 0 && !mengandungString(filter.DaftarStatus, rec.Status) {
			continue
		}
		if filter.KodeMitra != "" && rec.KodeMitra != filter.KodeMitra {
			continue
		}
		if len(filter.Teknologi) > 0 && !semuaTeknologiAda(rec.Teknologi, filter.Teknologi) {
			continue
		}
		if filter.KataKunci != "" {
			q := strings.ToLower(filter.KataKunci)
			if !strings.Contains(strings.ToLower(rec.Judul), q) && !strings.Contains(strings.ToLower(rec.Deskripsi), q) {
				continue
			}
		}
		salinan := *rec
		salinan.Teknologi = salinTeknologi(rec.Teknologi)
		cocok = append(cocok, salinan)
	}

	sort.Slice(cocok, func(i, j int) bool {
		if filter.Urut == UrutProyekJudul {
			return strings.ToLower(cocok[i].Judul) < strings.ToLower(cocok[j].Judul)
		}
		if cocok[i].DibuatPada.Equal(cocok[j].DibuatPada) {
			return cocok[i].KodeProyek < cocok[j].KodeProyek
		}
		return cocok[i].DibuatPada.After(cocok[j].DibuatPada)
	})

	total := len(cocok)
	mulai := (filter.Halaman - 1) * filter.PerHalaman
	if mulai >= total {
		return []ProyekRecord{}, total, nil
	}
	akhir := mulai + filter.PerHalaman
	if akhir > total {
		akhir = total
	}
	return cocok[mulai:akhir], total, nil
}

func mengandungString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

func semuaTeknologiAda(punyanya, dicari []string) bool {
	for _, perlu := range dicari {
		if !mengandungString(punyanya, perlu) {
			return false
		}
	}
	return true
}

func TestProyekService_BuatUbahDanAjukan(t *testing.T) {
	repo := newFakeProyekRepo()
	waktu := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	svc := NewProyekService(repo, func() time.Time { return waktu })
	ctx := context.Background()

	// 1. Validasi gagal: judul terlalu pendek, deskripsi terlalu pendek, teknologi ganda
	_, err := svc.BuatProyek(ctx, PeranMitra, "MTR-001", InputProyek{
		Judul:     "AB",
		Deskripsi: "Terlalu singkat",
		Teknologi: []string{"Go", "go"},
	})
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 || apiErr.Kode != KodeValidasiGagal {
		t.Fatalf("harus 422 VALIDASI_GAGAL, dapat: %v", err)
	}

	// 2. Bukan mitra tidak boleh buat proyek
	_, err = svc.BuatProyek(ctx, PeranMahasiswa, "5025231001", InputProyek{
		Judul:     "Proyek Uji",
		Deskripsi: "Deskripsi minimal dua puluh karakter untuk proyek uji coba.",
	})
	if apiErr, ok := AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 403 {
		t.Fatalf("non-mitra harus 403, dapat: %v", err)
	}

	// 3. Mitra buat proyek draf berhasil dan teknologi dinormalisasi huruf kecil
	keb := "2 Backend, 1 Frontend"
	dibuat, err := svc.BuatProyek(ctx, PeranMitra, "MTR-001", InputProyek{
		Judul:        "  Katalog Logistik  ",
		Deskripsi:    "Membangun sistem manajemen stok gudang mikro dengan API Go.",
		KebutuhanTim: &keb,
		Teknologi:    []string{"Go", " PostgreSQL "},
	})
	if err != nil {
		t.Fatalf("BuatProyek gagal: %v", err)
	}
	if dibuat.Status != StatusProyekDraf || dibuat.SisaKuota != 0 {
		t.Fatalf("proyek baru harus draf dengan sisa_kuota 0, dapat: %+v", dibuat)
	}
	if len(dibuat.Teknologi) != 2 || dibuat.Teknologi[0] != "go" || dibuat.Teknologi[1] != "postgresql" {
		t.Fatalf("teknologi harus huruf kecil, dapat: %v", dibuat.Teknologi)
	}

	// 4. Mitra lain tidak boleh mengubah proyek MTR-001
	_, err = svc.UbahProyek(ctx, PeranMitra, "MTR-002", dibuat.KodeProyek, InputProyek{
		Judul:     "Ubah Paksa",
		Deskripsi: "Deskripsi minimal dua puluh karakter untuk ubah paksa proyek.",
	})
	if apiErr, ok := AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 403 {
		t.Fatalf("mitra lain ubah proyek harus 403, dapat: %v", err)
	}

	// 5. Mitra pemilik ubah lalu ajukan proyek
	diubah, err := svc.UbahProyek(ctx, PeranMitra, "MTR-001", dibuat.KodeProyek, InputProyek{
		Judul:     "Katalog Logistik Revisi",
		Deskripsi: "Membangun sistem manajemen stok gudang mikro dan pelacakan pengiriman.",
		Teknologi: []string{"go", "postgresql", "react"},
	})
	if err != nil || diubah.Judul != "Katalog Logistik Revisi" {
		t.Fatalf("UbahProyek gagal: %v, hasil: %+v", err, diubah)
	}

	diajukan, err := svc.AjukanProyek(ctx, PeranMitra, "MTR-001", dibuat.KodeProyek)
	if err != nil || diajukan.Status != StatusProyekDiajukan {
		t.Fatalf("AjukanProyek gagal: %v, hasil: %+v", err, diajukan)
	}

	// 6. Proyek berstatus diajukan tidak boleh diubah lagi oleh mitra
	_, err = svc.UbahProyek(ctx, PeranMitra, "MTR-001", dibuat.KodeProyek, InputProyek{
		Judul:     "Ubah Saat Diajukan",
		Deskripsi: "Deskripsi minimal dua puluh karakter saat status sudah diajukan.",
	})
	if apiErr, ok := AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != KodeStatusTidakValid {
		t.Fatalf("ubah saat diajukan harus 409 STATUS_TIDAK_VALID, dapat: %v", err)
	}
}

func TestProyekService_ModerasiDanTutup(t *testing.T) {
	repo := newFakeProyekRepo()
	waktu := time.Date(2026, 12, 7, 11, 0, 0, 0, time.UTC)
	svc := NewProyekService(repo, func() time.Time { return waktu })
	ctx := context.Background()

	prj, _ := svc.BuatProyek(ctx, PeranMitra, "MTR-001", InputProyek{
		Judul:     "Sistem Antrean Klinik",
		Deskripsi: "Membangun sistem antrean klinik terpadu untuk banyak poli layanan.",
		Teknologi: []string{"go"},
	})
	_, _ = svc.AjukanProyek(ctx, PeranMitra, "MTR-001", prj.KodeProyek)

	// 1. Tolak tanpa alasan memadai -> 422
	pendek := "kurang"
	_, err := svc.ModerasiProyek(ctx, PeranKoordinator, prj.KodeProyek, KeputusanTolak, &pendek)
	if apiErr, ok := AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 422 {
		t.Fatalf("tolak alasan pendek harus 422, dapat: %v", err)
	}

	// 2. Tolak dengan alasan valid -> ditolak, lalu mitra revisi & ajukan ulang
	alasan := "Ruang lingkup perlu diperjelas pada kebutuhan fitur utama."
	ditolak, err := svc.ModerasiProyek(ctx, PeranKoordinator, prj.KodeProyek, KeputusanTolak, &alasan)
	if err != nil || ditolak.Status != StatusProyekDitolak || ditolak.AlasanPenolakan == nil {
		t.Fatalf("moderasi tolak gagal: %v, %+v", err, ditolak)
	}

	_, err = svc.AjukanProyek(ctx, PeranMitra, "MTR-001", prj.KodeProyek)
	if err != nil {
		t.Fatalf("ajukan ulang setelah ditolak gagal: %v", err)
	}

	// 3. Moderasi terbitkan -> terbit & sisa_kuota == 1
	terbit, err := svc.ModerasiProyek(ctx, PeranKoordinator, prj.KodeProyek, KeputusanTerbitkan, nil)
	if err != nil || terbit.Status != StatusProyekTerbit || terbit.SisaKuota != 1 || terbit.AlasanPenolakan != nil {
		t.Fatalf("moderasi terbitkan gagal: %v, %+v", err, terbit)
	}

	// 4. Tutup proyek gagal jika ada penugasan aktif
	repo.penugasanAktif[prj.KodeProyek] = true
	_, err = svc.TutupProyek(ctx, PeranKoordinator, prj.KodeProyek)
	if apiErr, ok := AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 409 || apiErr.Kode != KodeStatusTidakValid {
		t.Fatalf("tutup dengan penugasan aktif harus 409 STATUS_TIDAK_VALID, dapat: %v", err)
	}

	// 5. Tutup proyek berhasil jika tidak ada penugasan aktif
	repo.penugasanAktif[prj.KodeProyek] = false
	ditutup, err := svc.TutupProyek(ctx, PeranKoordinator, prj.KodeProyek)
	if err != nil || ditutup.Status != StatusProyekDitutup || ditutup.SisaKuota != 0 {
		t.Fatalf("TutupProyek gagal: %v, %+v", err, ditutup)
	}
}

func TestProyekService_KatalogDanDetail(t *testing.T) {
	repo := newFakeProyekRepo()
	base := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)
	svc := NewProyekService(repo, func() time.Time { return base })
	ctx := context.Background()

	repo.proyek["PRJ-001"] = &ProyekRecord{
		KodeProyek: "PRJ-001", KodeMitra: "MTR-001", NamaMitra: "PT Nusantara Digital",
		Judul: "Beta Logistik", Deskripsi: "Sistem manajemen logistik gudang memakai Go dan React.",
		Teknologi: []string{"go", "react"}, Status: StatusProyekTerbit, DibuatPada: base.Add(time.Hour),
	}
	repo.proyek["PRJ-002"] = &ProyekRecord{
		KodeProyek: "PRJ-002", KodeMitra: "MTR-002", NamaMitra: "CV Karya Data",
		Judul: "Alpha Analitik", Deskripsi: "Dasbor analitik penjualan ritel memakai Python dan Postgres.",
		Teknologi: []string{"python", "postgresql"}, Status: StatusProyekPenuh, DibuatPada: base.Add(2 * time.Hour),
	}
	repo.proyek["PRJ-003"] = &ProyekRecord{
		KodeProyek: "PRJ-003", KodeMitra: "MTR-001", NamaMitra: "PT Nusantara Digital",
		Judul: "Draft Rahasia", Deskripsi: "Proyek internal yang masih draf dan belum boleh tayang.",
		Teknologi: []string{"go"}, Status: StatusProyekDraf, DibuatPada: base.Add(3 * time.Hour),
	}

	// 1. AC-1: Mahasiswa tidak melihat draf, hanya melihat terbit (sisa_kuota 1) & penuh (sisa_kuota 0)
	katMhs, err := svc.KatalogV1(ctx, PeranMahasiswa, "5025231001", FilterKatalogInput{Status: StatusProyekDraf})
	if err != nil {
		t.Fatalf("KatalogV1 mahasiswa gagal: %v", err)
	}
	if katMhs.Total != 2 {
		t.Fatalf("mahasiswa harus melihat tepat 2 proyek tayang, dapat: %d", katMhs.Total)
	}

	// Mahasiswa akses detail proyek draf -> 404
	_, err = svc.DetailProyek(ctx, PeranMahasiswa, "5025231001", "PRJ-003")
	if apiErr, ok := AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 404 {
		t.Fatalf("mahasiswa akses proyek draf harus 404, dapat: %v", err)
	}

	// 2. AC-2: Filter multi-teknologi dan kata kunci
	katFilter, err := svc.KatalogV1(ctx, PeranDosen, "DSN01", FilterKatalogInput{
		Teknologi: []string{"Go", "REACT"},
		KataKunci: "gudang",
		Urut:      UrutProyekJudul,
	})
	if err != nil || katFilter.Total != 1 || katFilter.Data[0].KodeProyek != "PRJ-001" {
		t.Fatalf("filter teknologi+q tidak sesuai: err=%v, hasil=%+v", err, katFilter)
	}

	// 3. Mitra hanya melihat proyek miliknya sendiri; minta kode_mitra lain dapat 0 hasil
	katMitra, err := svc.KatalogV1(ctx, PeranMitra, "MTR-001", FilterKatalogInput{})
	if err != nil || katMitra.Total != 2 {
		t.Fatalf("MTR-001 harus melihat 2 proyek miliknya (termasuk draf), dapat: %+v", katMitra)
	}
	katMitraLain, err := svc.KatalogV1(ctx, PeranMitra, "MTR-001", FilterKatalogInput{KodeMitra: "MTR-002"})
	if err != nil || katMitraLain.Total != 0 {
		t.Fatalf("MTR-001 filter MTR-002 harus 0, dapat: %+v", katMitraLain)
	}
	_, err = svc.DetailProyek(ctx, PeranMitra, "MTR-001", "PRJ-002")
	if apiErr, ok := AmbilErrorAPI(err); !ok || apiErr.StatusHTTP != 403 {
		t.Fatalf("MTR-001 buka detail PRJ milik MTR-002 harus 403, dapat: %v", err)
	}

	// 4. Koordinator bisa filter ?status=draf untuk antrean moderasi / draf
	katKoor, err := svc.KatalogV1(ctx, PeranKoordinator, "KOOR01", FilterKatalogInput{Status: StatusProyekDraf})
	if err != nil || katKoor.Total != 1 || katKoor.Data[0].KodeProyek != "PRJ-003" {
		t.Fatalf("koordinator filter status draf gagal: %+v", katKoor)
	}

	// 5. KatalogV2: mitra objek + tersedia boolean
	katV2, err := svc.KatalogV2(ctx, PeranMahasiswa, "5025231001", FilterKatalogInput{Urut: UrutProyekJudul})
	if err != nil || len(katV2.Data) != 2 {
		t.Fatalf("KatalogV2 gagal: err=%v, hasil=%+v", err, katV2)
	}
	if katV2.Data[0].KodeProyek != "PRJ-002" || katV2.Data[0].Tersedia != false || katV2.Data[0].Mitra.KodeMitra != "MTR-002" {
		t.Fatalf("item pertama v2 (PRJ-002 penuh) tidak sesuai: %+v", katV2.Data[0])
	}
	if katV2.Data[1].KodeProyek != "PRJ-001" || katV2.Data[1].Tersedia != true || katV2.Data[1].Mitra.Nama != "PT Nusantara Digital" {
		t.Fatalf("item kedua v2 (PRJ-001 terbit) tidak sesuai: %+v", katV2.Data[1])
	}
}
