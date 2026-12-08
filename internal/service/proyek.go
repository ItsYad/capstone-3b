package service

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Konstanta status proyek tambahan, keputusan moderasi, dan pengurutan katalog.
// StatusProyekTerbit dan StatusProyekPenuh sudah didefinisikan di penugasan.go.
const (
	StatusProyekDraf     = "draf"
	StatusProyekDiajukan = "diajukan"
	StatusProyekDitolak  = "ditolak"
	StatusProyekDitutup  = "ditutup"

	KeputusanTerbitkan = "terbitkan"
	KeputusanTolak     = "tolak"

	UrutProyekTerbaru = "terbaru"
	UrutProyekJudul   = "judul"
)

var reKodeProyek = regexp.MustCompile(`^[A-Za-z0-9_-]{3,20}$`)

// ProyekRecord adalah representasi baris proyek beserta nama mitra dari repository.
type ProyekRecord struct {
	KodeProyek      string
	KodeMitra       string
	NamaMitra       string
	Judul           string
	Deskripsi       string
	KebutuhanTim    *string
	Teknologi       []string
	Status          string
	AlasanPenolakan *string
	DibuatPada      time.Time
}

// ProyekV1 adalah respons proyek versi 1 sesuai skema OpenAPI ProyekV1.
type ProyekV1 struct {
	KodeProyek      string    `json:"kode_proyek"`
	KodeMitra       string    `json:"kode_mitra"`
	Mitra           string    `json:"mitra"`
	Judul           string    `json:"judul"`
	Deskripsi       string    `json:"deskripsi"`
	KebutuhanTim    *string   `json:"kebutuhan_tim"`
	Teknologi       []string  `json:"teknologi"`
	Status          string    `json:"status"`
	SisaKuota       int       `json:"sisa_kuota"`
	AlasanPenolakan *string   `json:"alasan_penolakan"`
	DibuatPada      time.Time `json:"dibuat_pada"`
}

// InfoMitraRingkas adalah objek mitra pada respons proyek versi 2 (jalur T7).
type InfoMitraRingkas struct {
	KodeMitra string `json:"kode_mitra"`
	Nama      string `json:"nama"`
}

// ProyekV2 adalah respons proyek versi 2 sesuai skema OpenAPI ProyekV2.
type ProyekV2 struct {
	KodeProyek      string           `json:"kode_proyek"`
	Mitra           InfoMitraRingkas `json:"mitra"`
	Judul           string           `json:"judul"`
	Deskripsi       string           `json:"deskripsi"`
	KebutuhanTim    *string          `json:"kebutuhan_tim"`
	Teknologi       []string         `json:"teknologi"`
	Status          string           `json:"status"`
	Tersedia        bool             `json:"tersedia"`
	AlasanPenolakan *string          `json:"alasan_penolakan"`
	DibuatPada      time.Time        `json:"dibuat_pada"`
}

// DaftarProyekV1 adalah respons paginasi datar katalog proyek v1.
type DaftarProyekV1 struct {
	Data       []ProyekV1 `json:"data"`
	Halaman    int        `json:"halaman"`
	PerHalaman int        `json:"per_halaman"`
	Total      int        `json:"total"`
}

// DaftarProyekV2 adalah respons paginasi datar katalog proyek v2.
type DaftarProyekV2 struct {
	Data       []ProyekV2 `json:"data"`
	Halaman    int        `json:"halaman"`
	PerHalaman int        `json:"per_halaman"`
	Total      int        `json:"total"`
}

// InputProyek adalah masukan tervalidasi untuk membuat atau mengubah proyek oleh mitra.
type InputProyek struct {
	Judul        string
	Deskripsi    string
	KebutuhanTim *string
	Teknologi    []string
}

// InputBuatProyek dikirim ke repository untuk menyimpan proyek draf baru.
type InputBuatProyek struct {
	KodeMitra    string
	Judul        string
	Deskripsi    string
	KebutuhanTim *string
	Teknologi    []string
	DibuatPada   time.Time
}

// InputUbahProyek dikirim ke repository untuk memperbarui isi proyek draf/ditolak.
type InputUbahProyek struct {
	KodeProyek   string
	Judul        string
	Deskripsi    string
	KebutuhanTim *string
	Teknologi    []string
}

