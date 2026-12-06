package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const batasUkuranCSV = 1 << 20 // 1 MB sesuai proposal E6

var (
	reNRP          = regexp.MustCompile(`^\d{10}$`)
	reKodeDosen    = regexp.MustCompile(`^[A-Za-z0-9]{2,10}$`)
	reKodeMitra    = regexp.MustCompile(`^MTR-\d{3}$`)
	reKodeKelompok = regexp.MustCompile(`^CP-\d{4}-\d-\d{2}$`)
	reKoordinator  = regexp.MustCompile(`^[A-Za-z0-9_-]{3,30}$`)
)

// BarisGagalImpor menyimpan nomor baris (header = baris 1) dan alasan gagal.
type BarisGagalImpor struct {
	Baris  int    `json:"baris"`
	Alasan string `json:"alasan"`
}

// LaporanImpor adalah format respons standar impor CSV sesuai Kamus Data Bersama §5.
type LaporanImpor struct {
	Diproses int               `json:"diproses"`
	Berhasil int               `json:"berhasil"`
	Gagal    []BarisGagalImpor `json:"gagal"`
}

// DataMitraImpor adalah data satu baris mitra hasil pembacaan CSV.
type DataMitraImpor struct {
	KodeMitra     string
	Nama          string
	KontakEmail   string
	Deskripsi     string
	Status        string
	KataSandiHash string
}

// DataKelompokImpor adalah data satu baris kelompok hasil pembacaan CSV.
type DataKelompokImpor struct {
	KodeKelompok string
	NamaKelompok string
	Pembimbing   string
}

// DataAnggotaImpor adalah data satu baris anggota kelompok hasil pembacaan CSV.
type DataAnggotaImpor struct {
	KodeKelompok string
	NRP          string
	PeranTim     string
	Angkatan     *int16
}

// ImporRepository adalah kontrak penyimpanan database yang dipakai ImporService.
type ImporRepository interface {
	CariPenggunaByIdentitas(ctx context.Context, identitas string) (*Pengguna, error)
	SimpanPengguna(ctx context.Context, pengguna Pengguna) error
	SimpanMitra(ctx context.Context, mitra DataMitraImpor) error
	SimpanKelompok(ctx context.Context, kelompok DataKelompokImpor) error
	CekKelompokAda(ctx context.Context, kodeKelompok string) (bool, error)
	SimpanAnggotaKelompok(ctx context.Context, anggota DataAnggotaImpor) error
}

// ImporService menangani impor CSV M3-01 secara idempoten dan parsial.
type ImporService struct {
	repo        ImporRepository
	bcryptCost  int
}

// NewImporService membuat ImporService baru.
func NewImporService(repo ImporRepository) *ImporService {
	return &ImporService{
		repo:       repo,
		bcryptCost: bcrypt.DefaultCost,
	}
}

