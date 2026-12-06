package service

import (
	"context"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// fakeImporRepo menyimpan data di map sebagai pengganti database saat unit test.
type fakeImporRepo struct {
	pengguna map[string]Pengguna
	mitra    map[string]DataMitraImpor
	kelompok map[string]DataKelompokImpor
	anggota  map[string]DataAnggotaImpor
}

func baruFakeImporRepo() *fakeImporRepo {
	return &fakeImporRepo{
		pengguna: make(map[string]Pengguna),
		mitra:    make(map[string]DataMitraImpor),
		kelompok: make(map[string]DataKelompokImpor),
		anggota:  make(map[string]DataAnggotaImpor),
	}
}

func (f *fakeImporRepo) CariPenggunaByIdentitas(ctx context.Context, identitas string) (*Pengguna, error) {
	p, ok := f.pengguna[identitas]
	if !ok {
		return nil, nil
	}
	return &p, nil
}

func (f *fakeImporRepo) SimpanPengguna(ctx context.Context, pengguna Pengguna) error {
	f.pengguna[pengguna.Identitas] = pengguna
	return nil
}

func (f *fakeImporRepo) SimpanMitra(ctx context.Context, mitra DataMitraImpor) error {
	f.mitra[mitra.KodeMitra] = mitra
	f.pengguna[mitra.KodeMitra] = Pengguna{
		Identitas:     mitra.KodeMitra,
		Nama:          mitra.Nama,
		Email:         mitra.KontakEmail,
		Peran:         PeranMitra,
		KataSandiHash: mitra.KataSandiHash,
	}
	return nil
}

func (f *fakeImporRepo) SimpanKelompok(ctx context.Context, kelompok DataKelompokImpor) error {
	f.kelompok[kelompok.KodeKelompok] = kelompok
	return nil
}

func (f *fakeImporRepo) CekKelompokAda(ctx context.Context, kodeKelompok string) (bool, error) {
	_, ok := f.kelompok[kodeKelompok]
	return ok, nil
}

func (f *fakeImporRepo) SimpanAnggotaKelompok(ctx context.Context, anggota DataAnggotaImpor) error {
	kunci := anggota.KodeKelompok + "|" + anggota.NRP
	f.anggota[kunci] = anggota
	return nil
}

func TestImporPengguna_Parsial42Baris2RusakDanIdempoten(t *testing.T) {
	repo := baruFakeImporRepo()
	svc := NewImporService(repo)
	svc.bcryptCost = bcrypt.MinCost

	// Meniru skenario uji-galat/mahasiswa_42_baris_2_rusak.csv:
	// header baris 1, baris 8 NRP 9 digit, baris 24 email tidak sah.
	csvData := strings.Join([]string{
		"nrp,nama,email,angkatan,ipk",
		"5025219273,Galih Hidayat,galih.hidayat.273@student.its.test,2021,2.05",
		"5025229205,Ilham Puspita,ilham.puspita.205@student.its.test,2022,2.67",
		"5025239012,Raka Puspita,raka.puspita.012@student.its.test,2023,3.16",
		"5025239029,Oki Maharani,oki.maharani.029@student.its.test,2023,3.29",
		"5025239030,Gita Febriani,gita.febriani.030@student.its.test,2023,3.58",
		"5025239055,Yoga Kusuma,yoga.kusuma.055@student.its.test,2023,2.83",
		"502523911,Hafidz Anindita,hafidz.anindita.112@student.its.test,2023,3.92",
		"5025239072,Wulan Pratama,wulan.pratama.072@student.its.test,2023,2.55",
		"5025239083,Jati Damayanti,jati.damayanti.083@student.its.test,2023,3.47",
		"5025239088,Intan Damayanti,intan.damayanti.088@student.its.test,2023,3.72",
		"5025239126,Ulya Mahendra,ulya.mahendra.126@student.its.test,2023,3.88",
		"5025239140,Kevin Ramadhan,kevin.ramadhan.140@student.its.test,2023,3.32",
		"5025239160,Nurul Mahendra,nurul.mahendra.160@student.its.test,2023,3.70",
		"5025239165,Nadia Wardhana,nadia.wardhana.165@student.its.test,2023,3.23",
		"5025239195,Kemal Kusuma,kemal.kusuma.195@student.its.test,2023,3.67",
		"5025239197,Elang Wardhana,elang.wardhana.197@student.its.test,2023,3.23",
		"5025239198,Jihan Anindita,jihan.anindita.198@student.its.test,2023,3.74",
		"5025239209,Mahesa Ramadhan,mahesa.ramadhan.209@student.its.test,2023,3.70",
		"5025239227,Prasetya Syahputra,prasetya.syahputra.227@student.its.test,2023,3.45",
		"5025239232,Vino Larasati,vino.larasati.232@student.its.test,2023,3.30",
		"5025239233,Fitri Firmansyah,fitri.firmansyah.233@student.its.test,2023,3.83",
		"5025239237,Laras Wardhana,laras.wardhana.237@student.its.test,2023,2.97",
		"5025239047,Fajar Prakoso,bukan-email,2023,2.97",
		"5025239239,Arga Santoso,arga.santoso.239@student.its.test,2023,3.46",
		"5025239252,Nabila Kartika,nabila.kartika.252@student.its.test,2023,3.27",
		"5025239258,Sekar Anindita,sekar.anindita.258@student.its.test,2023,3.75",
		"5025239262,Mirza Syahputra,mirza.syahputra.262@student.its.test,2023,3.59",
		"5025239269,Zahira Utami,zahira.utami.269@student.its.test,2023,2.79",
		"5025239284,Aurelia Paramitha,aurelia.paramitha.284@student.its.test,2023,3.61",
		"5025239291,Bening Anindita,bening.anindita.291@student.its.test,2023,3.92",
		"5025239296,Salsabila Rahmawati,salsabila.rahmawati.296@student.its.test,2023,3.15",
		"5025239300,Lintang Ma'ruf Hakim,lintang.hakim.300@student.its.test,2023,3.66",
		"5025239303,Qonita Saraswati,qonita.saraswati.303@student.its.test,2023,3.73",
		"5025239305,Rara Santoso,rara.santoso.305@student.its.test,2023,3.17",
		"5025239307,Rizal Maharani,rizal.maharani.307@student.its.test,2023,2.65",
		"5025239312,Hanum Kusuma,hanum.kusuma.312@student.its.test,2023,3.49",
		"5025239317,Taufan Mahendra,taufan.mahendra.317@student.its.test,2023,3.75",
		"5025239320,Citra Prakoso,citra.prakoso.320@student.its.test,2023,2.71",
		"5025239342,Satria Kartika,satria.kartika.342@student.its.test,2023,3.64",
		"5025239344,Putri Utami,putri.utami.344@student.its.test,2023,3.27",
		"5025239362,Kirana Nur'aini Pratama,kirana.pratama.362@student.its.test,2023,3.98",
		"5025239369,Dimas Firmansyah,dimas.firmansyah.369@student.its.test,2023,3.09",
	}, "\n")

	laporan, err := svc.ImporPengguna(context.Background(), []byte(csvData))
	if err != nil {
		t.Fatalf("ImporPengguna gagal: %v", err)
	}
	if laporan.Diproses != 42 || laporan.Berhasil != 40 || len(laporan.Gagal) != 2 {
		t.Fatalf("hasil impor tidak sesuai: %+v", laporan)
	}
	if laporan.Gagal[0].Baris != 8 || laporan.Gagal[1].Baris != 24 {
		t.Fatalf("nomor baris gagal harus 8 dan 24, dapat: %+v", laporan.Gagal)
	}

	// Impor ulang berkas yang sama (idempoten): jumlah di repository tetap 40
	_, err = svc.ImporPengguna(context.Background(), []byte(csvData))
	if err != nil {
		t.Fatalf("ImporPengguna ulang gagal: %v", err)
	}
	if len(repo.pengguna) != 40 {
		t.Fatalf("jumlah pengguna harus tetap 40 setelah impor ulang, dapat %d", len(repo.pengguna))
	}
}

func TestImporPengguna_DosenDenganKomaDalamKutipan(t *testing.T) {
	repo := baruFakeImporRepo()
	svc := NewImporService(repo)
	svc.bcryptCost = bcrypt.MinCost

	csvDosen := strings.Join([]string{
		"kode_dosen,nama,email",
		`RWS,"Dr. Ratna Widyasari, S.Kom., M.Kom.",rws@if.its.test`,
		`HPR,"Hendra Prasetyo, S.T., M.T.",hpr@if.its.test`,
	}, "\n")

	laporan, err := svc.ImporPengguna(context.Background(), []byte(csvDosen))
	if err != nil {
		t.Fatalf("ImporPengguna dosen gagal: %v", err)
	}
	if laporan.Diproses != 2 || laporan.Berhasil != 2 || len(laporan.Gagal) != 0 {
		t.Fatalf("hasil impor dosen tidak sesuai: %+v", laporan)
	}
	if repo.pengguna["RWS"].Nama != "Dr. Ratna Widyasari, S.Kom., M.Kom." {
		t.Fatalf("nama dosen terpotong koma: %q", repo.pengguna["RWS"].Nama)
	}
}

func TestImporMitraKelompokDanAnggota(t *testing.T) {
	repo := baruFakeImporRepo()
	svc := NewImporService(repo)
	svc.bcryptCost = bcrypt.MinCost
	ctx := context.Background()

	// Seed pengguna dosen dan mahasiswa terlebih dahulu
	_, err := svc.ImporPengguna(ctx, []byte("identitas,nama,email,peran\nRWS,Ratna,rws@if.its.test,dosen\n5025239233,Fitri,fitri@student.its.test,mahasiswa\n"))
	if err != nil {
		t.Fatalf("seed pengguna gagal: %v", err)
	}

	// 1. Impor mitra (1 sah, 1 kode salah)
	lapMitra, err := svc.ImporMitra(ctx, []byte("kode_mitra,nama,kontak_email\nMTR-001,Bank Arta,capstone@arta.test\nSALAH,Mitra Salah,salah@arta.test\n"))
	if err != nil {
		t.Fatalf("ImporMitra gagal: %v", err)
	}
	if lapMitra.Diproses != 2 || lapMitra.Berhasil != 1 || len(lapMitra.Gagal) != 1 || lapMitra.Gagal[0].Baris != 3 {
		t.Fatalf("hasil impor mitra tidak sesuai: %+v", lapMitra)
	}

	// 2. Impor kelompok (pembimbing RWS sah, pembimbing bukan dosen ditolak)
	lapKel, err := svc.ImporKelompok(ctx, []byte("kode_kelompok,nama,pembimbing\nCP-2026-1-01,Tim 01,RWS\nCP-2026-1-02,Tim 02,5025239233\n"))
	if err != nil {
		t.Fatalf("ImporKelompok gagal: %v", err)
	}
	if lapKel.Diproses != 2 || lapKel.Berhasil != 1 || len(lapKel.Gagal) != 1 || lapKel.Gagal[0].Baris != 3 {
		t.Fatalf("hasil impor kelompok tidak sesuai: %+v", lapKel)
	}

	// 3. Impor anggota tanpa kolom angkatan dan dengan angkatan tidak sah
	lapAnggota, err := svc.ImporAnggota(ctx, []byte("kode_kelompok,nrp,nama\nCP-2026-1-01,5025239233,Fitri\nCP-2026-1-01,5025239999,Tidak Ada\n"))
	if err != nil {
		t.Fatalf("ImporAnggota gagal: %v", err)
	}
	if lapAnggota.Diproses != 2 || lapAnggota.Berhasil != 1 || len(lapAnggota.Gagal) != 1 || lapAnggota.Gagal[0].Baris != 3 {
		t.Fatalf("hasil impor anggota tidak sesuai: %+v", lapAnggota)
	}

	// 4. Impor anggota dengan angkatan invalid (bukan 4 digit / di luar rentang)
	lapAngkatan, err := svc.ImporAnggota(ctx, []byte("kode_kelompok,nrp,angkatan\nCP-2026-1-01,5025239233,23\n"))
	if err != nil {
		t.Fatalf("ImporAnggota angkatan gagal: %v", err)
	}
	if lapAngkatan.Berhasil != 0 || len(lapAngkatan.Gagal) != 1 {
		t.Fatalf("angkatan 2 digit harus ditolak: %+v", lapAngkatan)
	}
}

func TestImpor_BatasUkuranDanKosong(t *testing.T) {
	svc := NewImporService(baruFakeImporRepo())
	ctx := context.Background()

	// File kosong -> 422 VALIDASI_GAGAL
	_, err := svc.ImporMitra(ctx, nil)
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 || apiErr.Kode != KodeValidasiGagal {
		t.Fatalf("file kosong harus 422 VALIDASI_GAGAL, dapat: %v", err)
	}

	// File > 1 MB -> 422 VALIDASI_GAGAL
	besar := make([]byte, batasUkuranCSV+1)
	for i := range besar {
		besar[i] = 'a'
	}
	_, err = svc.ImporMitra(ctx, besar)
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 || apiErr.Kode != KodeValidasiGagal {
		t.Fatalf("file > 1MB harus 422 VALIDASI_GAGAL, dapat: %v", err)
	}
}