// InputModerasiProyek dikirim ke repository untuk memperbarui status moderasi proyek.
type InputModerasiProyek struct {
	KodeProyek      string
	StatusBaru      string
	AlasanPenolakan *string
}

// FilterKatalogProyek berisi parameter tervalidasi untuk daftar katalog proyek.
type FilterKatalogProyek struct {
	Teknologi     []string
	KodeMitra     string
	KataKunci     string
	Urut          string
	DaftarStatus  []string
	Halaman       int
	PerHalaman    int
}

// ProyekRepository adalah kontrak penyimpanan database untuk fitur proyek, moderasi, dan katalog.
type ProyekRepository interface {
	BuatProyek(ctx context.Context, input InputBuatProyek) (*ProyekRecord, error)
	CariProyekLengkapByKode(ctx context.Context, kodeProyek string) (*ProyekRecord, error)
	UbahProyek(ctx context.Context, input InputUbahProyek) (*ProyekRecord, error)
	UbahStatusProyek(ctx context.Context, kodeProyek, statusBaru string, alasanPenolakan *string) (*ProyekRecord, error)
	CekProyekPunyaPenugasanAktif(ctx context.Context, kodeProyek string) (bool, error)
	DaftarProyek(ctx context.Context, filter FilterKatalogProyek) ([]ProyekRecord, int, error)
}

// ProyekService menangani aturan bisnis M3-02, M3-03, M3-04, dan TMB-01.
type ProyekService struct {
	repo    ProyekRepository
	nowFunc func() time.Time
}

// NewProyekService membuat instance ProyekService baru.
func NewProyekService(repo ProyekRepository, nowFunc func() time.Time) *ProyekService {
	if nowFunc == nil {
		nowFunc = time.Now
	}
	return &ProyekService{
		repo:    repo,
		nowFunc: nowFunc,
	}
}

// BuatProyek membuat proyek baru berstatus draf milik mitra pemanggil (M3-02).
func (s *ProyekService) BuatProyek(ctx context.Context, peran, identitasMitra string, req InputProyek) (*ProyekV1, error) {
	if peran != PeranMitra {
		return nil, errDilarang("Hanya mitra yang dapat membuat proyek")
	}

	bersih, err := validasiInputProyek(req)
	if err != nil {
		return nil, err
	}

	rec, err := s.repo.BuatProyek(ctx, InputBuatProyek{
		KodeMitra:    strings.TrimSpace(identitasMitra),
		Judul:        bersih.Judul,
		Deskripsi:    bersih.Deskripsi,
		KebutuhanTim: bersih.KebutuhanTim,
		Teknologi:    bersih.Teknologi,
		DibuatPada:   s.nowFunc(),
	})
	if err != nil {
		return nil, err
	}

	out := keProyekV1(*rec)
	return &out, nil
}

// UbahProyek memperbarui proyek milik mitra selama berstatus draf atau ditolak (M3-02).
func (s *ProyekService) UbahProyek(ctx context.Context, peran, identitasMitra, kodeProyek string, req InputProyek) (*ProyekV1, error) {
	if peran != PeranMitra {
		return nil, errDilarang("Hanya mitra yang dapat mengubah proyek")
	}

	kodeProyek, err := validasiKodeProyek(kodeProyek)
	if err != nil {
		return nil, err
	}

	bersih, err := validasiInputProyek(req)
	if err != nil {
		return nil, err
	}

	ada, err := s.cariProyekAtau404(ctx, kodeProyek)
	if err != nil {
		return nil, err
	}

	if err := CekPemilikProyek(peran, identitasMitra, ada.KodeMitra); err != nil {
		return nil, err
	}

	if ada.Status != StatusProyekDraf && ada.Status != StatusProyekDitolak {
		return nil, errKonflik(KodeStatusTidakValid, "Proyek hanya dapat diubah saat berstatus draf atau ditolak")
	}

	rec, err := s.repo.UbahProyek(ctx, InputUbahProyek{
		KodeProyek:   kodeProyek,
		Judul:        bersih.Judul,
		Deskripsi:    bersih.Deskripsi,
		KebutuhanTim: bersih.KebutuhanTim,
		Teknologi:    bersih.Teknologi,
	})
	if err != nil {
		return nil, err
	}

	out := keProyekV1(*rec)
	return &out, nil
}

