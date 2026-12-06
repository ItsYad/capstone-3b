package service

import (
	"context"
	"strings"
	"time"
)

// Konstanta status penugasan, status proyek, dan aksi riwayat sesuai Kamus Data Bersama.
const (
	StatusPenugasanDraf       = "draf"
	StatusPenugasanDiumumkan  = "diumumkan"
	StatusPenugasanDibatalkan = "dibatalkan"

	StatusProyekTerbit = "terbit"
	StatusProyekPenuh  = "penuh"

	AksiRiwayatBuat    = "buat"
	AksiRiwayatPindah  = "pindah"
	AksiRiwayatBatal   = "batal"
	AksiRiwayatUmumkan = "umumkan"
)

// InfoKelompok menyimpan ringkasan kelompok yang dibutuhkan validasi penugasan.
type InfoKelompok struct {
	KodeKelompok string
	NamaKelompok string
	Pembimbing   *string
}

// InfoProyek menyimpan ringkasan proyek yang dibutuhkan validasi penugasan.
type InfoProyek struct {
	KodeProyek string
	Judul      string
	KodeMitra  *string
	NamaMitra  *string
	Status     string
}

// AnggotaPenugasan adalah data anggota kelompok pada PenugasanItem.
type AnggotaPenugasan struct {
	NRP      string  `json:"nrp,omitempty"`
	Nama     string  `json:"nama"`
	Angkatan *int16  `json:"angkatan"`
	PeranTim *string `json:"peran_tim"`
}

// PenugasanItem adalah representasi satu penugasan sesuai skema OpenAPI PenugasanItem.
type PenugasanItem struct {
	IDPenugasan   int64              `json:"id_penugasan"`
	KodeKelompok  string             `json:"kode_kelompok"`
	NamaKelompok  string             `json:"nama_kelompok"`
	Pembimbing    *string            `json:"pembimbing"`
	KodeProyek    string             `json:"kode_proyek"`
	JudulProyek   string             `json:"judul_proyek"`
	KodeMitra     *string            `json:"kode_mitra"`
	NamaMitra     *string            `json:"nama_mitra"`
	Status        string             `json:"status"`
	Alasan        *string            `json:"alasan"`
	DibuatPada    time.Time          `json:"dibuat_pada"`
	DiumumkanPada *time.Time         `json:"diumumkan_pada"`
	Anggota       []AnggotaPenugasan `json:"anggota"`
}

// UmumkanResponse adalah respons sukses untuk POST /api/v1/penugasan/umumkan.
type UmumkanResponse struct {
	JumlahDiumumkan int       `json:"jumlah_diumumkan"`
	DiumumkanPada   time.Time `json:"diumumkan_pada"`
}

// RiwayatPenugasanItem adalah satu entri log audit perubahan penugasan (M3-10).
type RiwayatPenugasanItem struct {
	IDRiwayat      int64     `json:"id_riwayat"`
	IDPenugasan    int64     `json:"id_penugasan"`
	Aksi           string    `json:"aksi"`
	DariKodeProyek *string   `json:"dari_kode_proyek"`
	KeKodeProyek   *string   `json:"ke_kode_proyek"`
	Alasan         *string   `json:"alasan"`
	Oleh           string    `json:"oleh"`
	Waktu          time.Time `json:"waktu"`
}

// DaftarRiwayatPenugasan adalah respons paginasi datar untuk GET /api/v1/penugasan/riwayat.
type DaftarRiwayatPenugasan struct {
	Data       []RiwayatPenugasanItem `json:"data"`
	Halaman    int                    `json:"halaman"`
	PerHalaman int                    `json:"per_halaman"`
	Total      int                    `json:"total"`
}

// InputBuatPenugasan berisi parameter pembuatan penugasan tunggal baru.
type InputBuatPenugasan struct {
	KodeKelompok string
	KodeProyek   string
	Oleh         string
	Waktu        time.Time
}

// InputPindahPenugasan berisi parameter pemindahan penugasan ke proyek tujuan.
type InputPindahPenugasan struct {
	IDPenugasan    int64
	DariKodeProyek string
	KeKodeProyek   string
	Alasan         string
	Oleh           string
	Waktu          time.Time
}

// InputBatalPenugasan berisi parameter pembatalan penugasan.
type InputBatalPenugasan struct {
	IDPenugasan int64
	KodeProyek  string
	Alasan      string
	Oleh        string
	Waktu       time.Time
}

