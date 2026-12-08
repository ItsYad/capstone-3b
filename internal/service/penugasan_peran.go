package service

import (
	"context"
	"strings"
)

// FilterPenugasan adalah kriteria pengambilan penugasan oleh repository sesuai peran pemanggil.
type FilterPenugasan struct {
	Peran      string
	Identitas  string
	Status     string
	Halaman    int
	PerHalaman int
}

// DaftarPenugasan adalah respons daftar berpaginasi untuk GET /api/v1/penugasan.
type DaftarPenugasan struct {
	Data       []PenugasanItem `json:"data"`
	Halaman    int             `json:"halaman"`
	PerHalaman int             `json:"per_halaman"`
	Total      int             `json:"total"`
}

// PenugasanPeranRepository mengambil daftar penugasan yang sudah difilter kepemilikannya dari database.
type PenugasanPeranRepository interface {
	AmbilPenugasanUntukPeran(ctx context.Context, filter FilterPenugasan) ([]PenugasanItem, int, error)
}

// PenugasanPeranService menangani tampilan penugasan sesuai hak akses peran (M3-09).
type PenugasanPeranService struct {
	repo PenugasanPeranRepository
}

// NewPenugasanPeranService membuat PenugasanPeranService baru.
func NewPenugasanPeranService(repo PenugasanPeranRepository) *PenugasanPeranService {
	return &PenugasanPeranService{repo: repo}
}

// DaftarPenugasan mengambil daftar penugasan sesuai peran pemanggil dari JWT.
// - mahasiswa: hanya penugasan diumumkan untuk kelompoknya sendiri
// - dosen: hanya penugasan diumumkan untuk kelompok bimbingannya
// - mitra: hanya penugasan diumumkan pada proyek miliknya (anggota tanpa NRP & peran_tim)
// - koordinator: semua penugasan, boleh memakai filter status opsional
func (s *PenugasanPeranService) DaftarPenugasan(
	ctx context.Context,
	pemanggil *KlaimPengguna,
	statusFilter string,
	halaman int,
	perHalaman int,
) (*DaftarPenugasan, error) {
	if pemanggil == nil {
		return nil, errTidakTerautentikasi("Pengguna belum terautentikasi")
	}

	hal, perHal, err := parsePaginasi(halaman, perHalaman)
	if err != nil {
		return nil, err
	}

	statusBersih := strings.TrimSpace(strings.ToLower(statusFilter))
	if pemanggil.Peran == PeranKoordinator {
		if statusBersih != "" &&
			statusBersih != StatusPenugasanDraf &&
			statusBersih != StatusPenugasanDiumumkan &&
			statusBersih != StatusPenugasanDibatalkan {
			return nil, errValidasiGagal("Filter status penugasan tidak valid", map[string]any{
				"status": "harus draf, diumumkan, atau dibatalkan",
			})
		}
	} else {
		// Peran selain koordinator tidak pernah boleh melihat penugasan draf atau dibatalkan.
		statusBersih = StatusPenugasanDiumumkan
	}

	items, total, err := s.repo.AmbilPenugasanUntukPeran(ctx, FilterPenugasan{
		Peran:      pemanggil.Peran,
		Identitas:  pemanggil.Identitas,
		Status:     statusBersih,
		Halaman:    hal,
		PerHalaman: perHal,
	})
	if err != nil {
		return nil, err
	}

	if items == nil {
		items = []PenugasanItem{}
	}

	// Lapisan pengaman ekstra: pastikan data sensitif mahasiswa tidak pernah terkirim ke mitra.
	if pemanggil.Peran == PeranMitra {
		for i := range items {
			items[i].Pembimbing = nil
			items[i].Alasan = nil
			for j := range items[i].Anggota {
				items[i].Anggota[j].NRP = ""
				items[i].Anggota[j].PeranTim = nil
			}
		}
	}

	return &DaftarPenugasan{
		Data:       items,
		Halaman:    hal,
		PerHalaman: perHal,
		Total:      total,
	}, nil
}
