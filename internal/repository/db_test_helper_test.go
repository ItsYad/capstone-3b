package repository

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// resetDatabaseTes mengosongkan seluruh tabel pada database uji lalu mengisi ulang
// data seed resmi agar setiap tes integrasi dan konkurensi berjalan terisolasi.
func resetDatabaseTes(t *testing.T, db *sql.DB) {
	t.Helper()

	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL belum diatur; lewati tes database")
	}

	if parsed, err := url.Parse(dsn); err == nil && parsed.Port() == "5506" {
		t.Fatalf("TEST_DATABASE_URL tidak boleh mengarah ke database dev (port 5506)")
	} else if strings.Contains(dsn, "port=5506") {
		t.Fatalf("TEST_DATABASE_URL tidak boleh mengarah ke database dev (port 5506)")
	}

	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `
		TRUNCATE TABLE riwayat_penugasan, penugasan, proyek, anggota_kelompok, kelompok, mitra, pengguna
		RESTART IDENTITY CASCADE
	`); err != nil {
		t.Fatalf("gagal TRUNCATE tabel database tes: %v", err)
	}

	seedPath := filepath.Join("..", "..", "db", "migrations", "900_seed.sql")
	seedSQL, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatalf("gagal membaca %s: %v", seedPath, err)
	}

	if _, err := db.ExecContext(ctx, string(seedSQL)); err != nil {
		t.Fatalf("gagal menjalankan ulang %s: %v", seedPath, err)
	}
}
