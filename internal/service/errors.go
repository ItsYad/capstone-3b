package service

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// Konstanta peran sesuai Kamus Data Bersama.
const (
	PeranMahasiswa   = "mahasiswa"
	PeranDosen       = "dosen"
	PeranMitra       = "mitra"
	PeranKoordinator = "koordinator"
)

// Status proyek dan penugasan pada Modul 3.
const (
	StatusProyekDraf     = "draf"
	StatusProyekDiajukan = "diajukan"
	StatusProyekTerbit   = "terbit"
	StatusProyekDitolak  = "ditolak"
	StatusProyekPenuh    = "penuh"
	StatusProyekDitutup  = "ditutup"

	StatusPenugasanDraf       = "draf"
	StatusPenugasanDiumumkan  = "diumumkan"
	StatusPenugasanDibatalkan = "dibatalkan"
)

// Kode galat standar sesuai Kamus Data Bersama dan Modul 3.
const (
	KodePermintaanRusak         = "PERMINTAAN_RUSAK"
	KodeTidakTerautentikasi     = "TIDAK_TERAUTENTIKASI"
	KodeDilarang                = "DILARANG"
	KodeTidakDitemukan          = "TIDAK_DITEMUKAN"
	KodeValidasiGagal           = "VALIDASI_GAGAL"
	KodeTerlaluBanyakPermintaan = "TERLALU_BANYAK_PERMINTAAN"

<<<<<<< HEAD
	KodeStatusTidakValid        = "STATUS_TIDAK_VALID"
	KodeKuotaHabis              = "KUOTA_HABIS"
	KodeKelompokSudahDitugaskan = "KELOMPOK_SUDAH_DITUGASKAN"
	KodeProyekBelumTerbit       = "PROYEK_BELUM_TERBIT"
=======
	// Kode galat 409 khusus penugasan Modul 3.
	KodeKuotaHabis              = "KUOTA_HABIS"
	KodeKelompokSudahDitugaskan = "KELOMPOK_SUDAH_DITUGASKAN"
	KodeProyekBelumTerbit       = "PROYEK_BELUM_TERBIT"
	KodeStatusTidakValid        = "STATUS_TIDAK_VALID"
>>>>>>> 261c873c6adbb6f23dff0688aa4e83d5b99f54f7
	KodeTidakAdaPenugasan       = "TIDAK_ADA_PENUGASAN"
)

// ErrorAPI adalah struct error sederhana agar service bisa memberi status HTTP dan kode kamus.
type ErrorAPI struct {
	StatusHTTP int
	Kode       string
	Pesan      string
	Detail     map[string]any
}

func (e *ErrorAPI) Error() string {
	return e.Kode + ": " + e.Pesan
}

// AmbilErrorAPI mengecek apakah error merupakan *ErrorAPI.
func AmbilErrorAPI(err error) (*ErrorAPI, bool) {
	var apiErr *ErrorAPI
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

func errTidakTerautentikasi(pesan string) *ErrorAPI {
	return &ErrorAPI{
		StatusHTTP: http.StatusUnauthorized,
		Kode:       KodeTidakTerautentikasi,
		Pesan:      pesan,
	}
}

func errDilarang(pesan string) *ErrorAPI {
	return &ErrorAPI{
		StatusHTTP: http.StatusForbidden,
		Kode:       KodeDilarang,
		Pesan:      pesan,
	}
}

func errTidakDitemukan(pesan string) *ErrorAPI {
	return &ErrorAPI{
		StatusHTTP: http.StatusNotFound,
		Kode:       KodeTidakDitemukan,
		Pesan:      pesan,
	}
}

func errKonflik(kode, pesan string, detail map[string]any) *ErrorAPI {
	return &ErrorAPI{
		StatusHTTP: http.StatusConflict,
		Kode:       kode,
		Pesan:      pesan,
		Detail:     detail,
	}
}

func errValidasiGagal(pesan string, detail map[string]any) *ErrorAPI {
	return &ErrorAPI{
		StatusHTTP: http.StatusUnprocessableEntity,
		Kode:       KodeValidasiGagal,
		Pesan:      pesan,
		Detail:     detail,
	}
}

func errTerlaluBanyak(pesan string) *ErrorAPI {
	return &ErrorAPI{
		StatusHTTP: http.StatusTooManyRequests,
		Kode:       KodeTerlaluBanyakPermintaan,
		Pesan:      pesan,
	}
}

<<<<<<< HEAD
// parsePaginasi memvalidasi query halaman (mulai 1) dan per_halaman (1..100, default 20).
func parsePaginasi(halaman, perHalaman int) (int, int, error) {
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
		detail["per_halaman"] = "per_halaman harus antara 1 sampai 100"
	}
	if len(detail) > 0 {
		return 0, 0, errValidasiGagal("Parameter paginasi tidak valid", detail)
	}
	return halaman, perHalaman, nil
}

// ParsePaginasiString membantu handler mengubah query string halaman/per_halaman menjadi integer.
func ParsePaginasiString(halamanRaw, perHalamanRaw string) (int, int, error) {
	halaman := 1
	perHalaman := 20
	detail := map[string]any{}

	if strings.TrimSpace(halamanRaw) != "" {
		v, err := strconv.Atoi(strings.TrimSpace(halamanRaw))
		if err != nil || v < 1 {
			detail["halaman"] = "halaman harus angka minimal 1"
		} else {
			halaman = v
		}
	}

	if strings.TrimSpace(perHalamanRaw) != "" {
		v, err := strconv.Atoi(strings.TrimSpace(perHalamanRaw))
		if err != nil || v < 1 || v > 100 {
			detail["per_halaman"] = "per_halaman harus angka antara 1 sampai 100"
		} else {
			perHalaman = v
		}
	}

	if len(detail) > 0 {
		return 0, 0, errValidasiGagal("Parameter paginasi tidak valid", detail)
	}
	return halaman, perHalaman, nil
=======
func errPermintaanRusak(pesan string) *ErrorAPI {
	return &ErrorAPI{
		StatusHTTP: http.StatusBadRequest,
		Kode:       KodePermintaanRusak,
		Pesan:      pesan,
	}
}

func errTidakDitemukan(pesan string) *ErrorAPI {
	return &ErrorAPI{
		StatusHTTP: http.StatusNotFound,
		Kode:       KodeTidakDitemukan,
		Pesan:      pesan,
	}
}

func errKonflik(kode, pesan string) *ErrorAPI {
	return &ErrorAPI{
		StatusHTTP: http.StatusConflict,
		Kode:       kode,
		Pesan:      pesan,
	}
>>>>>>> 261c873c6adbb6f23dff0688aa4e83d5b99f54f7
}
