package service

import (
	"context"
	"regexp"
	"sort"
	"time"
)

var reKodeProyek = regexp.MustCompile(`^PRJ-\d{4}-\d-\d{3}$`)

// BarisPenugasanMassal mewakili satu pasangan kelompok dan proyek dari CSV.
type BarisPenugasanMassal struct {
	NomorBaris   int
	KodeKelompok string
	KodeProyek   string
}

// InfoProyekMassal menyimpan status proyek yang sudah dikunci FOR UPDATE.
type InfoProyekMassal struct {
	KodeProyek string
	Status     string
}

// InfoKelompokMassal menyimpan keberadaan kelompok dan apakah sudah punya penugasan aktif.
type InfoKelompokMassal struct {
	KodeKelompok    string
	SudahDitugaskan bool
}

// AnggotaPenugasan adalah DTO anggota di dalam respons penugasan.
type AnggotaPenugasan struct {
	NRP      string  `json:"nrp,omitempty"`
	Nama     string  `json:"nama"`
	Angkatan *int16  `json:"angkatan,omitempty"`
	PeranTim *string `json:"peran_tim,omitempty"`
}

// PenugasanItem adalah DTO satu penugasan sesuai openapi.yaml.
type PenugasanItem struct {
	IDPenugasan   int64              `json:"id_penugasan"`
	KodeKelompok  string             `json:"kode_kelompok"`
	NamaKelompok  string             `json:"nama_kelompok"`
	Pembimbing    *string            `json:"pembimbing,omitempty"`
	KodeProyek    string             `json:"kode_proyek"`
	JudulProyek   string             `json:"judul_proyek"`
	KodeMitra     *string            `json:"kode_mitra,omitempty"`
	NamaMitra     *string            `json:"nama_mitra,omitempty"`
	Status        string             `json:"status"`
	Alasan        *string            `json:"alasan,omitempty"`
	DibuatPada    time.Time          `json:"dibuat_pada"`
	DiumumkanPada *time.Time         `json:"diumumkan_pada,omitempty"`
	Anggota       []AnggotaPenugasan `json:"anggota,omitempty"`
}

// HasilPenugasanMassal adalah respons 201 untuk POST /api/v1/penugasan/massal.
type HasilPenugasanMassal struct {
	JumlahDibuat int             `json:"jumlah_dibuat"`
	Penugasan    []PenugasanItem `json:"penugasan"`
}

// MassalTxRepository berisi operasi database di dalam satu transaksi penugasan massal.
type MassalTxRepository interface {
	KunciProyekBerurutan(ctx context.Context, daftarKodeProyek []string) (map[string]InfoProyekMassal, error)
	AmbilInfoKelompok(ctx context.Context, daftarKodeKelompok []string) (map[string]InfoKelompokMassal, error)
	SimpanPenugasanMassal(ctx context.Context, baris []BarisPenugasanMassal, idKoordinator int64, waktu time.Time) ([]PenugasanItem, error)
}

// MassalRepository membuka transaksi untuk penugasan massal.
type MassalRepository interface {
	JalankanTransaksiMassal(ctx context.Context, fn func(tx MassalTxRepository) error) error
}

// MassalService menangani M3-07 (penugasan massal via CSV secara all-or-nothing).
type MassalService struct {
	repo    MassalRepository
	nowFunc func() time.Time
}

// NewMassalService membuat MassalService baru.
func NewMassalService(repo MassalRepository, nowFunc func() time.Time) *MassalService {
	if nowFunc == nil {
		nowFunc = time.Now
	}
	return &MassalService{
		repo:    repo,
		nowFunc: nowFunc,
	}
}