// AjukanProyek mengubah status proyek milik mitra dari draf atau ditolak menjadi diajukan (M3-02).
func (s *ProyekService) AjukanProyek(ctx context.Context, peran, identitasMitra, kodeProyek string) (*ProyekV1, error) {
	if peran != PeranMitra {
		return nil, errDilarang("Hanya mitra yang dapat mengajukan proyek")
	}

	kodeProyek, err := validasiKodeProyek(kodeProyek)
	if err != nil {
		return nil, err
	}

	ada, err := s.cariProyekAtau404(ctx, kodeProyek)
	if err != nil {
		return nil, err
	}

	if err := CekPemilikProyek(peran, identitasMitra, ada.KodeMitra); err != nil {
		return nil, err
	}

	if ada.Status != StatusProyekDraf && ada.Status != StatusProyekDitolak {
		return nil, errKonflik(KodeStatusTidakValid, "Proyek hanya dapat diajukan dari status draf atau ditolak")
	}

	rec, err := s.repo.UbahStatusProyek(ctx, kodeProyek, StatusProyekDiajukan, nil)
	if err != nil {
		return nil, err
	}

	out := keProyekV1(*rec)
	return &out, nil
}

// ModerasiProyek menerbitkan atau menolak proyek yang berstatus diajukan (M3-03).
func (s *ProyekService) ModerasiProyek(ctx context.Context, peran, kodeProyek, keputusan string, alasanPenolakan *string) (*ProyekV1, error) {
	if peran != PeranKoordinator {
		return nil, errDilarang("Hanya koordinator yang dapat memoderasi proyek")
	}

	kodeProyek, err := validasiKodeProyek(kodeProyek)
	if err != nil {
		return nil, err
	}

	keputusan = strings.ToLower(strings.TrimSpace(keputusan))
	detail := map[string]any{}

	var statusBaru string
	var alasanBersih *string

	switch keputusan {
	case KeputusanTerbitkan:
		statusBaru = StatusProyekTerbit
	case KeputusanTolak:
		statusBaru = StatusProyekDitolak
		teksAlasan := ""
		if alasanPenolakan != nil {
			teksAlasan = strings.TrimSpace(*alasanPenolakan)
		}
		panjang := utf8.RuneCountInString(teksAlasan)
		if panjang < 10 || panjang > 500 {
			detail["alasan_penolakan"] = "alasan_penolakan wajib 10 sampai 500 karakter saat menolak proyek"
		} else {
			alasanBersih = &teksAlasan
		}
	default:
		detail["keputusan"] = "keputusan harus terbitkan atau tolak"
	}

	if len(detail) > 0 {
		return nil, errValidasiGagal("Data moderasi proyek tidak valid", detail)
	}

	ada, err := s.cariProyekAtau404(ctx, kodeProyek)
	if err != nil {
		return nil, err
	}

	if ada.Status != StatusProyekDiajukan {
		return nil, errKonflik(KodeStatusTidakValid, "Hanya proyek berstatus diajukan yang dapat dimoderasi")
	}

	rec, err := s.repo.UbahStatusProyek(ctx, kodeProyek, statusBaru, alasanBersih)
	if err != nil {
		return nil, err
	}

	out := keProyekV1(*rec)
	return &out, nil
}

// TutupProyek menutup proyek terbit yang belum memiliki penugasan aktif (TMB-01).
func (s *ProyekService) TutupProyek(ctx context.Context, peran, kodeProyek string) (*ProyekV1, error) {
	if peran != PeranKoordinator {
		return nil, errDilarang("Hanya koordinator yang dapat menutup proyek")
	}

	kodeProyek, err := validasiKodeProyek(kodeProyek)
	if err != nil {
		return nil, err
	}

	ada, err := s.cariProyekAtau404(ctx, kodeProyek)
	if err != nil {
		return nil, err
	}

	if ada.Status != StatusProyekTerbit {
		return nil, errKonflik(KodeStatusTidakValid, "Hanya proyek berstatus terbit tanpa penugasan aktif yang dapat ditutup")
	}

	punyaPenugasan, err := s.repo.CekProyekPunyaPenugasanAktif(ctx, kodeProyek)
	if err != nil {
		return nil, err
	}
	if punyaPenugasan {
		return nil, errKonflik(KodeStatusTidakValid, "Proyek memiliki penugasan aktif dan tidak dapat ditutup")
	}

	rec, err := s.repo.UbahStatusProyek(ctx, kodeProyek, StatusProyekDitutup, ada.AlasanPenolakan)
	if err != nil {
		return nil, err
	}

	out := keProyekV1(*rec)
	return &out, nil
}

