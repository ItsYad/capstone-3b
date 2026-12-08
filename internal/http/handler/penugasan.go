package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/ItsYad/capstone-3b/internal/http/middleware"
	"github.com/ItsYad/capstone-3b/internal/service"
)

// PenugasanHandler menangani endpoint HTTP untuk penugasan tunggal, pindah, batal,
// pengumuman, dan riwayat penugasan (M3-05, M3-06, M3-08, M3-10).
type PenugasanHandler struct {
	svc *service.PenugasanService
}

// NewPenugasanHandler membuat PenugasanHandler baru.
func NewPenugasanHandler(svc *service.PenugasanService) *PenugasanHandler {
	return &PenugasanHandler{svc: svc}
}

// DaftarkanRute mendaftarkan seluruh rute penugasan yang dikelola modul ini ke ServeMux.
func (h *PenugasanHandler) DaftarkanRute(mux *http.ServeMux, authMiddleware, wajibKoordinator func(http.Handler) http.Handler) {
	bungkus := func(fn http.HandlerFunc) http.Handler {
		return authMiddleware(wajibKoordinator(fn))
	}

	mux.Handle("POST /api/v1/penugasan", bungkus(h.BuatPenugasan))
	mux.Handle("POST /api/v1/penugasan/{id_penugasan}/pindah", bungkus(h.PindahPenugasan))
	mux.Handle("POST /api/v1/penugasan/{id_penugasan}/batal", bungkus(h.BatalPenugasan))
	mux.Handle("POST /api/v1/penugasan/umumkan", bungkus(h.UmumkanPenugasan))
	mux.Handle("GET /api/v1/penugasan/riwayat", bungkus(h.DaftarRiwayat))
}

type buatPenugasanRequest struct {
	KodeKelompok string `json:"kode_kelompok"`
	KodeProyek   string `json:"kode_proyek"`
}

type pindahPenugasanRequest struct {
	KeKodeProyek string `json:"ke_kode_proyek"`
	Alasan       string `json:"alasan"`
}

type batalPenugasanRequest struct {
	Alasan string `json:"alasan"`
}

// BuatPenugasan menangani POST /api/v1/penugasan (M3-05).
func (h *PenugasanHandler) BuatPenugasan(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	var req buatPenugasanRequest
	if err := decodeJSON(r, &req); err != nil {
		tulisError(w, http.StatusBadRequest, service.KodePermintaanRusak, "Format JSON tidak valid", nil)
		return
	}

	hasil, err := h.svc.BuatPenugasan(r.Context(), pengguna.Identitas, req.KodeKelompok, req.KodeProyek)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusCreated, hasil)
}

// PindahPenugasan menangani POST /api/v1/penugasan/{id_penugasan}/pindah (M3-06).
func (h *PenugasanHandler) PindahPenugasan(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	idPenugasan, err := parseIDPenugasan(r)
	if err != nil {
		tulisError(w, http.StatusBadRequest, service.KodePermintaanRusak, "Parameter id_penugasan harus berupa angka bulat", nil)
		return
	}

	var req pindahPenugasanRequest
	if err := decodeJSON(r, &req); err != nil {
		tulisError(w, http.StatusBadRequest, service.KodePermintaanRusak, "Format JSON tidak valid", nil)
		return
	}

	hasil, err := h.svc.PindahPenugasan(r.Context(), pengguna.Identitas, idPenugasan, req.KeKodeProyek, req.Alasan)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusCreated, hasil)
}

// BatalPenugasan menangani POST /api/v1/penugasan/{id_penugasan}/batal (M3-06).
func (h *PenugasanHandler) BatalPenugasan(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	idPenugasan, err := parseIDPenugasan(r)
	if err != nil {
		tulisError(w, http.StatusBadRequest, service.KodePermintaanRusak, "Parameter id_penugasan harus berupa angka bulat", nil)
		return
	}

	var req batalPenugasanRequest
	if err := decodeJSON(r, &req); err != nil {
		tulisError(w, http.StatusBadRequest, service.KodePermintaanRusak, "Format JSON tidak valid", nil)
		return
	}

	hasil, err := h.svc.BatalPenugasan(r.Context(), pengguna.Identitas, idPenugasan, req.Alasan)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

// UmumkanPenugasan menangani POST /api/v1/penugasan/umumkan (M3-08).
func (h *PenugasanHandler) UmumkanPenugasan(w http.ResponseWriter, r *http.Request) {
	pengguna, ok := middleware.AmbilPengguna(r.Context())
	if !ok {
		tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi", nil)
		return
	}

	hasil, err := h.svc.UmumkanPenugasan(r.Context(), pengguna.Identitas)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

// DaftarRiwayat menangani GET /api/v1/penugasan/riwayat (M3-10).
func (h *PenugasanHandler) DaftarRiwayat(w http.ResponseWriter, r *http.Request) {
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

	hasil, err := h.svc.DaftarRiwayat(r.Context(), halaman, perHalaman)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}

func parseIDPenugasan(r *http.Request) (int64, error) {
	raw := strings.TrimSpace(r.PathValue("id_penugasan"))
	return strconv.ParseInt(raw, 10, 64)
}

func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("body kosong")
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		return err
	}
	return nil
}

func tulisJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func tulisErrorService(w http.ResponseWriter, err error) {
	if apiErr, ok := service.AmbilErrorAPI(err); ok {
		tulisError(w, apiErr.StatusHTTP, apiErr.Kode, apiErr.Pesan, apiErr.Detail)
		return
	}
	tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "Terjadi kesalahan pada server", nil)
}

func tulisError(w http.ResponseWriter, status int, kode, pesan string, detail map[string]any) {
	errObj := map[string]any{
		"kode":  kode,
		"pesan": pesan,
	}
	if len(detail) > 0 {
		errObj["detail"] = detail
	}

	tulisJSON(w, status, map[string]any{
		"error": errObj,
	})
}
