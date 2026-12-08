package repository

import (
	"context"
	"database/sql"

	"github.com/ItsYad/capstone-3b/internal/service"
)

// RekapRepo adalah implementasi PostgreSQL untuk service.RekapRepository.
type RekapRepo struct {
	db *sql.DB
}

var _ service.RekapRepository = (*RekapRepo)(nil)

// NewRekapRepo membuat instance RekapRepo baru.
func NewRekapRepo(db *sql.DB) *RekapRepo {
	return &RekapRepo{db: db}
}

// DaftarKelompokBelumDitugaskan mengambil semua kelompok yang tidak memiliki penugasan aktif.
func (r *RekapRepo) DaftarKelompokBelumDitugaskan(ctx context.Context) ([]service.KelompokBelumDitugaskan, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT k.kode_kelompok, k.nama_kelompok, k.pembimbing
		FROM kelompok k
		WHERE NOT EXISTS (
			SELECT 1
			FROM penugasan p
			WHERE p.kode_kelompok = k.kode_kelompok
			  AND p.status <> 'dibatalkan'
		)
		ORDER BY k.kode_kelompok ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := make([]service.KelompokBelumDitugaskan, 0)
	for rows.Next() {
		var item service.KelompokBelumDitugaskan
		var pembimbing sql.NullString
		if err := rows.Scan(&item.KodeKelompok, &item.NamaKelompok, &pembimbing); err != nil {
			return nil, err
		}
		if pembimbing.Valid {
			v := pembimbing.String
			item.Pembimbing = &v
		}
		hasil = append(hasil, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hasil, nil
}

// DaftarProyekTersedia mengambil semua proyek berstatus terbit yang masih tersedia.
func (r *RekapRepo) DaftarProyekTersedia(ctx context.Context) ([]service.ProyekTersedia, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT kode_proyek, judul, kode_mitra
		FROM proyek
		WHERE status = 'terbit'
		ORDER BY kode_proyek ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := make([]service.ProyekTersedia, 0)
	for rows.Next() {
		var item service.ProyekTersedia
		if err := rows.Scan(&item.KodeProyek, &item.Judul, &item.KodeMitra); err != nil {
			return nil, err
		}
		hasil = append(hasil, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hasil, nil
}

// DaftarPenugasanAktifUntukEkspor mengambil pasangan (kode_kelompok, kode_proyek) penugasan aktif.
func (r *RekapRepo) DaftarPenugasanAktifUntukEkspor(ctx context.Context) ([]service.BarisEksporPenugasan, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT kode_kelompok, kode_proyek
		FROM penugasan
		WHERE status <> 'dibatalkan'
		ORDER BY kode_kelompok ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := make([]service.BarisEksporPenugasan, 0)
	for rows.Next() {
		var item service.BarisEksporPenugasan
		if err := rows.Scan(&item.KodeKelompok, &item.KodeProyek); err != nil {
			return nil, err
		}
		hasil = append(hasil, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hasil, nil
}