// ImporPengguna mengimpor akun pengguna awal dari CSV (mendukung header pengguna umum, mahasiswa.csv, atau dosen.csv).
func (s *ImporService) ImporPengguna(ctx context.Context, isiCSV []byte) (*LaporanImpor, error) {
	header, barisData, err := bacaCSV(isiCSV)
	if err != nil {
		return nil, err
	}

	// Tentukan jenis berkas berdasarkan nama kolom header, bukan posisi kolom.
	mode := ""
	switch {
	case punyaKolom(header, "identitas", "nama", "email", "peran"):
		mode = "umum"
	case punyaKolom(header, "nrp", "nama", "email"):
		mode = "mahasiswa"
	case punyaKolom(header, "kode_dosen", "nama", "email"):
		mode = "dosen"
	default:
		return nil, errValidasiGagal("Header CSV pengguna tidak sesuai", map[string]any{
			"header": "wajib memuat (identitas,nama,email,peran) atau (nrp,nama,email) atau (kode_dosen,nama,email)",
		})
	}

	laporan := &LaporanImpor{
		Gagal: []BarisGagalImpor{},
	}

	for i, baris := range barisData {
		nomorBaris := i + 2 // Baris 1 adalah header
		laporan.Diproses++

		var identitas, peran, kataSandi string
		nama := ambilKolom(header, baris, "nama")
		email := ambilKolom(header, baris, "email")

		switch mode {
		case "umum":
			identitas = ambilKolom(header, baris, "identitas")
			peran = strings.ToLower(ambilKolom(header, baris, "peran"))
			kataSandi = ambilKolom(header, baris, "kata_sandi")
		case "mahasiswa":
			identitas = ambilKolom(header, baris, "nrp")
			peran = PeranMahasiswa
		case "dosen":
			identitas = ambilKolom(header, baris, "kode_dosen")
			peran = PeranDosen
		}

		if alasan := validasiPengguna(identitas, nama, email, peran); alasan != "" {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: alasan})
			continue
		}

		if kataSandi == "" {
			// Jika CSV seed tidak menyertakan kata_sandi, pakai identitas sebagai kata sandi awal lalu di-hash.
			kataSandi = identitas
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(kataSandi), s.bcryptCost)
		if err != nil {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "gagal memproses kata sandi"})
			continue
		}

		err = s.repo.SimpanPengguna(ctx, Pengguna{
			Identitas:     identitas,
			Nama:          nama,
			Email:         email,
			Peran:         peran,
			KataSandiHash: string(hash),
		})
		if err != nil {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "gagal menyimpan data pengguna"})
			continue
		}

		laporan.Berhasil++
	}

	return laporan, nil
}

// ImporMitra mengimpor data mitra dari CSV (kode_mitra, nama, kontak_email).
func (s *ImporService) ImporMitra(ctx context.Context, isiCSV []byte) (*LaporanImpor, error) {
	header, barisData, err := bacaCSV(isiCSV)
	if err != nil {
		return nil, err
	}

	if !punyaKolom(header, "kode_mitra", "nama", "kontak_email") {
		return nil, errValidasiGagal("Header CSV mitra tidak sesuai", map[string]any{
			"header": "wajib memuat kode_mitra, nama, kontak_email",
		})
	}

	laporan := &LaporanImpor{
		Gagal: []BarisGagalImpor{},
	}

	for i, baris := range barisData {
		nomorBaris := i + 2
		laporan.Diproses++

		kodeMitra := ambilKolom(header, baris, "kode_mitra")
		nama := ambilKolom(header, baris, "nama")
		kontakEmail := ambilKolom(header, baris, "kontak_email")
		deskripsi := ambilKolom(header, baris, "deskripsi")
		status := strings.ToLower(ambilKolom(header, baris, "status"))
		if status == "" {
			status = "aktif"
		}

		if !reKodeMitra.MatchString(kodeMitra) {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "kode_mitra harus berformat MTR-nnn"})
			continue
		}
		if nama == "" || utf8.RuneCountInString(nama) > 100 {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "nama mitra wajib 1-100 karakter"})
			continue
		}
		if !emailValid(kontakEmail) {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "kontak_email tidak valid"})
			continue
		}
		if status != "aktif" && status != "nonaktif" {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "status harus aktif atau nonaktif"})
			continue
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(kodeMitra), s.bcryptCost)
		if err != nil {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "gagal membuat kata sandi awal mitra"})
			continue
		}

		err = s.repo.SimpanMitra(ctx, DataMitraImpor{
			KodeMitra:     kodeMitra,
			Nama:          nama,
			KontakEmail:   kontakEmail,
			Deskripsi:     deskripsi,
			Status:        status,
			KataSandiHash: string(hash),
		})
		if err != nil {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "gagal menyimpan data mitra"})
			continue
		}

		laporan.Berhasil++
	}

	return laporan, nil
}