// TugaskanMassal memvalidasi seluruh baris CSV lalu menyimpan semuanya dalam satu transaksi atau rollback semua.
func (s *MassalService) TugaskanMassal(ctx context.Context, idKoordinator int64, isiCSV []byte) (*HasilPenugasanMassal, error) {
	header, barisData, err := bacaCSV(isiCSV)
	if err != nil {
		return nil, err
	}

	if !punyaKolom(header, "kode_kelompok", "kode_proyek") {
		return nil, errValidasiGagal("Header CSV penugasan massal tidak sesuai", map[string]any{
			"header": "wajib memuat kode_kelompok dan kode_proyek",
		})
	}

	barisParsed := make([]BarisPenugasanMassal, 0, len(barisData))
	daftarKelompokUnik := map[string]bool{}
	daftarProyekUnik := map[string]bool{}

	for i, baris := range barisData {
		kodeKelompok := ambilKolom(header, baris, "kode_kelompok")
		kodeProyek := ambilKolom(header, baris, "kode_proyek")

		barisParsed = append(barisParsed, BarisPenugasanMassal{
			NomorBaris:   i + 2, // Baris 1 adalah header
			KodeKelompok: kodeKelompok,
			KodeProyek:   kodeProyek,
		})

		if reKodeKelompok.MatchString(kodeKelompok) {
			daftarKelompokUnik[kodeKelompok] = true
		}
		if reKodeProyek.MatchString(kodeProyek) {
			daftarProyekUnik[kodeProyek] = true
		}
	}

	kodeKelompokList := urutkanKunciMap(daftarKelompokUnik)
	kodeProyekList := urutkanKunciMap(daftarProyekUnik)

	var hasil *HasilPenugasanMassal

	err = s.repo.JalankanTransaksiMassal(ctx, func(tx MassalTxRepository) error {
		// Kunci semua baris proyek secara berurutan agar tidak deadlock dengan penugasan tunggal.
		infoProyek, err := tx.KunciProyekBerurutan(ctx, kodeProyekList)
		if err != nil {
			return err
		}

		infoKelompok, err := tx.AmbilInfoKelompok(ctx, kodeKelompokList)
		if err != nil {
			return err
		}

		// Validasi semua baris tanpa berhenti di error pertama.
		gagal := validasiSemuaBarisMassal(barisParsed, infoKelompok, infoProyek)
		if len(gagal) > 0 {
			return errValidasiGagal("Penugasan massal gagal, tidak ada data yang disimpan", map[string]any{
				"baris_gagal": gagal,
			})
		}

		items, err := tx.SimpanPenugasanMassal(ctx, barisParsed, idKoordinator, s.nowFunc())
		if err != nil {
			return err
		}

		hasil = &HasilPenugasanMassal{
			JumlahDibuat: len(items),
			Penugasan:    items,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return hasil, nil
}

func validasiSemuaBarisMassal(
	baris []BarisPenugasanMassal,
	infoKelompok map[string]InfoKelompokMassal,
	infoProyek map[string]InfoProyekMassal,
) []BarisGagalImpor {
	kelompokTerpakaiDiCSV := map[string]bool{}
	proyekTerpakaiDiCSV := map[string]bool{}
	gagal := []BarisGagalImpor{}

	for _, b := range baris {
		alasan := ""

		switch {
		case !reKodeKelompok.MatchString(b.KodeKelompok):
			alasan = "format kode_kelompok harus CP-TTTT-S-nn"
		case !reKodeProyek.MatchString(b.KodeProyek):
			alasan = "format kode_proyek harus PRJ-TTTT-S-nnn"
		case kelompokTerpakaiDiCSV[b.KodeKelompok]:
			alasan = "kode_kelompok ganda di berkas CSV"
		case proyekTerpakaiDiCSV[b.KodeProyek]:
			alasan = "kode_proyek ganda di berkas CSV"
		default:
			kel, kelAda := infoKelompok[b.KodeKelompok]
			prj, prjAda := infoProyek[b.KodeProyek]

			if !kelAda {
				alasan = "kode_kelompok tidak ditemukan"
			} else if kel.SudahDitugaskan {
				alasan = "kelompok sudah memiliki penugasan aktif"
			} else if !prjAda {
				alasan = "kode_proyek tidak ditemukan"
			} else if prj.Status == StatusProyekPenuh {
				alasan = "proyek sudah penuh"
			} else if prj.Status != StatusProyekTerbit {
				alasan = "proyek belum berstatus terbit"
			}
		}

		if alasan != "" {
			gagal = append(gagal, BarisGagalImpor{
				Baris:  b.NomorBaris,
				Alasan: alasan,
			})
			continue
		}

		kelompokTerpakaiDiCSV[b.KodeKelompok] = true
		proyekTerpakaiDiCSV[b.KodeProyek] = true
	}

	return gagal
}

func urutkanKunciMap(m map[string]bool) []string {
	hasil := make([]string, 0, len(m))
	for k := range m {
		hasil = append(hasil, k)
	}
	sort.Strings(hasil)
	return hasil
}