// DetailProyek mengambil detail satu proyek dengan penegakan hak akses per peran (M3-04).
func (s *ProyekService) DetailProyek(ctx context.Context, peran, identitas, kodeProyek string) (*ProyekV1, error) {
	kodeProyek, err := validasiKodeProyek(kodeProyek)
	if err != nil {
		return nil, err
	}

	ada, err := s.cariProyekAtau404(ctx, kodeProyek)
	if err != nil {
		return nil, err
	}

	switch peran {
	case PeranKoordinator:
		// Koordinator dapat melihat proyek di seluruh status.
	case PeranMitra:
		if err := CekPemilikProyek(peran, identitas, ada.KodeMitra); err != nil {
			return nil, err
		}
	case PeranMahasiswa, PeranDosen:
		if !apakahProyekTayangDiKatalog(ada.Status) {
			return nil, errTidakDitemukan("Proyek tidak ditemukan")
		}
	default:
		return nil, errDilarang("Peran tidak memiliki akses ke proyek")
	}

	out := keProyekV1(*ada)
	return &out, nil
}

// KatalogV1 mengambil daftar proyek versi 1 sesuai peran pemanggil dan filter (M3-04).
func (s *ProyekService) KatalogV1(ctx context.Context, peran, identitas string, raw FilterKatalogInput) (*DaftarProyekV1, error) {
	records, halaman, perHalaman, total, err := s.ambilKatalog(ctx, peran, identitas, raw)
	if err != nil {
		return nil, err
	}

	data := make([]ProyekV1, 0, len(records))
	for _, rec := range records {
		data = append(data, keProyekV1(rec))
	}

	return &DaftarProyekV1{
		Data:       data,
		Halaman:    halaman,
		PerHalaman: perHalaman,
		Total:      total,
	}, nil
}

// KatalogV2 mengambil daftar proyek versi 2 dengan format mitra objek dan tersedia boolean (T7).
func (s *ProyekService) KatalogV2(ctx context.Context, peran, identitas string, raw FilterKatalogInput) (*DaftarProyekV2, error) {
	records, halaman, perHalaman, total, err := s.ambilKatalog(ctx, peran, identitas, raw)
	if err != nil {
		return nil, err
	}

	data := make([]ProyekV2, 0, len(records))
	for _, rec := range records {
		data = append(data, keProyekV2(rec))
	}

	return &DaftarProyekV2{
		Data:       data,
		Halaman:    halaman,
		PerHalaman: perHalaman,
		Total:      total,
	}, nil
}

// FilterKatalogInput berisi parameter mentah query string untuk katalog v1 dan v2.
type FilterKatalogInput struct {
	Teknologi  []string
	KodeMitra  string
	KataKunci  string
	Urut       string
	Status     string
	Halaman    int
	PerHalaman int
}

func (s *ProyekService) ambilKatalog(ctx context.Context, peran, identitas string, raw FilterKatalogInput) ([]ProyekRecord, int, int, int, error) {
	filter, kosong, err := validasiFilterKatalog(peran, identitas, raw)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	if kosong {
		return []ProyekRecord{}, filter.Halaman, filter.PerHalaman, 0, nil
	}

	records, total, err := s.repo.DaftarProyek(ctx, filter)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return records, filter.Halaman, filter.PerHalaman, total, nil
}

func (s *ProyekService) cariProyekAtau404(ctx context.Context, kodeProyek string) (*ProyekRecord, error) {
	ada, err := s.repo.CariProyekLengkapByKode(ctx, kodeProyek)
	if err != nil {
		return nil, err
	}
	if ada == nil {
		return nil, errTidakDitemukan("Proyek tidak ditemukan")
	}
	return ada, nil
}

