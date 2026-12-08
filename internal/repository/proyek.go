package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ItsYad/capstone-3b/internal/service"
)

// ProyekRepo adalah implementasi PostgreSQL untuk service.ProyekRepository.
type ProyekRepo struct {
	db    *sql.DB
	pgMap *pgtype.Map
}

var _ service.ProyekRepository = (*ProyekRepo)(nil)

// NewProyekRepo membuat instance ProyekRepo baru.
func NewProyekRepo(db *sql.DB) *ProyekRepo {
	return &ProyekRepo{
		db:    db,
		pgMap: pgtype.NewMap(),
	}
}

// BuatProyek membuat proyek draf baru dengan kode_proyek berurutan secara aman dalam transaksi.
func (r *ProyekRepo) BuatProyek(ctx context.Context, input service.InputBuatProyek) (*service.ProyekRecord, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	// Kunci transaksi pembuatan kode_proyek agar tidak terjadi duplikasi saat permintaan paralel.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('capstone_proyek_kode'))`); err != nil {
		return nil, err
	}

	var nomorPeriode int
	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(substring(kode_proyek FROM '^PRJ-2026-1-(\d+)$')::int), 0)
		FROM proyek
	`).Scan(&nomorPeriode)
	if err != nil {
		return nil, err
	}

	var kodeProyek string
	if nomorPeriode > 0 {
		kodeProyek = fmt.Sprintf("PRJ-2026-1-%03d", nomorPeriode+1)
	} else {
		var nomorBiasa int
		err = tx.QueryRowContext(ctx, `
			SELECT COALESCE(MAX(substring(kode_proyek FROM '^PRJ-(\d+)$')::int), 0) + 1
			FROM proyek
		`).Scan(&nomorBiasa)
		if err != nil {
			return nil, err
		}
		kodeProyek = fmt.Sprintf("PRJ-%03d", nomorBiasa)
	}
	row := tx.QueryRowContext(ctx, `
		WITH inserted AS (
			INSERT INTO proyek (kode_proyek, kode_mitra, judul, deskripsi, kebutuhan_tim, teknologi, status, dibuat_pada)
			VALUES ($1, $2, $3, $4, $5, $6, 'draf', $7)
			RETURNING kode_proyek, kode_mitra, judul, deskripsi, kebutuhan_tim, teknologi, status, alasan_penolakan, dibuat_pada
		)
		SELECT p.kode_proyek, p.kode_mitra, m.nama, p.judul, p.deskripsi, p.kebutuhan_tim,
		       p.teknologi, p.status, p.alasan_penolakan, p.dibuat_pada
		FROM inserted p
		JOIN mitra m ON m.kode_mitra = p.kode_mitra
	`, kodeProyek, input.KodeMitra, input.Judul, input.Deskripsi, input.KebutuhanTim, nonNilSlice(input.Teknologi), input.DibuatPada)

	rec, err := r.scanProyek(row)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return rec, nil
}

// CariProyekLengkapByKode mengambil detail satu proyek beserta nama mitranya.
func (r *ProyekRepo) CariProyekLengkapByKode(ctx context.Context, kodeProyek string) (*service.ProyekRecord, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT p.kode_proyek, p.kode_mitra, m.nama, p.judul, p.deskripsi, p.kebutuhan_tim,
		       p.teknologi, p.status, p.alasan_penolakan, p.dibuat_pada
		FROM proyek p
		JOIN mitra m ON m.kode_mitra = p.kode_mitra
		WHERE p.kode_proyek = $1
	`, kodeProyek)

	rec, err := r.scanProyek(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return rec, nil
}

