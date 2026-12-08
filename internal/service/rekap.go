package service

import (
	"bytes"
	"context"
	"encoding/csv"
)

// KelompokBelumDitugaskan adalah ringkasan kelompok tanpa penugasan aktif untuk GET /api/v1/rekap.
type KelompokBelumDitugaskan struct {
	KodeKelompok string  `json:"kode_kelompok"`
	NamaKelompok string  `json:"nama_kelompok"`
	Pembimbing   *string `json:"pembimbing"`
}

// ProyekTersedia adalah ringkasan proyek berstatus terbit yang siap ditugaskan.
type ProyekTersedia struct {
	KodeProyek string `json:"kode_proyek"`
	Judul      string `json:"judul"`
	KodeMitra  string `json:"kode_mitra"`
}

// RekapResponse adalah respons endpoint GET /api/v1/rekap (M3-11).
type RekapResponse struct {
	KelompokBelumDitugaskan []KelompokBelumDitugaskan `json:"kelompok_belum_ditugaskan"`
	ProyekTersedia          []ProyekTersedia          `json:"proyek_tersedia"`
}

// BarisEksporPenugasan adalah satu pasangan penugasan aktif untuk ekspor CSV (M3-11).
type BarisEksporPenugasan struct {
	KodeKelompok string
	KodeProyek   string
}

// RekapRepository adalah kontrak penyimpanan database yang dipakai oleh RekapService.
type RekapRepository interface {
	DaftarKelompokBelumDitugaskan(ctx context.Context) ([]KelompokBelumDitugaskan, error)
	DaftarProyekTersedia(ctx context.Context) ([]ProyekTersedia, error)
	DaftarPenugasanAktifUntukEkspor(ctx context.Context) ([]BarisEksporPenugasan, error)
}

// RekapService menangani rekap koordinator dan ekspor CSV penugasan aktif (M3-11).
type RekapService struct {
	repo RekapRepository
}

// NewRekapService membuat instance RekapService baru.
func NewRekapService(repo RekapRepository) *RekapService {
	return &RekapService{repo: repo}
}

// AmbilRekap mengembalikan daftar kelompok belum ditugaskan dan proyek terbit yang masih tersedia.
func (s *RekapService) AmbilRekap(ctx context.Context, peran string) (*RekapResponse, error) {
	if peran != PeranKoordinator {
		return nil, errDilarang("Hanya koordinator yang dapat melihat rekap penugasan")
	}

	kelompok, err := s.repo.DaftarKelompokBelumDitugaskan(ctx)
	if err != nil {
		return nil, err
	}
	if kelompok == nil {
		kelompok = []KelompokBelumDitugaskan{}
	}

	proyek, err := s.repo.DaftarProyekTersedia(ctx)
	if err != nil {
		return nil, err
	}
	if proyek == nil {
		proyek = []ProyekTersedia{}
	}

	return &RekapResponse{
		KelompokBelumDitugaskan: kelompok,
		ProyekTersedia:          proyek,
	}, nil
}

// EksporPenugasanCSV menghasilkan isi CSV penugasan aktif dengan header kode_kelompok,kode_proyek.
func (s *RekapService) EksporPenugasanCSV(ctx context.Context, peran string) ([]byte, error) {
	if peran != PeranKoordinator {
		return nil, errDilarang("Hanya koordinator yang dapat mengekspor penugasan")
	}

	baris, err := s.repo.DaftarPenugasanAktifUntukEkspor(ctx)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	if err := writer.Write([]string{"kode_kelompok", "kode_proyek"}); err != nil {
		return nil, err
	}
	for _, b := range baris {
		if err := writer.Write([]string{b.KodeKelompok, b.KodeProyek}); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
