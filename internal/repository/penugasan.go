package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ItsYad/capstone-3b/internal/service"
)

// PenugasanRepo mengimplementasikan PenugasanRepository, MassalRepository, dan PenugasanPeranRepository.
type PenugasanRepo struct {
	db *sql.DB
}

var _ service.PenugasanRepository = (*PenugasanRepo)(nil)
var _ service.MassalRepository = (*PenugasanRepo)(nil)
var _ service.PenugasanPeranRepository = (*PenugasanRepo)(nil)

// NewPenugasanRepo membuat instance PenugasanRepo baru.
func NewPenugasanRepo(db *sql.DB) *PenugasanRepo {
	return &PenugasanRepo{db: db}
}

// CariKelompokByKode mengambil ringkasan kelompok berdasarkan kode_kelompok.
func (r *PenugasanRepo) CariKelompokByKode(ctx context.Context, kodeKelompok string) (*service.InfoKelompok, error) {
	var item service.InfoKelompok
	var pembimbing sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT kode_kelompok, nama_kelompok, pembimbing
		FROM kelompok
		WHERE kode_kelompok = $1
	`, kodeKelompok).Scan(&item.KodeKelompok, &item.NamaKelompok, &pembimbing)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if pembimbing.Valid {
		v := pembimbing.String
		item.Pembimbing = &v
	}
	return &item, nil
}

// CariProyekByKode mengambil ringkasan proyek beserta info mitra.
func (r *PenugasanRepo) CariProyekByKode(ctx context.Context, kodeProyek string) (*service.InfoProyek, error) {
	var item service.InfoProyek
	var kodeMitra, namaMitra sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT p.kode_proyek, p.judul, p.kode_mitra, m.nama, p.status
		FROM proyek p
		LEFT JOIN mitra m ON m.kode_mitra = p.kode_mitra
		WHERE p.kode_proyek = $1
	`, kodeProyek).Scan(&item.KodeProyek, &item.Judul, &kodeMitra, &namaMitra, &item.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if kodeMitra.Valid {
		v := kodeMitra.String
		item.KodeMitra = &v
	}
	if namaMitra.Valid {
		v := namaMitra.String
		item.NamaMitra = &v
	}
	return &item, nil
}

