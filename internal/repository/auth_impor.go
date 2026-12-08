package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ItsYad/capstone-3b/internal/service"
)

// AuthImporRepo mengimplementasikan AuthRepository dan ImporRepository untuk PostgreSQL.
type AuthImporRepo struct {
	db *sql.DB
}

var _ service.AuthRepository = (*AuthImporRepo)(nil)
var _ service.ImporRepository = (*AuthImporRepo)(nil)

// NewAuthImporRepo membuat instance AuthImporRepo baru.
func NewAuthImporRepo(db *sql.DB) *AuthImporRepo {
	return &AuthImporRepo{db: db}
}

// CariPenggunaByIdentitas mencari akun pengguna berdasarkan identitas login (NRP/kode_dosen/kode_mitra/koordinator).
func (r *AuthImporRepo) CariPenggunaByIdentitas(ctx context.Context, identitas string) (*service.Pengguna, error) {
	var p service.Pengguna
	err := r.db.QueryRowContext(ctx, `
		SELECT id_pengguna, identitas, nama, email, peran, kata_sandi_hash
		FROM pengguna
		WHERE identitas = $1
	`, identitas).Scan(&p.IDPengguna, &p.Identitas, &p.Nama, &p.Email, &p.Peran, &p.KataSandiHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// SimpanPengguna menyimpan atau memperbarui akun pengguna secara idempoten berdasarkan identitas.
func (r *AuthImporRepo) SimpanPengguna(ctx context.Context, pengguna service.Pengguna) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO pengguna (identitas, nama, email, peran, kata_sandi_hash)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (identitas) DO UPDATE SET
			nama = EXCLUDED.nama,
			email = EXCLUDED.email,
			peran = EXCLUDED.peran,
			kata_sandi_hash = EXCLUDED.kata_sandi_hash
	`, pengguna.Identitas, pengguna.Nama, pengguna.Email, pengguna.Peran, pengguna.KataSandiHash)
	return err
}

// SimpanMitra menyimpan akun mitra (jika belum ada) sekaligus data mitra secara idempoten.
func (r *AuthImporRepo) SimpanMitra(ctx context.Context, mitra service.DataMitraImpor) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO pengguna (identitas, nama, email, peran, kata_sandi_hash)
		VALUES ($1, $2, $3, 'mitra', $4)
		ON CONFLICT (identitas) DO UPDATE SET
			nama = EXCLUDED.nama,
			email = EXCLUDED.email
	`, mitra.KodeMitra, mitra.Nama, mitra.KontakEmail, mitra.KataSandiHash)
	if err != nil {
		return err
	}

	var deskripsi any
	if mitra.Deskripsi != "" {
		deskripsi = mitra.Deskripsi
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO mitra (kode_mitra, nama, kontak_email, deskripsi, status)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (kode_mitra) DO UPDATE SET
			nama = EXCLUDED.nama,
			kontak_email = EXCLUDED.kontak_email,
			deskripsi = EXCLUDED.deskripsi,
			status = EXCLUDED.status
	`, mitra.KodeMitra, mitra.Nama, mitra.KontakEmail, deskripsi, mitra.Status)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// SimpanKelompok menyimpan atau memperbarui kelompok berdasarkan kode_kelompok.
func (r *AuthImporRepo) SimpanKelompok(ctx context.Context, kelompok service.DataKelompokImpor) error {
	var pembimbing any
	if kelompok.Pembimbing != "" {
		pembimbing = kelompok.Pembimbing
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO kelompok (kode_kelompok, nama_kelompok, pembimbing)
		VALUES ($1, $2, $3)
		ON CONFLICT (kode_kelompok) DO UPDATE SET
			nama_kelompok = EXCLUDED.nama_kelompok,
			pembimbing = EXCLUDED.pembimbing
	`, kelompok.KodeKelompok, kelompok.NamaKelompok, pembimbing)
	return err
}

// CekKelompokAda memeriksa apakah kode_kelompok sudah terdaftar.
func (r *AuthImporRepo) CekKelompokAda(ctx context.Context, kodeKelompok string) (bool, error) {
	var ada bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM kelompok WHERE kode_kelompok = $1)
	`, kodeKelompok).Scan(&ada)
	return ada, err
}

// SimpanAnggotaKelompok menyimpan atau memperbarui anggota kelompok berdasarkan (kode_kelompok, nrp).
func (r *AuthImporRepo) SimpanAnggotaKelompok(ctx context.Context, anggota service.DataAnggotaImpor) error {
	var peranTim any
	if anggota.PeranTim != "" {
		peranTim = anggota.PeranTim
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO anggota_kelompok (kode_kelompok, nrp, peran_tim, angkatan)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (nrp) DO UPDATE SET
			kode_kelompok = EXCLUDED.kode_kelompok,
			peran_tim = EXCLUDED.peran_tim,
			angkatan = COALESCE(EXCLUDED.angkatan, anggota_kelompok.angkatan)
	`, anggota.KodeKelompok, anggota.NRP, peranTim, anggota.Angkatan)
	return err
}