func validasiKodeProyek(kodeProyek string) (string, error) {
	kodeProyek = strings.TrimSpace(kodeProyek)
	if !reKodeProyek.MatchString(kodeProyek) {
		return "", errValidasiGagal("Format kode_proyek tidak valid", map[string]any{
			"kode_proyek": "kode_proyek harus 3-20 karakter huruf, angka, '-' atau '_'",
		})
	}
	return kodeProyek, nil
}

func validasiInputProyek(req InputProyek) (InputProyek, error) {
	detail := map[string]any{}

	judul := strings.TrimSpace(req.Judul)
	panjangJudul := utf8.RuneCountInString(judul)
	if panjangJudul < 3 || panjangJudul > 150 {
		detail["judul"] = "judul wajib 3 sampai 150 karakter"
	}

	deskripsi := strings.TrimSpace(req.Deskripsi)
	panjangDeskripsi := utf8.RuneCountInString(deskripsi)
	if panjangDeskripsi < 20 || panjangDeskripsi > 2000 {
		detail["deskripsi"] = "deskripsi wajib 20 sampai 2000 karakter"
	}

	var kebutuhanTim *string
	if req.KebutuhanTim != nil {
		trimmed := strings.TrimSpace(*req.KebutuhanTim)
		if utf8.RuneCountInString(trimmed) > 500 {
			detail["kebutuhan_tim"] = "kebutuhan_tim maksimal 500 karakter"
		} else if trimmed != "" {
			kebutuhanTim = &trimmed
		}
	}

	teknologi := make([]string, 0, len(req.Teknologi))
	if len(req.Teknologi) > 10 {
		detail["teknologi"] = "teknologi maksimal 10 label"
	} else {
		sudahAda := make(map[string]bool, len(req.Teknologi))
		for _, item := range req.Teknologi {
			label := strings.ToLower(strings.TrimSpace(item))
			panjangLabel := utf8.RuneCountInString(label)
			if panjangLabel < 1 || panjangLabel > 30 {
				detail["teknologi"] = "setiap label teknologi harus 1 sampai 30 karakter"
				break
			}
			if sudahAda[label] {
				detail["teknologi"] = "label teknologi tidak boleh ganda"
				break
			}
			sudahAda[label] = true
			teknologi = append(teknologi, label)
		}
	}

	if len(detail) > 0 {
		return InputProyek{}, errValidasiGagal("Data proyek tidak valid", detail)
	}

	return InputProyek{
		Judul:        judul,
		Deskripsi:    deskripsi,
		KebutuhanTim: kebutuhanTim,
		Teknologi:    teknologi,
	}, nil
}