// CekKelompokPunyaPenugasanAktif mengecek apakah kelompok sudah punya penugasan aktif.
func (r *PenugasanRepo) CekKelompokPunyaPenugasanAktif(ctx context.Context, kodeKelompok string) (bool, error) {
	var ada bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM penugasan
			WHERE kode_kelompok = $1 AND status <> 'dibatalkan'
		)
	`, kodeKelompok).Scan(&ada)
	return ada, err
}

// CariPenugasanByID mengambil detail satu penugasan lengkap beserta anggotanya.
func (r *PenugasanRepo) CariPenugasanByID(ctx context.Context, idPenugasan int64) (*service.PenugasanItem, error) {
	return ambilPenugasanLengkap(ctx, r.db, idPenugasan)
}

// BuatPenugasan menugaskan satu kelompok ke proyek terbit secara atomik (M3-05).
func (r *PenugasanRepo) BuatPenugasan(ctx context.Context, input service.InputBuatPenugasan) (*service.PenugasanItem, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	idOleh, err := cariIDPengguna(ctx, tx, input.Oleh)
	if err != nil {
		return nil, err
	}

	var statusProyek string
	err = tx.QueryRowContext(ctx, `
		SELECT status FROM proyek WHERE kode_proyek = $1 FOR UPDATE
	`, input.KodeProyek).Scan(&statusProyek)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &service.ErrorAPI{StatusHTTP: http.StatusNotFound, Kode: service.KodeTidakDitemukan, Pesan: "Proyek tidak ditemukan"}
	}
	if err != nil {
		return nil, err
	}
	if statusProyek == service.StatusProyekPenuh {
		return nil, &service.ErrorAPI{StatusHTTP: http.StatusConflict, Kode: service.KodeKuotaHabis, Pesan: "Kuota proyek sudah penuh"}
	}
	if statusProyek != service.StatusProyekTerbit {
		return nil, &service.ErrorAPI{StatusHTTP: http.StatusConflict, Kode: service.KodeProyekBelumTerbit, Pesan: "Proyek belum berstatus terbit"}
	}

	var idPenugasan int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO penugasan (kode_kelompok, kode_proyek, status, ditetapkan_oleh, dibuat_pada)
		VALUES ($1, $2, 'draf', $3, $4)
		RETURNING id_penugasan
	`, input.KodeKelompok, input.KodeProyek, idOleh, input.Waktu).Scan(&idPenugasan)
	if err != nil {
		return nil, petakanGalatPenugasan(err)
	}

	if _, err := tx.ExecContext(ctx, `UPDATE proyek SET status = 'penuh' WHERE kode_proyek = $1`, input.KodeProyek); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO riwayat_penugasan (id_penugasan, aksi, dari_kode_proyek, ke_kode_proyek, alasan, oleh, waktu)
		VALUES ($1, 'tetapkan', NULL, $2, NULL, $3, $4)
	`, idPenugasan, input.KodeProyek, idOleh, input.Waktu); err != nil {
		return nil, err
	}

	item, err := ambilPenugasanLengkap(ctx, tx, idPenugasan)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return item, nil
}

// PindahPenugasan memindahkan penugasan ke proyek tujuan dalam satu transaksi (M3-06).
func (r *PenugasanRepo) PindahPenugasan(ctx context.Context, input service.InputPindahPenugasan) (*service.PenugasanItem, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	idOleh, err := cariIDPengguna(ctx, tx, input.Oleh)
	if err != nil {
		return nil, err
	}

	// Kunci proyek asal dan tujuan berurutan menurut kode_proyek agar tidak deadlock.
	urutanProyek := []string{input.DariKodeProyek, input.KeKodeProyek}
	sort.Strings(urutanProyek)
	statusMap := map[string]string{}
	rows, err := tx.QueryContext(ctx, `
		SELECT kode_proyek, status FROM proyek WHERE kode_proyek = ANY($1) ORDER BY kode_proyek FOR UPDATE
	`, urutanProyek)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var kp, st string
		if err := rows.Scan(&kp, &st); err != nil {
			rows.Close()
			return nil, err
		}
		statusMap[kp] = st
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	stTujuan, adaTujuan := statusMap[input.KeKodeProyek]
	if !adaTujuan {
		return nil, &service.ErrorAPI{StatusHTTP: http.StatusNotFound, Kode: service.KodeTidakDitemukan, Pesan: "Proyek tujuan tidak ditemukan"}
	}
	if stTujuan == service.StatusProyekPenuh {
		return nil, &service.ErrorAPI{StatusHTTP: http.StatusConflict, Kode: service.KodeKuotaHabis, Pesan: "Kuota proyek tujuan sudah penuh"}
	}
	if stTujuan != service.StatusProyekTerbit {
		return nil, &service.ErrorAPI{StatusHTTP: http.StatusConflict, Kode: service.KodeProyekBelumTerbit, Pesan: "Proyek tujuan belum berstatus terbit"}
	}

	var kodeKelompok, statusLama string
	var diumumkanLama sql.NullTime
	err = tx.QueryRowContext(ctx, `
		SELECT kode_kelompok, status, diumumkan_pada
		FROM penugasan
		WHERE id_penugasan = $1
		FOR UPDATE
	`, input.IDPenugasan).Scan(&kodeKelompok, &statusLama, &diumumkanLama)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &service.ErrorAPI{StatusHTTP: http.StatusNotFound, Kode: service.KodeTidakDitemukan, Pesan: "Penugasan tidak ditemukan"}
	}
	if err != nil {
		return nil, err
	}
	if statusLama == service.StatusPenugasanDibatalkan {
		return nil, &service.ErrorAPI{StatusHTTP: http.StatusConflict, Kode: service.KodeStatusTidakValid, Pesan: "Penugasan sudah dibatalkan"}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE penugasan SET status = 'dibatalkan', alasan = $2 WHERE id_penugasan = $1
	`, input.IDPenugasan, input.Alasan); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE proyek SET status = 'terbit' WHERE kode_proyek = $1`, input.DariKodeProyek); err != nil {
		return nil, err
	}

	var diumumkanBaru any
	if statusLama == service.StatusPenugasanDiumumkan {
		if diumumkanLama.Valid {
			diumumkanBaru = diumumkanLama.Time
		} else {
			diumumkanBaru = input.Waktu
		}
	}

	var idBaru int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO penugasan (kode_kelompok, kode_proyek, status, alasan, ditetapkan_oleh, dibuat_pada, diumumkan_pada)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id_penugasan
	`, kodeKelompok, input.KeKodeProyek, statusLama, input.Alasan, idOleh, input.Waktu, diumumkanBaru).Scan(&idBaru)
	if err != nil {
		return nil, petakanGalatPenugasan(err)
	}

	if _, err := tx.ExecContext(ctx, `UPDATE proyek SET status = 'penuh' WHERE kode_proyek = $1`, input.KeKodeProyek); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO riwayat_penugasan (id_penugasan, aksi, dari_kode_proyek, ke_kode_proyek, alasan, oleh, waktu)
		VALUES ($1, 'pindah', $2, $3, $4, $5, $6)
	`, idBaru, input.DariKodeProyek, input.KeKodeProyek, input.Alasan, idOleh, input.Waktu); err != nil {
		return nil, err
	}

	item, err := ambilPenugasanLengkap(ctx, tx, idBaru)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return item, nil
}

// BatalPenugasan membatalkan penugasan aktif dan mengembalikan status proyek menjadi terbit (M3-06).
func (r *PenugasanRepo) BatalPenugasan(ctx context.Context, input service.InputBatalPenugasan) (*service.PenugasanItem, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	idOleh, err := cariIDPengguna(ctx, tx, input.Oleh)
	if err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `SELECT status FROM proyek WHERE kode_proyek = $1 FOR UPDATE`, input.KodeProyek); err != nil {
		return nil, err
	}

	var statusLama string
	err = tx.QueryRowContext(ctx, `
		SELECT status FROM penugasan WHERE id_penugasan = $1 FOR UPDATE
	`, input.IDPenugasan).Scan(&statusLama)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &service.ErrorAPI{StatusHTTP: http.StatusNotFound, Kode: service.KodeTidakDitemukan, Pesan: "Penugasan tidak ditemukan"}
	}
	if err != nil {
		return nil, err
	}
	if statusLama == service.StatusPenugasanDibatalkan {
		return nil, &service.ErrorAPI{StatusHTTP: http.StatusConflict, Kode: service.KodeStatusTidakValid, Pesan: "Penugasan sudah dibatalkan sebelumnya"}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE penugasan SET status = 'dibatalkan', alasan = $2 WHERE id_penugasan = $1
	`, input.IDPenugasan, input.Alasan); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE proyek SET status = 'terbit' WHERE kode_proyek = $1`, input.KodeProyek); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO riwayat_penugasan (id_penugasan, aksi, dari_kode_proyek, ke_kode_proyek, alasan, oleh, waktu)
		VALUES ($1, 'batal', $2, NULL, $3, $4, $5)
	`, input.IDPenugasan, input.KodeProyek, input.Alasan, idOleh, input.Waktu); err != nil {
		return nil, err
	}

	item, err := ambilPenugasanLengkap(ctx, tx, input.IDPenugasan)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return item, nil
}

