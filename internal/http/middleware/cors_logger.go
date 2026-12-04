package middleware

import (
	"log"
	"net/http"
	"time"
)

type pencatatStatus struct {
	http.ResponseWriter
	status int
}

func (p *pencatatStatus) WriteHeader(kode int) {
	p.status = kode
	p.ResponseWriter.WriteHeader(kode)
}

// Logger mencatat metode, path, status HTTP, dan durasi tanpa mencetak header/token rahasia.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mulai := time.Now()
		pencatat := &pencatatStatus{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(pencatat, r)

		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, pencatat.status, time.Since(mulai))
	})
}

// CORS menambahkan header Cross-Origin untuk alamat frontend yang terdaftar di konfigurasi.
func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			diizinkan := false
			for _, item := range allowedOrigins {
				if item == origin {
					diizinkan = true
					break
				}
			}

			if diizinkan {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			}

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