// ImporKelompok mengimpor data kelompok dari CSV (kode_kelompok, nama/nama_kelompok, pembimbing).
func (s *ImporService) ImporKelompok(ctx context.Context, isiCSV []byte) (*LaporanImpor, error) {
	header, barisData, err := bacaCSV(isiCSV)
	if err != nil {
		return nil, err
	}

	kolomNama := "nama"
	if !punyaKolom(header, "nama") && punyaKolom(header, "nama_kelompok") {
		kolomNama = "nama_kelompok"
	}

	if !punyaKolom(header, "kode_kelompok", kolomNama) {
		return nil, errValidasiGagal("Header CSV kelompok tidak sesuai", map[string]any{
			"header": "wajib memuat kode_kelompok dan nama",
		})
	}

	laporan := &LaporanImpor{
		Gagal: []BarisGagalImpor{},
	}

	for i, baris := range barisData {
		nomorBaris := i + 2
		laporan.Diproses++

		kodeKelompok := ambilKolom(header, baris, "kode_kelompok")
		namaKelompok := ambilKolom(header, baris, kolomNama)
		pembimbing := ambilKolom(header, baris, "pembimbing")

		if !reKodeKelompok.MatchString(kodeKelompok) {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "kode_kelompok harus berformat CP-TTTT-S-nn"})
			continue
		}
		if namaKelompok == "" || utf8.RuneCountInString(namaKelompok) > 100 {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "nama kelompok wajib 1-100 karakter"})
			continue
		}

		if pembimbing != "" {
			if !reKodeDosen.MatchString(pembimbing) {
				laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "kode pembimbing tidak sesuai format kode_dosen"})
				continue
			}
			dosen, err := s.repo.CariPenggunaByIdentitas(ctx, pembimbing)
			if err != nil || dosen == nil || dosen.Peran != PeranDosen {
				laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "pembimbing harus akun yang berperan dosen"})
				continue
			}
		}

		err := s.repo.SimpanKelompok(ctx, DataKelompokImpor{
			KodeKelompok: kodeKelompok,
			NamaKelompok: namaKelompok,
			Pembimbing:   pembimbing,
		})
		if err != nil {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "gagal menyimpan data kelompok"})
			continue
		}

		laporan.Berhasil++
	}

	return laporan, nil
}

// ImporAnggota mengimpor anggota kelompok dari CSV (kode_kelompok, nrp, angkatan opsional).
func (s *ImporService) ImporAnggota(ctx context.Context, isiCSV []byte) (*LaporanImpor, error) {
	header, barisData, err := bacaCSV(isiCSV)
	if err != nil {
		return nil, err
	}

	if !punyaKolom(header, "kode_kelompok", "nrp") {
		return nil, errValidasiGagal("Header CSV anggota tidak sesuai", map[string]any{
			"header": "wajib memuat kode_kelompok dan nrp",
		})
	}

	laporan := &LaporanImpor{
		Gagal: []BarisGagalImpor{},
	}

	for i, baris := range barisData {
		nomorBaris := i + 2
		laporan.Diproses++

		kodeKelompok := ambilKolom(header, baris, "kode_kelompok")
		nrp := ambilKolom(header, baris, "nrp")
		peranTim := ambilKolom(header, baris, "peran_tim")
		angkatanStr := ambilKolom(header, baris, "angkatan")

		if !reKodeKelompok.MatchString(kodeKelompok) {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "kode_kelompok harus berformat CP-TTTT-S-nn"})
			continue
		}
		if !reNRP.MatchString(nrp) {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "NRP harus 10 digit angka"})
			continue
		}
		if utf8.RuneCountInString(peranTim) > 30 {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "peran_tim maksimal 30 karakter"})
			continue
		}

		var angkatanPtr *int16
		if angkatanStr != "" {
			if len(angkatanStr) != 4 {
				laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "angkatan harus 4 digit"})
				continue
			}
			tahun, err := strconv.Atoi(angkatanStr)
			if err != nil || tahun < 2000 || tahun > 2100 {
				laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "angkatan harus antara 2000 dan 2100"})
				continue
			}
			nilai := int16(tahun)
			angkatanPtr = &nilai
		}

		kelompokAda, err := s.repo.CekKelompokAda(ctx, kodeKelompok)
		if err != nil || !kelompokAda {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "kode_kelompok belum terdaftar"})
			continue
		}

		mhs, err := s.repo.CariPenggunaByIdentitas(ctx, nrp)
		if err != nil || mhs == nil || mhs.Peran != PeranMahasiswa {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "NRP harus akun yang berperan mahasiswa"})
			continue
		}

		err = s.repo.SimpanAnggotaKelompok(ctx, DataAnggotaImpor{
			KodeKelompok: kodeKelompok,
			NRP:          nrp,
			PeranTim:     peranTim,
			Angkatan:     angkatanPtr,
		})
		if err != nil {
			laporan.Gagal = append(laporan.Gagal, BarisGagalImpor{Baris: nomorBaris, Alasan: "gagal menyimpan anggota kelompok"})
			continue
		}

		laporan.Berhasil++
	}

	return laporan, nil
}

