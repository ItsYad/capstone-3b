package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/ItsYad/capstone-3b/internal/http/middleware"
	"github.com/ItsYad/capstone-3b/internal/service"
)

// MassalPeranHandler menangani POST /api/v1/penugasan/massal (M3-07)
// dan GET /api/v1/penugasan (M3-09).
type MassalPeranHandler struct {
	massalSvc *service.MassalService
	peranSvc  *service.PenugasanPeranService
}

// NewMassalPeranHandler membuat MassalPeranHandler baru.
func NewMassalPeranHandler(massalSvc *service.MassalService, peranSvc *service.PenugasanPeranService) *MassalPeranHandler {
	return &MassalPeranHandler{
		massalSvc: massalSvc,
		peranSvc:  peranSvc,
	}
}

// DaftarkanRute mendaftarkan rute penugasan massal dan daftar penugasan per peran.
func (h *MassalPeranHandler) DaftarkanRute(mux *http.ServeMux, authMiddleware, wajibKoordinator func(http.Handler) http.Handler) {
	mux.Handle("POST /api/v1/penugasan/massal", authMiddleware(wajibKoordinator(http.HandlerFunc(h.TugaskanMassal))))
	mux.Handle("GET /api/v1/penugasan", authMiddleware(http.HandlerFunc(h.DaftarPenugasan)))
}

// TugaskanMassal menangani POST /api/v1/penugasan/massal (koordinator).
func (h *MassalPeranHandler) TugaskanMassal(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	isiCSV, ok := bacaFileMultipart(w, r)
	if !ok {
		return
	}

	hasil, err := h.massalSvc.TugaskanMassal(r.Context(), pengguna.IDPengguna, isiCSV)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusCreated, hasil)
}

// DaftarPenugasan menangani GET /api/v1/penugasan sesuai hak akses peran pemanggil (M3-09).
func (h *MassalPeranHandler) DaftarPenugasan(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	q := r.URL.Query()
	detail := map[string]any{}

	halaman := 0
	if raw := strings.TrimSpace(q.Get("halaman")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			detail["halaman"] = "halaman harus berupa angka"
		} else {
			halaman = v
		}
	}

	perHalaman := 0
	if raw := strings.TrimSpace(q.Get("per_halaman")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			detail["per_halaman"] = "per_halaman harus berupa angka"
		} else {
			perHalaman = v
		}
	}

	if len(detail) > 0 {
		tulisError(w, http.StatusUnprocessableEntity, service.KodeValidasiGagal, "Parameter paginasi tidak valid", detail)
		return
	}

	hasil, err := h.peranSvc.DaftarPenugasan(r.Context(), pengguna, q.Get("status"), halaman, perHalaman)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}
