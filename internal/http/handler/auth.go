package handler

import (
	"net/http"

	"github.com/ItsYad/capstone-3b/internal/service"
)

// AuthHandler menangani endpoint autentikasi POST /api/v1/auth/login.
type AuthHandler struct {
	svc *service.AuthService
}

// NewAuthHandler membuat AuthHandler baru.
func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// DaftarkanRute mendaftarkan rute login publik ke ServeMux.
func (h *AuthHandler) DaftarkanRute(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/login", h.Login)
}

type loginRequest struct {
	Identitas string `json:"identitas"`
	KataSandi string `json:"kata_sandi"`
}

// Login memproses login dan menerbitkan JWT HS256.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		tulisError(w, http.StatusBadRequest, service.KodePermintaanRusak, "Format JSON tidak valid", nil)
		return
	}

	hasil, err := h.svc.Login(r.Context(), req.Identitas, req.KataSandi)
	if err != nil {
		tulisErrorService(w, err)
		return
	}

	tulisJSON(w, http.StatusOK, hasil)
}
