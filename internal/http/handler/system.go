package handler

import (
	"context"
	"net/http"
	"time"

	capstone3b "github.com/ItsYad/capstone-3b"
)

// DBPinger memeriksa apakah koneksi ke database masih hidup.
type DBPinger interface {
	PingContext(ctx context.Context) error
}

// SystemHandler menangani GET /healthz dan GET /openapi.yaml.
type SystemHandler struct {
	pinger  DBPinger
	nowFunc func() time.Time
}

// NewSystemHandler membuat SystemHandler baru.
func NewSystemHandler(pinger DBPinger, nowFunc func() time.Time) *SystemHandler {
	if nowFunc == nil {
		nowFunc = time.Now
	}
	return &SystemHandler{
		pinger:  pinger,
		nowFunc: nowFunc,
	}
}

// DaftarkanRute mendaftarkan endpoint publik /healthz dan /openapi.yaml.
func (h *SystemHandler) DaftarkanRute(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", h.Healthz)
	mux.HandleFunc("GET /openapi.yaml", h.OpenAPI)
}

// Healthz mengembalikan 200 bila proses hidup dan database menjawab ping dalam 2 detik, atau 503 bila terputus.
func (h *SystemHandler) Healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	waktu := h.nowFunc().Format(time.RFC3339)
	if h.pinger == nil || h.pinger.PingContext(ctx) != nil {
		tulisJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status":   "tidak_sehat",
			"database": "terputus",
			"waktu":    waktu,
		})
		return
	}

	tulisJSON(w, http.StatusOK, map[string]string{
		"status":   "sehat",
		"database": "terhubung",
		"waktu":    waktu,
	})
}

// OpenAPI menyajikan kontrak API openapi.yaml yang sudah di-embed ke dalam binary.
func (h *SystemHandler) OpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(capstone3b.OpenAPISpec)
}