// UmumkanSemuaDraf mengumumkan semua penugasan berstatus draf dalam satu transaksi (M3-08).
func (r *PenugasanRepo) UmumkanSemuaDraf(ctx context.Context, oleh string, waktu time.Time) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	idOleh, err := cariIDPengguna(ctx, tx, oleh)
	if err != nil {
		return 0, err
	}

	rows, err := tx.QueryContext(ctx, `
		UPDATE penugasan
		SET status = 'diumumkan', diumumkan_pada = $1
		WHERE status = 'draf'
		RETURNING id_penugasan, kode_proyek
	`, waktu)
	if err != nil {
		return 0, err
	}

	type idProyek struct {
		id         int64
		kodeProyek string
	}
	daftar := []idProyek{}
	for rows.Next() {
		var item idProyek
		if err := rows.Scan(&item.id, &item.kodeProyek); err != nil {
			rows.Close()
			return 0, err
		}
		daftar = append(daftar, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()

	for _, d := range daftar {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO riwayat_penugasan (id_penugasan, aksi, dari_kode_proyek, ke_kode_proyek, alasan, oleh, waktu)
			VALUES ($1, 'umumkan', NULL, $2, NULL, $3, $4)
		`, d.id, d.kodeProyek, idOleh, waktu); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(daftar), nil
}

// DaftarRiwayat mengambil daftar riwayat perubahan penugasan terpaginasi (M3-10).
func (r *PenugasanRepo) DaftarRiwayat(ctx context.Context, halaman, perHalaman int) ([]service.RiwayatPenugasanItem, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM riwayat_penugasan`).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (halaman - 1) * perHalaman
	rows, err := r.db.QueryContext(ctx, `
		SELECT rp.id_riwayat, rp.id_penugasan, rp.aksi, rp.dari_kode_proyek, rp.ke_kode_proyek,
		       rp.alasan, pg.identitas, rp.waktu
		FROM riwayat_penugasan rp
		JOIN pengguna pg ON pg.id_pengguna = rp.oleh
		ORDER BY rp.waktu DESC, rp.id_riwayat DESC
		LIMIT $1 OFFSET $2
	`, perHalaman, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	hasil := []service.RiwayatPenugasanItem{}
	for rows.Next() {
		var item service.RiwayatPenugasanItem
		var dari, ke, alasan sql.NullString
		if err := rows.Scan(
			&item.IDRiwayat,
			&item.IDPenugasan,
			&item.Aksi,
			&dari,
			&ke,
			&alasan,
			&item.Oleh,
			&item.Waktu,
		); err != nil {
			return nil, 0, err
		}
		if dari.Valid {
			v := dari.String
			item.DariKodeProyek = &v
		}
		if ke.Valid {
			v := ke.String
			item.KeKodeProyek = &v
		}
		if alasan.Valid {
			v := alasan.String
			item.Alasan = &v
		}
		hasil = append(hasil, item)
	}
	return hasil, total, rows.Err()
}

// -----------------------------------------------------------------------------
// Implementasi MassalRepository (M3-07)
// -----------------------------------------------------------------------------

type massalTxRepo struct {
	tx *sql.Tx
}

// JalankanTransaksiMassal membuka satu transaksi untuk penugasan massal CSV.
func (r *PenugasanRepo) JalankanTransaksiMassal(ctx context.Context, fn func(tx service.MassalTxRepository) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err := fn(&massalTxRepo{tx: tx}); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *massalTxRepo) KunciProyekBerurutan(ctx context.Context, daftarKodeProyek []string) (map[string]service.InfoProyekMassal, error) {
	hasil := make(map[string]service.InfoProyekMassal)
	if len(daftarKodeProyek) == 0 {
		return hasil, nil
	}

	rows, err := m.tx.QueryContext(ctx, `
		SELECT kode_proyek, status
		FROM proyek
		WHERE kode_proyek = ANY($1)
		ORDER BY kode_proyek
		FOR UPDATE
	`, daftarKodeProyek)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var info service.InfoProyekMassal
		if err := rows.Scan(&info.KodeProyek, &info.Status); err != nil {
			return nil, err
		}
		hasil[info.KodeProyek] = info
	}
	return hasil, rows.Err()
}

func (m *massalTxRepo) AmbilInfoKelompok(ctx context.Context, daftarKodeKelompok []string) (map[string]service.InfoKelompokMassal, error) {
	hasil := make(map[string]service.InfoKelompokMassal)
	if len(daftarKodeKelompok) == 0 {
		return hasil, nil
	}

	rows, err := m.tx.QueryContext(ctx, `
		SELECT k.kode_kelompok,
		       EXISTS(
		           SELECT 1 FROM penugasan p
		           WHERE p.kode_kelompok = k.kode_kelompok AND p.status <> 'dibatalkan'
		       ) AS sudah_ditugaskan
		FROM kelompok k
		WHERE k.kode_kelompok = ANY($1)
	`, daftarKodeKelompok)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var info service.InfoKelompokMassal
		if err := rows.Scan(&info.KodeKelompok, &info.SudahDitugaskan); err != nil {
			return nil, err
		}
		hasil[info.KodeKelompok] = info
	}
	return hasil, rows.Err()
}