// PenugasanRepository adalah kontrak penyimpanan database yang dipakai PenugasanService.
// Implementasi SQL konkret (dengan transaksi & penguncian baris) diinjeksi dari layer repo.
type PenugasanRepository interface {
	CariKelompokByKode(ctx context.Context, kodeKelompok string) (*InfoKelompok, error)
	CariProyekByKode(ctx context.Context, kodeProyek string) (*InfoProyek, error)
	CekKelompokPunyaPenugasanAktif(ctx context.Context, kodeKelompok string) (bool, error)
	CariPenugasanByID(ctx context.Context, idPenugasan int64) (*PenugasanItem, error)

	BuatPenugasan(ctx context.Context, input InputBuatPenugasan) (*PenugasanItem, error)
	PindahPenugasan(ctx context.Context, input InputPindahPenugasan) (*PenugasanItem, error)
	BatalPenugasan(ctx context.Context, input InputBatalPenugasan) (*PenugasanItem, error)
	UmumkanSemuaDraf(ctx context.Context, oleh string, waktu time.Time) (int, error)
	DaftarRiwayat(ctx context.Context, halaman, perHalaman int) ([]RiwayatPenugasanItem, int, error)
}

// PenugasanService menangani penugasan tunggal (M3-05), pindah & batal (M3-06),
// pengumuman (M3-08), dan riwayat penugasan (M3-10).
type PenugasanService struct {
	repo    PenugasanRepository
	nowFunc func() time.Time
}

// NewPenugasanService membuat instance PenugasanService baru.
func NewPenugasanService(repo PenugasanRepository, nowFunc func() time.Time) *PenugasanService {
	if nowFunc == nil {
		nowFunc = time.Now
	}
	return &PenugasanService{
		repo:    repo,
		nowFunc: nowFunc,
	}
}

// BuatPenugasan menugaskan satu kelompok ke proyek terbit dengan status awal draf (M3-05).
func (s *PenugasanService) BuatPenugasan(ctx context.Context, oleh, kodeKelompok, kodeProyek string) (*PenugasanItem, error) {
	kodeKelompok = strings.TrimSpace(kodeKelompok)
	kodeProyek = strings.TrimSpace(kodeProyek)

	detail := map[string]any{}
	if kodeKelompok == "" {
		detail["kode_kelompok"] = "kode_kelompok wajib diisi"
	}
	if kodeProyek == "" {
		detail["kode_proyek"] = "kode_proyek wajib diisi"
	}
	if len(detail) > 0 {
		return nil, errValidasiGagal("Data penugasan tidak lengkap", detail)
	}

	kelompok, err := s.repo.CariKelompokByKode(ctx, kodeKelompok)
	if err != nil {
		return nil, err
	}
	if kelompok == nil {
		return nil, errTidakDitemukan("Kelompok tidak ditemukan")
	}

	proyek, err := s.repo.CariProyekByKode(ctx, kodeProyek)
	if err != nil {
		return nil, err
	}
	if proyek == nil {
		return nil, errTidakDitemukan("Proyek tidak ditemukan")
	}

	sudahDitugaskan, err := s.repo.CekKelompokPunyaPenugasanAktif(ctx, kodeKelompok)
	if err != nil {
		return nil, err
	}
	if sudahDitugaskan {
		return nil, errKonflik(KodeKelompokSudahDitugaskan, "Kelompok sudah memiliki penugasan aktif")
	}

	if err := validasiProyekTersedia(proyek); err != nil {
		return nil, err
	}

	item, err := s.repo.BuatPenugasan(ctx, InputBuatPenugasan{
		KodeKelompok: kodeKelompok,
		KodeProyek:   kodeProyek,
		Oleh:         strings.TrimSpace(oleh),
		Waktu:        s.nowFunc(),
	})
	if err != nil {
		return nil, err
	}
	if item.Anggota == nil {
		item.Anggota = []AnggotaPenugasan{}
	}
	return item, nil
}

// PindahPenugasan membatalkan penugasan lama, mengembalikan kuota proyek asal,
// dan membuat penugasan draf baru di proyek tujuan dengan alasan (M3-06).
func (s *PenugasanService) PindahPenugasan(ctx context.Context, oleh string, idPenugasan int64, keKodeProyek, alasan string) (*PenugasanItem, error) {
	keKodeProyek = strings.TrimSpace(keKodeProyek)
	alasan = strings.TrimSpace(alasan)

	detail := map[string]any{}
	if idPenugasan <= 0 {
		detail["id_penugasan"] = "id_penugasan harus lebih dari 0"
	}
	if keKodeProyek == "" {
		detail["ke_kode_proyek"] = "ke_kode_proyek wajib diisi"
	}
	if alasan == "" {
		detail["alasan"] = "alasan wajib diisi"
	}
	if len(detail) > 0 {
		return nil, errValidasiGagal("Data pemindahan penugasan tidak valid", detail)
	}

	lama, err := s.repo.CariPenugasanByID(ctx, idPenugasan)
	if err != nil {
		return nil, err
	}
	if lama == nil {
		return nil, errTidakDitemukan("Penugasan tidak ditemukan")
	}

	if lama.Status == StatusPenugasanDibatalkan {
		return nil, errKonflik(KodeStatusTidakValid, "Penugasan yang sudah dibatalkan tidak dapat dipindahkan")
	}

	if lama.KodeProyek == keKodeProyek {
		return nil, errValidasiGagal("Proyek tujuan tidak valid", map[string]any{
			"ke_kode_proyek": "proyek tujuan harus berbeda dari proyek saat ini",
		})
	}

	proyekTujuan, err := s.repo.CariProyekByKode(ctx, keKodeProyek)
	if err != nil {
		return nil, err
	}
	if proyekTujuan == nil {
		return nil, errTidakDitemukan("Proyek tujuan tidak ditemukan")
	}

	if err := validasiProyekTersedia(proyekTujuan); err != nil {
		return nil, err
	}

	item, err := s.repo.PindahPenugasan(ctx, InputPindahPenugasan{
		IDPenugasan:    idPenugasan,
		DariKodeProyek: lama.KodeProyek,
		KeKodeProyek:   keKodeProyek,
		Alasan:         alasan,
		Oleh:           strings.TrimSpace(oleh),
		Waktu:          s.nowFunc(),
	})
	if err != nil {
		return nil, err
	}
	if item.Anggota == nil {
		item.Anggota = []AnggotaPenugasan{}
	}
	return item, nil
}

