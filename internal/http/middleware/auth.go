package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ItsYad/capstone-3b/internal/service"
)

type kunciContext string

const kunciPengguna kunciContext = "pengguna_jwt"

// TokenVerifier adalah kontrak verifikasi JWT yang dipenuhi oleh *service.AuthService.
type TokenVerifier interface {
	VerifikasiToken(tokenString string) (*service.KlaimPengguna, error)
}

// Auth memeriksa header Authorization Bearer JWT dan menaruh klaim pengguna ke context.
func Auth(verifier TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			headerAuth := strings.TrimSpace(r.Header.Get("Authorization"))
			if headerAuth == "" {
				tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Header Authorization wajib diisi")
				return
			}

			bagian := strings.SplitN(headerAuth, " ", 2)
			if len(bagian) != 2 || !strings.EqualFold(bagian[0], "Bearer") {
				tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Format token harus Bearer <token>")
				return
			}

			klaim, err := verifier.VerifikasiToken(strings.TrimSpace(bagian[1]))
			if err != nil {
				tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Token tidak valid atau sudah kedaluwarsa")
				return
			}

			ctxBaru := context.WithValue(r.Context(), kunciPengguna, klaim)
			next.ServeHTTP(w, r.WithContext(ctxBaru))
		})
	}
}

// WajibPeran memastikan peran pemanggil termasuk salah satu peran yang diizinkan.
func WajibPeran(peranDiizinkan ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			pengguna, ok := AmbilPengguna(r.Context())
			if !ok {
				tulisError(w, http.StatusUnauthorized, service.KodeTidakTerautentikasi, "Pengguna belum terautentikasi")
				return
			}

			boleh := false
			for _, peran := range peranDiizinkan {
				if pengguna.Peran == peran {
					boleh = true
					break
				}
			}

			if !boleh {
				tulisError(w, http.StatusForbidden, service.KodeDilarang, "Peran Anda tidak memiliki akses ke endpoint ini")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// AmbilPengguna mengambil identitas pengguna dari context hasil middleware Auth.
func AmbilPengguna(ctx context.Context) (*service.KlaimPengguna, bool) {
	pengguna, ok := ctx.Value(kunciPengguna).(*service.KlaimPengguna)
	if !ok || pengguna == nil {
		return nil, false
	}
	return pengguna, true
}

func tulisError(w http.ResponseWriter, status int, kode, pesan string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"kode":  kode,
			"pesan": pesan,
		},
	})
}