func (m *massalTxRepo) SimpanPenugasanMassal(ctx context.Context, baris []service.BarisPenugasanMassal, idKoordinator int64, waktu time.Time) ([]service.PenugasanItem, error) {
	hasil := make([]service.PenugasanItem, 0, len(baris))
	for _, b := range baris {
		var idPenugasan int64
		err := m.tx.QueryRowContext(ctx, `
			INSERT INTO penugasan (kode_kelompok, kode_proyek, status, ditetapkan_oleh, dibuat_pada)
			VALUES ($1, $2, 'draf', $3, $4)
			RETURNING id_penugasan
		`, b.KodeKelompok, b.KodeProyek, idKoordinator, waktu).Scan(&idPenugasan)
		if err != nil {
			return nil, petakanGalatPenugasan(err)
		}

		if _, err := m.tx.ExecContext(ctx, `
			UPDATE proyek SET status = 'penuh' WHERE kode_proyek = $1
		`, b.KodeProyek); err != nil {
			return nil, err
		}

		if _, err := m.tx.ExecContext(ctx, `
			INSERT INTO riwayat_penugasan (id_penugasan, aksi, dari_kode_proyek, ke_kode_proyek, alasan, oleh, waktu)
			VALUES ($1, 'tetapkan', NULL, $2, NULL, $3, $4)
		`, idPenugasan, b.KodeProyek, idKoordinator, waktu); err != nil {
			return nil, err
		}

		item, err := ambilPenugasanLengkap(ctx, m.tx, idPenugasan)
		if err != nil {
			return nil, err
		}
		hasil = append(hasil, *item)
	}
	return hasil, nil
}