// BatalPenugasan membatalkan penugasan aktif dengan alasan dan mengembalikan status proyek menjadi terbit (M3-06).
func (s *PenugasanService) BatalPenugasan(ctx context.Context, oleh string, idPenugasan int64, alasan string) (*PenugasanItem, error) {
	alasan = strings.TrimSpace(alasan)

	detail := map[string]any{}
	if idPenugasan <= 0 {
		detail["id_penugasan"] = "id_penugasan harus lebih dari 0"
	}
	if alasan == "" {
		detail["alasan"] = "alasan wajib diisi"
	}
	if len(detail) > 0 {
		return nil, errValidasiGagal("Data pembatalan penugasan tidak valid", detail)
	}

	ada, err := s.repo.CariPenugasanByID(ctx, idPenugasan)
	if err != nil {
		return nil, err
	}
	if ada == nil {
		return nil, errTidakDitemukan("Penugasan tidak ditemukan")
	}

	if ada.Status == StatusPenugasanDibatalkan {
		return nil, errKonflik(KodeStatusTidakValid, "Penugasan sudah dibatalkan sebelumnya")
	}

	item, err := s.repo.BatalPenugasan(ctx, InputBatalPenugasan{
		IDPenugasan: idPenugasan,
		KodeProyek:  ada.KodeProyek,
		Alasan:      alasan,
		Oleh:        strings.TrimSpace(oleh),
		Waktu:       s.nowFunc(),
	})
	if err != nil {
		return nil, err
	}
	if item.Anggota == nil {
		item.Anggota = []AnggotaPenugasan{}
	}
	return item, nil
}

// UmumkanPenugasan mengubah semua penugasan berstatus draf menjadi diumumkan sekaligus (M3-08).
func (s *PenugasanService) UmumkanPenugasan(ctx context.Context, oleh string) (*UmumkanResponse, error) {
	sekarang := s.nowFunc()
	jumlah, err := s.repo.UmumkanSemuaDraf(ctx, strings.TrimSpace(oleh), sekarang)
	if err != nil {
		return nil, err
	}
	if jumlah == 0 {
		return nil, errKonflik(KodeTidakAdaPenugasan, "Tidak ada penugasan draf untuk diumumkan")
	}

	return &UmumkanResponse{
		JumlahDiumumkan: jumlah,
		DiumumkanPada:   sekarang,
	}, nil
}

// DaftarRiwayat mengambil daftar riwayat perubahan penugasan dengan paginasi datar (M3-10).
func (s *PenugasanService) DaftarRiwayat(ctx context.Context, halaman, perHalaman int) (*DaftarRiwayatPenugasan, error) {
	if halaman == 0 {
		halaman = 1
	}
	if perHalaman == 0 {
		perHalaman = 20
	}

	detail := map[string]any{}
	if halaman < 1 {
		detail["halaman"] = "halaman minimal 1"
	}
	if perHalaman < 1 || perHalaman > 100 {
		detail["per_halaman"] = "per_halaman harus antara 1 dan 100"
	}
	if len(detail) > 0 {
		return nil, errValidasiGagal("Parameter paginasi tidak valid", detail)
	}

	data, total, err := s.repo.DaftarRiwayat(ctx, halaman, perHalaman)
	if err != nil {
		return nil, err
	}
	if data == nil {
		data = []RiwayatPenugasanItem{}
	}

	return &DaftarRiwayatPenugasan{
		Data:       data,
		Halaman:    halaman,
		PerHalaman: perHalaman,
		Total:      total,
	}, nil
}

func validasiProyekTersedia(proyek *InfoProyek) error {
	if proyek.Status == StatusProyekPenuh {
		return errKonflik(KodeKuotaHabis, "Kuota proyek sudah penuh")
	}
	if proyek.Status != StatusProyekTerbit {
		return errKonflik(KodeProyekBelumTerbit, "Proyek belum berstatus terbit")
	}
	return nil
}
