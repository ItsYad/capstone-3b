package service

import (
	"errors"
	"net/http"
)

// Konstanta peran sesuai Kamus Data Bersama.
const (
	PeranMahasiswa   = "mahasiswa"
	PeranDosen       = "dosen"
	PeranMitra       = "mitra"
	PeranKoordinator = "koordinator"
)

// Kode galat standar sesuai Kamus Data Bersama dan Modul 3.
const (
	KodePermintaanRusak         = "PERMINTAAN_RUSAK"
	KodeTidakTerautentikasi     = "TIDAK_TERAUTENTIKASI"
	KodeDilarang                = "DILARANG"
	KodeTidakDitemukan          = "TIDAK_DITEMUKAN"
	KodeValidasiGagal           = "VALIDASI_GAGAL"
	KodeTerlaluBanyakPermintaan = "TERLALU_BANYAK_PERMINTAAN"

	// Kode galat 409 khusus penugasan Modul 3.
	KodeKuotaHabis              = "KUOTA_HABIS"
	KodeKelompokSudahDitugaskan = "KELOMPOK_SUDAH_DITUGASKAN"
	KodeProyekBelumTerbit       = "PROYEK_BELUM_TERBIT"
	KodeStatusTidakValid        = "STATUS_TIDAK_VALID"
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
}