// -----------------------------------------------------------------------------
// Implementasi PenugasanPeranRepository (M3-09)
// -----------------------------------------------------------------------------

// AmbilPenugasanUntukPeran mengambil daftar penugasan terpaginasi sesuai filter kepemilikan peran.
func (r *PenugasanRepo) AmbilPenugasanUntukPeran(ctx context.Context, filter service.FilterPenugasan) ([]service.PenugasanItem, int, error) {
	whereClause := "WHERE 1=1"
	args := []any{}

	tambahArg := func(nilai any) string {
		args = append(args, nilai)
		return fmt.Sprintf("$%d", len(args))
	}

	if filter.Status != "" {
		whereClause += " AND pn.status = " + tambahArg(filter.Status)
	}

	switch filter.Peran {
	case service.PeranMahasiswa:
		ph := tambahArg(filter.Identitas)
		whereClause += " AND EXISTS (SELECT 1 FROM anggota_kelompok ak WHERE ak.kode_kelompok = pn.kode_kelompok AND ak.nrp = " + ph + ")"
	case service.PeranDosen:
		whereClause += " AND k.pembimbing = " + tambahArg(filter.Identitas)
	case service.PeranMitra:
		whereClause += " AND pr.kode_mitra = " + tambahArg(filter.Identitas)
	case service.PeranKoordinator:
		// Koordinator melihat semua penugasan.
	default:
		return []service.PenugasanItem{}, 0, nil
	}

	queryTotal := `
		SELECT COUNT(*)
		FROM penugasan pn
		JOIN kelompok k ON k.kode_kelompok = pn.kode_kelompok
		JOIN proyek pr ON pr.kode_proyek = pn.kode_proyek
		` + whereClause

	var total int
	if err := r.db.QueryRowContext(ctx, queryTotal, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (filter.Halaman - 1) * filter.PerHalaman
	limitPH := tambahArg(filter.PerHalaman)
	offsetPH := tambahArg(offset)

	queryData := `
		SELECT pn.id_penugasan, pn.kode_kelompok, k.nama_kelompok, k.pembimbing,
		       pn.kode_proyek, pr.judul, pr.kode_mitra, m.nama,
		       pn.status, pn.alasan, pn.dibuat_pada, pn.diumumkan_pada
		FROM penugasan pn
		JOIN kelompok k ON k.kode_kelompok = pn.kode_kelompok
		JOIN proyek pr ON pr.kode_proyek = pn.kode_proyek
		LEFT JOIN mitra m ON m.kode_mitra = pr.kode_mitra
		` + whereClause + `
		ORDER BY pn.dibuat_pada DESC, pn.id_penugasan DESC
		LIMIT ` + limitPH + ` OFFSET ` + offsetPH

	rows, err := r.db.QueryContext(ctx, queryData, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	hasil := []service.PenugasanItem{}
	for rows.Next() {
		item, err := scanPenugasanBaris(rows)
		if err != nil {
			return nil, 0, err
		}
		hasil = append(hasil, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	for i := range hasil {
		anggota, err := ambilAnggotaKelompok(ctx, r.db, hasil[i].KodeKelompok)
		if err != nil {
			return nil, 0, err
		}
		hasil[i].Anggota = anggota
	}

	return hasil, total, nil
}

// -----------------------------------------------------------------------------
// Helper SQL
// -----------------------------------------------------------------------------

type queryable interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func cariIDPengguna(ctx context.Context, q queryable, identitas string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id_pengguna FROM pengguna WHERE identitas = $1`, identitas).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, &service.ErrorAPI{
			StatusHTTP: http.StatusUnauthorized,
			Kode:       service.KodeTidakTerautentikasi,
			Pesan:      "Akun pengguna tidak ditemukan",
		}
	}
	return id, err
}

func ambilPenugasanLengkap(ctx context.Context, q queryable, idPenugasan int64) (*service.PenugasanItem, error) {
	row := q.QueryRowContext(ctx, `
		SELECT pn.id_penugasan, pn.kode_kelompok, k.nama_kelompok, k.pembimbing,
		       pn.kode_proyek, pr.judul, pr.kode_mitra, m.nama,
		       pn.status, pn.alasan, pn.dibuat_pada, pn.diumumkan_pada
		FROM penugasan pn
		JOIN kelompok k ON k.kode_kelompok = pn.kode_kelompok
		JOIN proyek pr ON pr.kode_proyek = pn.kode_proyek
		LEFT JOIN mitra m ON m.kode_mitra = pr.kode_mitra
		WHERE pn.id_penugasan = $1
	`, idPenugasan)

	item, err := scanPenugasanBaris(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	anggota, err := ambilAnggotaKelompok(ctx, q, item.KodeKelompok)
	if err != nil {
		return nil, err
	}
	item.Anggota = anggota
	return &item, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanPenugasanBaris(s scanner) (service.PenugasanItem, error) {
	var item service.PenugasanItem
	var pembimbing, kodeMitra, namaMitra, alasan sql.NullString
	var diumumkan sql.NullTime

	err := s.Scan(
		&item.IDPenugasan,
		&item.KodeKelompok,
		&item.NamaKelompok,
		&pembimbing,
		&item.KodeProyek,
		&item.JudulProyek,
		&kodeMitra,
		&namaMitra,
		&item.Status,
		&alasan,
		&item.DibuatPada,
		&diumumkan,
	)
	if err != nil {
		return item, err
	}
	if pembimbing.Valid {
		v := pembimbing.String
		item.Pembimbing = &v
	}
	if kodeMitra.Valid {
		v := kodeMitra.String
		item.KodeMitra = &v
	}
	if namaMitra.Valid {
		v := namaMitra.String
		item.NamaMitra = &v
	}
	if alasan.Valid {
		v := alasan.String
		item.Alasan = &v
	}
	if diumumkan.Valid {
		t := diumumkan.Time
		item.DiumumkanPada = &t
	}
	item.Anggota = []service.AnggotaPenugasan{}
	return item, nil
}

func ambilAnggotaKelompok(ctx context.Context, q queryable, kodeKelompok string) ([]service.AnggotaPenugasan, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT ak.nrp, pg.nama, ak.angkatan, ak.peran_tim
		FROM anggota_kelompok ak
		JOIN pengguna pg ON pg.identitas = ak.nrp
		WHERE ak.kode_kelompok = $1
		ORDER BY ak.nrp ASC
	`, kodeKelompok)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	daftar := []service.AnggotaPenugasan{}
	for rows.Next() {
		var a service.AnggotaPenugasan
		var angkatan sql.NullInt16
		var peranTim sql.NullString
		if err := rows.Scan(&a.NRP, &a.Nama, &angkatan, &peranTim); err != nil {
			return nil, err
		}
		if angkatan.Valid {
			v := angkatan.Int16
			a.Angkatan = &v
		}
		if peranTim.Valid {
			v := peranTim.String
			a.PeranTim = &v
		}
		daftar = append(daftar, a)
	}
	return daftar, rows.Err()
}

func petakanGalatPenugasan(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "uq_penugasan_proyek_aktif":
			return &service.ErrorAPI{
				StatusHTTP: http.StatusConflict,
				Kode:       service.KodeKuotaHabis,
				Pesan:      "Proyek sudah memiliki kelompok aktif",
			}
		case "uq_penugasan_aktif":
			return &service.ErrorAPI{
				StatusHTTP: http.StatusConflict,
				Kode:       service.KodeKelompokSudahDitugaskan,
				Pesan:      "Kelompok sudah memiliki penugasan aktif",
			}
		}
	}
	return err
}