func bacaCSV(isiCSV []byte) (map[string]int, [][]string, error) {
	if len(isiCSV) == 0 {
		return nil, nil, errValidasiGagal("Berkas CSV kosong", map[string]any{"file": "berkas tidak boleh kosong"})
	}
	if len(isiCSV) > batasUkuranCSV {
		return nil, nil, errValidasiGagal("Ukuran berkas melebihi 1 MB", map[string]any{"file": "maksimal 1 MB"})
	}
	if !utf8.Valid(isiCSV) {
		return nil, nil, errValidasiGagal("Berkas harus berformat UTF-8", map[string]any{"file": "bukan UTF-8 yang valid"})
	}

	// Hapus UTF-8 BOM jika ada di awal berkas
	isiCSV = bytes.TrimPrefix(isiCSV, []byte("\xEF\xBB\xBF"))

	reader := csv.NewReader(bytes.NewReader(isiCSV))
	reader.FieldsPerRecord = -1

	barisHeader, err := reader.Read()
	if err != nil {
		return nil, nil, errValidasiGagal("Gagal membaca header CSV", map[string]any{"file": "header CSV tidak valid"})
	}

	header := make(map[string]int, len(barisHeader))
	for idx, kolom := range barisHeader {
		namaKolom := strings.ToLower(strings.TrimSpace(kolom))
		if namaKolom != "" {
			header[namaKolom] = idx
		}
	}

	var data [][]string
	for {
		baris, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, errValidasiGagal("Format baris CSV rusak", map[string]any{"file": err.Error()})
		}
		if barisKosong(baris) {
			continue
		}
		data = append(data, baris)
	}

	if len(data) == 0 {
		return nil, nil, errValidasiGagal("Berkas CSV tidak memiliki baris data", map[string]any{"file": "minimal 1 baris data"})
	}

	return header, data, nil
}

func barisKosong(baris []string) bool {
	for _, sel := range baris {
		if strings.TrimSpace(sel) != "" {
			return false
		}
	}
	return true
}

func punyaKolom(header map[string]int, wajib ...string) bool {
	for _, k := range wajib {
		if _, ok := header[k]; !ok {
			return false
		}
	}
	return true
}

func ambilKolom(header map[string]int, baris []string, nama string) string {
	idx, ok := header[nama]
	if !ok || idx < 0 || idx >= len(baris) {
		return ""
	}
	return strings.TrimSpace(baris[idx])
}

func validasiPengguna(identitas, nama, email, peran string) string {
	switch peran {
	case PeranMahasiswa:
		if !reNRP.MatchString(identitas) {
			return "NRP harus 10 digit angka"
		}
	case PeranDosen:
		if !reKodeDosen.MatchString(identitas) {
			return "kode_dosen harus 2-10 karakter huruf/angka"
		}
	case PeranMitra:
		if !reKodeMitra.MatchString(identitas) {
			return "kode_mitra harus berformat MTR-nnn"
		}
	case PeranKoordinator:
		if !reKoordinator.MatchString(identitas) {
			return "identitas koordinator tidak valid"
		}
	default:
		return "peran tidak dikenal"
	}

	if nama == "" || utf8.RuneCountInString(nama) > 100 {
		return "nama wajib 1-100 karakter"
	}
	if !emailValid(email) {
		return "email tidak valid"
	}
	return ""
}

func emailValid(v string) bool {
	if v == "" || utf8.RuneCountInString(v) > 120 {
		return false
	}
	parsed, err := mail.ParseAddress(v)
	if err != nil || parsed.Address != v {
		return false
	}
	bagian := strings.Split(v, "@")
	return len(bagian) == 2 && strings.Contains(bagian[1], ".")
}