// UbahProyek memperbarui judul, deskripsi, kebutuhan_tim, dan teknologi proyek.
func (r *ProyekRepo) UbahProyek(ctx context.Context, input service.InputUbahProyek) (*service.ProyekRecord, error) {
	row := r.db.QueryRowContext(ctx, `
		WITH updated AS (
			UPDATE proyek
			SET judul = $2,
			    deskripsi = $3,
			    kebutuhan_tim = $4,
			    teknologi = $5
			WHERE kode_proyek = $1
			RETURNING kode_proyek, kode_mitra, judul, deskripsi, kebutuhan_tim, teknologi, status, alasan_penolakan, dibuat_pada
		)
		SELECT p.kode_proyek, p.kode_mitra, m.nama, p.judul, p.deskripsi, p.kebutuhan_tim,
		       p.teknologi, p.status, p.alasan_penolakan, p.dibuat_pada
		FROM updated p
		JOIN mitra m ON m.kode_mitra = p.kode_mitra
	`, input.KodeProyek, input.Judul, input.Deskripsi, input.KebutuhanTim, nonNilSlice(input.Teknologi))

	rec, err := r.scanProyek(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return rec, err
}

// UbahStatusProyek memperbarui status dan alasan_penolakan proyek.
func (r *ProyekRepo) UbahStatusProyek(ctx context.Context, kodeProyek, statusBaru string, alasanPenolakan *string) (*service.ProyekRecord, error) {
	row := r.db.QueryRowContext(ctx, `
		WITH updated AS (
			UPDATE proyek
			SET status = $2,
			    alasan_penolakan = $3
			WHERE kode_proyek = $1
			RETURNING kode_proyek, kode_mitra, judul, deskripsi, kebutuhan_tim, teknologi, status, alasan_penolakan, dibuat_pada
		)
		SELECT p.kode_proyek, p.kode_mitra, m.nama, p.judul, p.deskripsi, p.kebutuhan_tim,
		       p.teknologi, p.status, p.alasan_penolakan, p.dibuat_pada
		FROM updated p
		JOIN mitra m ON m.kode_mitra = p.kode_mitra
	`, kodeProyek, statusBaru, alasanPenolakan)

	rec, err := r.scanProyek(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return rec, err
}

// CekProyekPunyaPenugasanAktif memeriksa apakah proyek masih memiliki penugasan selain dibatalkan.
func (r *ProyekRepo) CekProyekPunyaPenugasanAktif(ctx context.Context, kodeProyek string) (bool, error) {
	var ada bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM penugasan
			WHERE kode_proyek = $1
			  AND status <> 'dibatalkan'
		)
	`, kodeProyek).Scan(&ada)
	return ada, err
}

// DaftarProyek menjalankan filter katalog (status, mitra, GIN teknologi @>, pencarian q),
// pengurutan daftar putih, dan paginasi datar.
func (r *ProyekRepo) DaftarProyek(ctx context.Context, filter service.FilterKatalogProyek) ([]service.ProyekRecord, int, error) {
	kondisi := make([]string, 0, 4)
	arg := make([]any, 0, 6)

	if len(filter.DaftarStatus) > 0 {
		arg = append(arg, filter.DaftarStatus)
		kondisi = append(kondisi, fmt.Sprintf("p.status = ANY($%d)", len(arg)))
	}
	if filter.KodeMitra != "" {
		arg = append(arg, filter.KodeMitra)
		kondisi = append(kondisi, fmt.Sprintf("p.kode_mitra = $%d", len(arg)))
	}
	if len(filter.Teknologi) > 0 {
		arg = append(arg, filter.Teknologi)
		kondisi = append(kondisi, fmt.Sprintf("p.teknologi @> $%d::text[]", len(arg)))
	}
	if filter.KataKunci != "" {
		pola := "%" + escapeLike(filter.KataKunci) + "%"
		arg = append(arg, pola)
		idx := len(arg)
		kondisi = append(kondisi, fmt.Sprintf("(p.judul ILIKE $%d ESCAPE '\\' OR p.deskripsi ILIKE $%d ESCAPE '\\')", idx, idx))
	}

	klausaWhere := ""
	if len(kondisi) > 0 {
		klausaWhere = "WHERE " + strings.Join(kondisi, " AND ")
	}

	var total int
	queryTotal := "SELECT COUNT(*) FROM proyek p " + klausaWhere
	if err := r.db.QueryRowContext(ctx, queryTotal, arg...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []service.ProyekRecord{}, 0, nil
	}

	orderBy := "ORDER BY p.dibuat_pada DESC, p.kode_proyek ASC"
	if filter.Urut == service.UrutProyekJudul {
		orderBy = "ORDER BY lower(p.judul) ASC, p.kode_proyek ASC"
	}

	offset := (filter.Halaman - 1) * filter.PerHalaman
	argData := append(append([]any{}, arg...), filter.PerHalaman, offset)
	idxLimit := len(arg) + 1
	idxOffset := len(arg) + 2

	queryData := fmt.Sprintf(`
		SELECT p.kode_proyek, p.kode_mitra, m.nama, p.judul, p.deskripsi, p.kebutuhan_tim,
		       p.teknologi, p.status, p.alasan_penolakan, p.dibuat_pada
		FROM proyek p
		JOIN mitra m ON m.kode_mitra = p.kode_mitra
		%s
		%s
		LIMIT $%d OFFSET $%d
	`, klausaWhere, orderBy, idxLimit, idxOffset)

	rows, err := r.db.QueryContext(ctx, queryData, argData...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	hasil := make([]service.ProyekRecord, 0)
	for rows.Next() {
		rec, err := r.scanProyek(rows)
		if err != nil {
			return nil, 0, err
		}
		hasil = append(hasil, *rec)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return hasil, total, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func (r *ProyekRepo) scanProyek(scanner rowScanner) (*service.ProyekRecord, error) {
	var rec service.ProyekRecord
	var kebutuhan sql.NullString
	var alasan sql.NullString
	var teknologi []string

	err := scanner.Scan(
		&rec.KodeProyek,
		&rec.KodeMitra,
		&rec.NamaMitra,
		&rec.Judul,
		&rec.Deskripsi,
		&kebutuhan,
		r.pgMap.SQLScanner(&teknologi),
		&rec.Status,
		&alasan,
		&rec.DibuatPada,
	)
	if err != nil {
		return nil, err
	}

	if kebutuhan.Valid {
		v := kebutuhan.String
		rec.KebutuhanTim = &v
	}
	if alasan.Valid {
		v := alasan.String
		rec.AlasanPenolakan = &v
	}
	rec.Teknologi = nonNilSlice(teknologi)
	return &rec, nil
}

func nonNilSlice(s []string) []string {
	if len(s) == 0 {
		return []string{}
	}
	return s
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}
