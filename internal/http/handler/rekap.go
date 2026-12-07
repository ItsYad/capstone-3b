package handler

import (
	"net/http"

	"github.com/ItsYad/capstone-3b/internal/http/middleware"
	"github.com/ItsYad/capstone-3b/internal/service"
)

// RekapHandler menangani endpoint HTTP untuk rekap koordinator dan ekspor CSV penugasan (M3-11).
type RekapHandler struct {
	svc *service.RekapService
}

// NewRekapHandler membuat instance RekapHandler baru.
func NewRekapHandler(svc *service.RekapService) *RekapHandler {
	return &RekapHandler{svc: svc}
}

// DaftarkanRute mendaftarkan rute rekap dan ekspor CSV ke ServeMux.
func (h *RekapHandler) DaftarkanRute(mux *http.ServeMux, authMiddleware, wajibKoordinator func(http.Handler) http.Handler) {
	khususKoordinator := func(fn http.HandlerFunc) http.Handler {
		return authMiddleware(wajibKoordinator(fn))
	}

	mux.Handle("GET /api/v1/rekap", khususKoordinator(h.AmbilRekap))
	mux.Handle("GET /api/v1/penugasan/ekspor", khususKoordinator(h.EksporCSV))
}

// AmbilRekap menangani GET /api/v1/rekap (M3-11).
func (h *RekapHandler) AmbilRekap(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	hasil, err := h.svc.AmbilRekap(r.Context(), pengguna.Peran)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

// EksporCSV menangani GET /api/v1/penugasan/ekspor (M3-11).
func (h *RekapHandler) EksporCSV(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	csvBytes, err := h.svc.EksporPenugasanCSV(r.Context(), pengguna.Peran)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="penugasan.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(csvBytes)
}
