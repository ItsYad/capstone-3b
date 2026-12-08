package handler

import (
	"io"
	"net/http"

	"github.com/ItsYad/capstone-3b/internal/service"
)

const batasMultipartCSV = (1 << 20) + 4096 // 1 MB data CSV + overhead header multipart

// ImporHandler menangani endpoint impor CSV M3-01 (pengguna, mitra, kelompok, anggota).
type ImporHandler struct {
	svc *service.ImporService
}

// NewImporHandler membuat ImporHandler baru.
func NewImporHandler(svc *service.ImporService) *ImporHandler {
	return &ImporHandler{svc: svc}
}

// DaftarkanRute mendaftarkan keempat rute impor CSV khusus koordinator.
func (h *ImporHandler) DaftarkanRute(mux *http.ServeMux, authMiddleware, wajibKoordinator func(http.Handler) http.Handler) {
	khususKoordinator := func(fn http.HandlerFunc) http.Handler {
		return authMiddleware(wajibKoordinator(fn))
	}

	mux.Handle("POST /api/v1/impor/pengguna", khususKoordinator(h.ImporPengguna))
	mux.Handle("POST /api/v1/impor/mitra", khususKoordinator(h.ImporMitra))
	mux.Handle("POST /api/v1/impor/kelompok", khususKoordinator(h.ImporKelompok))
	mux.Handle("POST /api/v1/impor/anggota", khususKoordinator(h.ImporAnggota))
}

// ImporPengguna menangani POST /api/v1/impor/pengguna.
func (h *ImporHandler) ImporPengguna(w http.ResponseWriter, r *http.Request) {
	isiCSV, ok := bacaFileMultipart(w, r)
	if !ok {
		return
	}

	hasil, err := h.svc.ImporPengguna(r.Context(), isiCSV)
	if err != nil {
		tulisErrorService(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

// ImporMitra menangani POST /api/v1/impor/mitra.
func (h *ImporHandler) ImporMitra(w http.ResponseWriter, r *http.Request) {
	isiCSV, ok := bacaFileMultipart(w, r)
	if !ok {
		return
	}

	hasil, err := h.svc.ImporMitra(r.Context(), isiCSV)
	if err != nil {
		tulisErrorService(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

// ImporKelompok menangani POST /api/v1/impor/kelompok.
func (h *ImporHandler) ImporKelompok(w http.ResponseWriter, r *http.Request) {
	isiCSV, ok := bacaFileMultipart(w, r)
	if !ok {
		return
	}

	hasil, err := h.svc.ImporKelompok(r.Context(), isiCSV)
	if err != nil {
		tulisErrorService(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

// ImporAnggota menangani POST /api/v1/impor/anggota.
func (h *ImporHandler) ImporAnggota(w http.ResponseWriter, r *http.Request) {
	isiCSV, ok := bacaFileMultipart(w, r)
	if !ok {
		return
	}

	hasil, err := h.svc.ImporAnggota(r.Context(), isiCSV)
	if err != nil {
		tulisErrorService(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

func bacaFileMultipart(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, batasMultipartCSV+65536)
	if err := r.ParseMultipartForm(batasMultipartCSV); err != nil {
		tulisError(w, http.StatusUnprocessableEntity, service.KodeValidasiGagal, "Berkas CSV tidak valid atau terlalu besar (maks. 1 MB)", map[string]any{
			"file": "kirim form-data dengan field 'file' berukuran maksimal 1 MB",
		})
		return nil, false
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		tulisError(w, http.StatusUnprocessableEntity, service.KodeValidasiGagal, "Field 'file' wajib diunggah", map[string]any{
			"file": "berkas CSV wajib disertakan pada field 'file'",
		})
		return nil, false
	}
	defer file.Close()

	isi, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil {
		tulisError(w, http.StatusBadRequest, service.KodePermintaanRusak, "Gagal membaca berkas unggahan", nil)
		return nil, false
	}
	return isi, true
}