func validasiFilterKatalog(peran, identitas string, raw FilterKatalogInput) (FilterKatalogProyek, bool, error) {
	detail := map[string]any{}

	halaman := raw.Halaman
	if halaman == 0 {
		halaman = 1
	} else if halaman < 1 {
		detail["halaman"] = "halaman minimal 1"
	}

	perHalaman := raw.PerHalaman
	if perHalaman == 0 {
		perHalaman = 20
	} else if perHalaman < 1 || perHalaman > 100 {
		detail["per_halaman"] = "per_halaman harus antara 1 dan 100"
	}

	kataKunci := strings.TrimSpace(raw.KataKunci)
	if utf8.RuneCountInString(kataKunci) > 100 {
		detail["q"] = "kata kunci q maksimal 100 karakter"
	}

	urut := strings.ToLower(strings.TrimSpace(raw.Urut))
	if urut == "" {
		urut = UrutProyekTerbaru
	} else if urut != UrutProyekTerbaru && urut != UrutProyekJudul {
		detail["urut"] = "urut harus terbaru atau judul"
	}

	statusParam := strings.ToLower(strings.TrimSpace(raw.Status))
	if statusParam != "" && !apakahStatusProyekValid(statusParam) {
		detail["status"] = "status proyek tidak valid"
	}

	teknologi := make([]string, 0, len(raw.Teknologi))
	sudahAda := make(map[string]bool, len(raw.Teknologi))
	for _, item := range raw.Teknologi {
		label := strings.ToLower(strings.TrimSpace(item))
		if label == "" {
			continue
		}
		if utf8.RuneCountInString(label) > 30 {
			detail["teknologi"] = "label teknologi maksimal 30 karakter"
			break
		}
		if !sudahAda[label] {
			sudahAda[label] = true
			teknologi = append(teknologi, label)
		}
	}
	if len(teknologi) > 10 {
		detail["teknologi"] = "filter teknologi maksimal 10 label"
	}

	kodeMitra := strings.TrimSpace(raw.KodeMitra)
	if utf8.RuneCountInString(kodeMitra) > 30 {
		detail["kode_mitra"] = "kode_mitra maksimal 30 karakter"
	}

	if len(detail) > 0 {
		return FilterKatalogProyek{}, false, errValidasiGagal("Parameter katalog tidak valid", detail)
	}

	var daftarStatus []string
	kosong := false
	switch peran {
	case PeranKoordinator:
		if statusParam != "" {
			daftarStatus = []string{statusParam}
		}
	case PeranMitra:
		// Mitra hanya melihat proyek miliknya sendiri; meminta kode_mitra lain menghasilkan daftar kosong.
		identitasMitra := strings.TrimSpace(identitas)
		if kodeMitra != "" && kodeMitra != identitasMitra {
			kosong = true
		}
		kodeMitra = identitasMitra
	case PeranMahasiswa, PeranDosen:
		// Peran lain mengabaikan parameter status dan selalu hanya melihat proyek tayang.
		daftarStatus = []string{StatusProyekTerbit, StatusProyekPenuh}
	default:
		return FilterKatalogProyek{}, false, errDilarang("Peran tidak memiliki akses ke katalog proyek")
	}

	return FilterKatalogProyek{
		Teknologi:    teknologi,
		KodeMitra:    kodeMitra,
		KataKunci:    kataKunci,
		Urut:         urut,
		DaftarStatus: daftarStatus,
		Halaman:      halaman,
		PerHalaman:   perHalaman,
	}, kosong, nil
}

func apakahStatusProyekValid(status string) bool {
	switch status {
	case StatusProyekDraf, StatusProyekDiajukan, StatusProyekTerbit, StatusProyekDitolak, StatusProyekPenuh, StatusProyekDitutup:
		return true
	default:
		return false
	}
}

func apakahProyekTayangDiKatalog(status string) bool {
	return status == StatusProyekTerbit || status == StatusProyekPenuh
}

func salinTeknologi(src []string) []string {
	if len(src) == 0 {
		return []string{}
	}
	out := make([]string, len(src))
	copy(out, src)
	return out
}

func hitungSisaKuota(status string) int {
	if status == StatusProyekTerbit {
		return 1
	}
	return 0
}

func keProyekV1(rec ProyekRecord) ProyekV1 {
	return ProyekV1{
		KodeProyek:      rec.KodeProyek,
		KodeMitra:       rec.KodeMitra,
		Mitra:           rec.NamaMitra,
		Judul:           rec.Judul,
		Deskripsi:       rec.Deskripsi,
		KebutuhanTim:    rec.KebutuhanTim,
		Teknologi:       salinTeknologi(rec.Teknologi),
		Status:          rec.Status,
		SisaKuota:       hitungSisaKuota(rec.Status),
		AlasanPenolakan: rec.AlasanPenolakan,
		DibuatPada:      rec.DibuatPada,
	}
}

func keProyekV2(rec ProyekRecord) ProyekV2 {
	return ProyekV2{
		KodeProyek: rec.KodeProyek,
		Mitra: InfoMitraRingkas{
			KodeMitra: rec.KodeMitra,
			Nama:      rec.NamaMitra,
		},
		Judul:           rec.Judul,
		Deskripsi:       rec.Deskripsi,
		KebutuhanTim:    rec.KebutuhanTim,
		Teknologi:       salinTeknologi(rec.Teknologi),
		Status:          rec.Status,
		Tersedia:        rec.Status == StatusProyekTerbit,
		AlasanPenolakan: rec.AlasanPenolakan,
		DibuatPada:      rec.DibuatPada,
	}
}
