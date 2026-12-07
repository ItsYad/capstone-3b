package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/ItsYad/capstone-3b/internal/http/middleware"
	"github.com/ItsYad/capstone-3b/internal/service"
)

// ProyekHandler menangani endpoint HTTP untuk proyek, moderasi, tutup proyek,
// serta katalog v1 dan v2 (M3-02, M3-03, M3-04, TMB-01, T7).
type ProyekHandler struct {
	svc *service.ProyekService
}

// NewProyekHandler membuat instance ProyekHandler baru.
func NewProyekHandler(svc *service.ProyekService) *ProyekHandler {
	return &ProyekHandler{svc: svc}
}

// DaftarkanRute mendaftarkan seluruh rute proyek v1 dan katalog v2 ke ServeMux.
func (h *ProyekHandler) DaftarkanRute(
	mux *http.ServeMux,
	authMiddleware, wajibMitra, wajibKoordinator func(http.Handler) http.Handler,
) {
	khususMitra := func(fn http.HandlerFunc) http.Handler {
		return authMiddleware(wajibMitra(fn))
	}
	khususKoordinator := func(fn http.HandlerFunc) http.Handler {
		return authMiddleware(wajibKoordinator(fn))
	}
	semuaLogin := func(fn http.HandlerFunc) http.Handler {
		return authMiddleware(fn)
	}

	mux.Handle("POST /api/v1/proyek", khususMitra(h.BuatProyek))
	mux.Handle("GET /api/v1/proyek", semuaLogin(h.KatalogV1))
	mux.Handle("GET /api/v1/proyek/{kode_proyek}", semuaLogin(h.DetailProyek))
	mux.Handle("PUT /api/v1/proyek/{kode_proyek}", khususMitra(h.UbahProyek))
	mux.Handle("POST /api/v1/proyek/{kode_proyek}/ajukan", khususMitra(h.AjukanProyek))
	mux.Handle("POST /api/v1/proyek/{kode_proyek}/moderasi", khususKoordinator(h.ModerasiProyek))
	mux.Handle("POST /api/v1/proyek/{kode_proyek}/tutup", khususKoordinator(h.TutupProyek))
	mux.Handle("GET /api/v2/proyek", semuaLogin(h.KatalogV2))
}

type proyekRequest struct {
	Judul        string   `json:"judul"`
	Deskripsi    string   `json:"deskripsi"`
	KebutuhanTim *string  `json:"kebutuhan_tim"`
	Teknologi    []string `json:"teknologi"`
}

type moderasiRequest struct {
	Keputusan       string  `json:"keputusan"`
	AlasanPenolakan *string `json:"alasan_penolakan"`
}

// BuatProyek menangani POST /api/v1/proyek (M3-02).
func (h *ProyekHandler) BuatProyek(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	var req proyekRequest
	if err := decodeJSON(r, &req); err != nil {
		tulisError(w, http.StatusBadRequest, service.KodePermintaanRusak, "Format JSON tidak valid", nil)
		return
	}

	hasil, err := h.svc.BuatProyek(r.Context(), pengguna.Peran, pengguna.Identitas, service.InputProyek{
		Judul:        req.Judul,
		Deskripsi:    req.Deskripsi,
		KebutuhanTim: req.KebutuhanTim,
		Teknologi:    req.Teknologi,
	})
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusCreated, hasil)
}

// UbahProyek menangani PUT /api/v1/proyek/{kode_proyek} (M3-02).
func (h *ProyekHandler) UbahProyek(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	var req proyekRequest
	if err := decodeJSON(r, &req); err != nil {
		tulisError(w, http.StatusBadRequest, service.KodePermintaanRusak, "Format JSON tidak valid", nil)
		return
	}

	kodeProyek := r.PathValue("kode_proyek")
	hasil, err := h.svc.UbahProyek(r.Context(), pengguna.Peran, pengguna.Identitas, kodeProyek, service.InputProyek{
		Judul:        req.Judul,
		Deskripsi:    req.Deskripsi,
		KebutuhanTim: req.KebutuhanTim,
		Teknologi:    req.Teknologi,
	})
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

// AjukanProyek menangani POST /api/v1/proyek/{kode_proyek}/ajukan (M3-02).
func (h *ProyekHandler) AjukanProyek(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	kodeProyek := r.PathValue("kode_proyek")
	hasil, err := h.svc.AjukanProyek(r.Context(), pengguna.Peran, pengguna.Identitas, kodeProyek)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

// ModerasiProyek menangani POST /api/v1/proyek/{kode_proyek}/moderasi (M3-03).
func (h *ProyekHandler) ModerasiProyek(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	var req moderasiRequest
	if err := decodeJSON(r, &req); err != nil {
		tulisError(w, http.StatusBadRequest, service.KodePermintaanRusak, "Format JSON tidak valid", nil)
		return
	}

	kodeProyek := r.PathValue("kode_proyek")
	hasil, err := h.svc.ModerasiProyek(r.Context(), pengguna.Peran, kodeProyek, req.Keputusan, req.AlasanPenolakan)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

// TutupProyek menangani POST /api/v1/proyek/{kode_proyek}/tutup (TMB-01).
func (h *ProyekHandler) TutupProyek(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	kodeProyek := r.PathValue("kode_proyek")
	hasil, err := h.svc.TutupProyek(r.Context(), pengguna.Peran, kodeProyek)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

// DetailProyek menangani GET /api/v1/proyek/{kode_proyek} (M3-04).
func (h *ProyekHandler) DetailProyek(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	kodeProyek := r.PathValue("kode_proyek")
	hasil, err := h.svc.DetailProyek(r.Context(), pengguna.Peran, pengguna.Identitas, kodeProyek)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

// KatalogV1 menangani GET /api/v1/proyek (M3-04).
func (h *ProyekHandler) KatalogV1(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	filter, detail := parseFilterKatalog(r)
	if len(detail) > 0 {
		tulisError(w, http.StatusUnprocessableEntity, service.KodeValidasiGagal, "Parameter katalog tidak valid", detail)
		return
	}

	hasil, err := h.svc.KatalogV1(r.Context(), pengguna.Peran, pengguna.Identitas, filter)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

// KatalogV2 menangani GET /api/v2/proyek (T7).
func (h *ProyekHandler) KatalogV2(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	filter, detail := parseFilterKatalog(r)
	if len(detail) > 0 {
		tulisError(w, http.StatusUnprocessableEntity, service.KodeValidasiGagal, "Parameter katalog tidak valid", detail)
		return
	}

	hasil, err := h.svc.KatalogV2(r.Context(), pengguna.Peran, pengguna.Identitas, filter)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

func parseFilterKatalog(r *http.Request) (service.FilterKatalogInput, map[string]any) {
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

	return service.FilterKatalogInput{
		Teknologi:  q["teknologi"],
		KodeMitra:  q.Get("kode_mitra"),
		KataKunci:  q.Get("q"),
		Urut:       q.Get("urut"),
		Status:     q.Get("status"),
		Halaman:    halaman,
		PerHalaman: perHalaman,
	}, detail
}
