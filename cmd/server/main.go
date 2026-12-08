package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ItsYad/capstone-3b/internal/http/handler"
	"github.com/ItsYad/capstone-3b/internal/http/middleware"
	"github.com/ItsYad/capstone-3b/internal/repository"
	"github.com/ItsYad/capstone-3b/internal/service"
)

func main() {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("DATABASE_URL wajib diisi")
	}

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))

	tzName := strings.TrimSpace(os.Getenv("TZ"))
	if tzName == "" {
		tzName = "Asia/Jakarta"
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		log.Fatalf("TZ tidak valid (%q): %v", tzName, err)
	}
	nowFunc := func() time.Time {
		return time.Now().In(loc)
	}

	db, err := repository.BukaPostgres(context.Background(), databaseURL)
	if err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}
	defer db.Close()

	// Repository
	authImporRepo := repository.NewAuthImporRepo(db)
	proyekRepo := repository.NewProyekRepo(db)
	rekapRepo := repository.NewRekapRepo(db)
	penugasanRepo := repository.NewPenugasanRepo(db)

	// Service
	authSvc, err := service.NewAuthService(authImporRepo, jwtSecret, nowFunc)
	if err != nil {
		log.Fatalf("konfigurasi AuthService gagal: %v", err)
	}
	imporSvc := service.NewImporService(authImporRepo)
	proyekSvc := service.NewProyekService(proyekRepo, nowFunc)
	rekapSvc := service.NewRekapService(rekapRepo)
	penugasanSvc := service.NewPenugasanService(penugasanRepo, nowFunc)
	massalSvc := service.NewMassalService(penugasanRepo, nowFunc)
	penugasanPeranSvc := service.NewPenugasanPeranService(penugasanRepo)

	// Middleware
	authMW := middleware.Auth(authSvc)
	wajibMitra := middleware.WajibPeran(service.PeranMitra)
	wajibKoordinator := middleware.WajibPeran(service.PeranKoordinator)

	// Handler & Rute (24 endpoint)
	mux := http.NewServeMux()
	handler.NewSystemHandler(db, nowFunc).DaftarkanRute(mux)
	handler.NewAuthHandler(authSvc).DaftarkanRute(mux)
	handler.NewImporHandler(imporSvc).DaftarkanRute(mux, authMW, wajibKoordinator)
	handler.NewProyekHandler(proyekSvc).DaftarkanRute(mux, authMW, wajibMitra, wajibKoordinator)
	handler.NewRekapHandler(rekapSvc).DaftarkanRute(mux, authMW, wajibKoordinator)
	handler.NewPenugasanHandler(penugasanSvc).DaftarkanRute(mux, authMW, wajibKoordinator)
	handler.NewMassalPeranHandler(massalSvc, penugasanPeranSvc).DaftarkanRute(mux, authMW, wajibKoordinator)

	origins := parseAllowedOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	rootHandler := middleware.Logger(middleware.CORS(origins)(mux))

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           rootHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("server backend MyIF Capstone 3-B berjalan pada :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server berhenti dengan galat: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func parseAllowedOrigins(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	hasil := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			hasil = append(hasil, t)
		}
	}
	return hasil
}
