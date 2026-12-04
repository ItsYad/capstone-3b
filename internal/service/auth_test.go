package service

import (
	"context"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type fakeAuthRepo struct {
	data map[string]*Pengguna
}

func (f *fakeAuthRepo) CariPenggunaByIdentitas(ctx context.Context, identitas string) (*Pengguna, error) {
	p, ok := f.data[identitas]
	if !ok {
		return nil, nil
	}
	return p, nil
}

func buatPenggunaContoh(t *testing.T, id int64, identitas, peran, password string) *Pengguna {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("gagal hash password: %v", err)
	}
	return &Pengguna{
		IDPengguna:    id,
		Identitas:     identitas,
		Nama:          "Pengguna Uji",
		Email:         identitas + "@if.its.test",
		Peran:         peran,
		KataSandiHash: string(hash),
	}
}

func TestNewAuthService_SecretPendek(t *testing.T) {
	repo := &fakeAuthRepo{data: map[string]*Pengguna{}}
	if _, err := NewAuthService(repo, "pendek", nil); err == nil {
		t.Fatal("seharusnya gagal jika JWT_SECRET kurang dari 32 karakter")
	}
}

func TestAuthService_LoginDanVerifikasi(t *testing.T) {
	secret := "kunci-rahasia-tim-3b-minimal-32-karakter"
	sekarang := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

	repo := &fakeAuthRepo{
		data: map[string]*Pengguna{
			"KOOR01": buatPenggunaContoh(t, 1, "KOOR01", PeranKoordinator, "rahasia123"),
		},
	}

	svc, err := NewAuthService(repo, secret, func() time.Time { return sekarang })
	if err != nil {
		t.Fatalf("NewAuthService gagal: %v", err)
	}

	// 1. Masukan kosong -> 422 VALIDASI_GAGAL
	_, err = svc.Login(context.Background(), "", "")
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 422 || apiErr.Kode != KodeValidasiGagal {
		t.Fatalf("harus 422 VALIDASI_GAGAL, dapat: %v", err)
	}

	// 2. Login berhasil -> dapat token JWT dan profil tanpa hash
	hasil, err := svc.Login(context.Background(), "KOOR01", "rahasia123")
	if err != nil {
		t.Fatalf("login seharusnya berhasil: %v", err)
	}
	if hasil.Token == "" {
		t.Fatal("token kosong")
	}
	if hasil.Pengguna.Identitas != "KOOR01" || hasil.Pengguna.Peran != PeranKoordinator {
		t.Fatalf("profil pengguna tidak sesuai: %+v", hasil.Pengguna)
	}

	// 3. Verifikasi token yang baru diterbitkan
	klaim, err := svc.VerifikasiToken(hasil.Token)
	if err != nil {
		t.Fatalf("verifikasi token gagal: %v", err)
	}
	if klaim.Identitas != "KOOR01" || klaim.Peran != PeranKoordinator || klaim.IDPengguna != 1 {
		t.Fatalf("klaim token tidak sesuai: %+v", klaim)
	}

	// 4. Token kedaluwarsa setelah lewat 2 jam
	svcLewat, _ := NewAuthService(repo, secret, func() time.Time {
		return sekarang.Add(2*time.Hour + time.Minute)
	})
	_, err = svcLewat.VerifikasiToken(hasil.Token)
	apiErr, ok = AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 401 || apiErr.Kode != KodeTidakTerautentikasi {
		t.Fatalf("token kadaluwarsa harus 401, dapat: %v", err)
	}
}

func TestAuthService_RateLimitLogin(t *testing.T) {
	secret := "kunci-rahasia-tim-3b-minimal-32-karakter"
	sekarang := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

	repo := &fakeAuthRepo{
		data: map[string]*Pengguna{
			"MTR-001": buatPenggunaContoh(t, 2, "MTR-001", PeranMitra, "benar123"),
		},
	}

	svc, _ := NewAuthService(repo, secret, func() time.Time { return sekarang })

	// 5 kali password salah -> selalu 401
	for i := 0; i < 5; i++ {
		_, err := svc.Login(context.Background(), "MTR-001", "salah")
		apiErr, ok := AmbilErrorAPI(err)
		if !ok || apiErr.StatusHTTP != 401 {
			t.Fatalf("percobaan ke-%d seharusnya 401, dapat: %v", i+1, err)
		}
	}

	// Percobaan ke-6 dalam 15 menit -> 429 TERLALU_BANYAK_PERMINTAAN
	_, err := svc.Login(context.Background(), "MTR-001", "benar123")
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 429 || apiErr.Kode != KodeTerlaluBanyakPermintaan {
		t.Fatalf("percobaan ke-6 harus 429 TERLALU_BANYAK_PERMINTAAN, dapat: %v", err)
	}
}

func TestCekPemilikProyek(t *testing.T) {
	if err := CekPemilikProyek(PeranMitra, "MTR-001", "MTR-001"); err != nil {
		t.Fatalf("mitra pemilik seharusnya boleh: %v", err)
	}
	err := CekPemilikProyek(PeranMitra, "MTR-001", "MTR-002")
	apiErr, ok := AmbilErrorAPI(err)
	if !ok || apiErr.StatusHTTP != 403 || apiErr.Kode != KodeDilarang {
		t.Fatalf("mitra lain harus 403 DILARANG, dapat: %v", err)
	}
}
