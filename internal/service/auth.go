package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	durasiToken          = 2 * time.Hour
	batasGagalLogin      = 5
	jendelaRateLimit     = 15 * time.Minute
	panjangMinSecretJWT  = 32
)

// Pengguna adalah data akun yang diambil dari repository.
type Pengguna struct {
	IDPengguna    int64
	Identitas     string
	Nama          string
	Email         string
	Peran         string
	KataSandiHash string
}

// ProfilPengguna adalah data pengguna yang aman dikirim ke klien (tanpa hash kata sandi).
type ProfilPengguna struct {
	Identitas string `json:"identitas"`
	Nama      string `json:"nama"`
	Email     string `json:"email"`
	Peran     string `json:"peran"`
}

// HasilLogin adalah respons sukses untuk POST /api/v1/auth/login.
type HasilLogin struct {
	Token           string         `json:"token"`
	KedaluwarsaPada time.Time      `json:"kedaluwarsa_pada"`
	Pengguna        ProfilPengguna `json:"pengguna"`
}

// KlaimPengguna berisi identitas pemanggil hasil verifikasi token JWT.
type KlaimPengguna struct {
	IDPengguna int64
	Identitas  string
	Peran      string
}

// klaimJWT adalah isi payload JWT HS256 sesuai Kamus Data Bersama.
type klaimJWT struct {
	IDPengguna int64  `json:"id_pengguna"`
	Peran      string `json:"peran"`
	jwt.RegisteredClaims
}

// AuthRepository adalah kontrak penyimpanan akun yang dipakai oleh AuthService.
type AuthRepository interface {
	CariPenggunaByIdentitas(ctx context.Context, identitas string) (*Pengguna, error)
}

// AuthService menangani proses login, pembuatan JWT, verifikasi JWT, dan cek kepemilikan.
type AuthService struct {
	repo       AuthRepository
	jwtSecret  []byte
	nowFunc    func() time.Time
	mu         sync.Mutex
	gagalLogin map[string][]time.Time
}

// NewAuthService membuat AuthService baru dan memastikan panjang JWT_SECRET minimal 32 karakter.
func NewAuthService(repo AuthRepository, jwtSecret string, nowFunc func() time.Time) (*AuthService, error) {
	if utf8.RuneCountInString(strings.TrimSpace(jwtSecret)) < panjangMinSecretJWT {
		return nil, errors.New("JWT_SECRET minimal 32 karakter")
	}
	if nowFunc == nil {
		nowFunc = time.Now
	}
	return &AuthService{
		repo:       repo,
		jwtSecret:  []byte(jwtSecret),
		nowFunc:    nowFunc,
		gagalLogin: make(map[string][]time.Time),
	}, nil
}

// Login memvalidasi masukan, mengecek batas percobaan gagal, mencocokkan password bcrypt, dan menerbitkan JWT.
func (s *AuthService) Login(ctx context.Context, identitas, kataSandi string) (*HasilLogin, error) {
	identitas = strings.TrimSpace(identitas)
	detail := map[string]any{}

	if identitas == "" {
		detail["identitas"] = "identitas wajib diisi"
	}
	if strings.TrimSpace(kataSandi) == "" {
		detail["kata_sandi"] = "kata sandi wajib diisi"
	}
	if len(detail) > 0 {
		return nil, errValidasiGagal("Data login tidak lengkap", detail)
	}

	sekarang := s.nowFunc()
	if s.terlaluBanyakGagal(identitas, sekarang) {
		return nil, errTerlaluBanyak("Terlalu banyak percobaan login gagal, coba lagi nanti")
	}

	pengguna, err := s.repo.CariPenggunaByIdentitas(ctx, identitas)
	if err != nil || pengguna == nil {
		s.catatGagal(identitas, sekarang)
		return nil, errTidakTerautentikasi("Identitas atau kata sandi salah")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(pengguna.KataSandiHash), []byte(kataSandi)); err != nil {
		s.catatGagal(identitas, sekarang)
		return nil, errTidakTerautentikasi("Identitas atau kata sandi salah")
	}

	s.resetGagal(identitas)

	kedaluwarsa := sekarang.Add(durasiToken)
	klaim := klaimJWT{
		IDPengguna: pengguna.IDPengguna,
		Peran:      pengguna.Peran,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   pengguna.Identitas,
			IssuedAt:  jwt.NewNumericDate(sekarang),
			ExpiresAt: jwt.NewNumericDate(kedaluwarsa),
		},
	}

	tokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, klaim)
	tokenStr, err := tokenObj.SignedString(s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &HasilLogin{
		Token:           tokenStr,
		KedaluwarsaPada: kedaluwarsa,
		Pengguna: ProfilPengguna{
			Identitas: pengguna.Identitas,
			Nama:      pengguna.Nama,
			Email:     pengguna.Email,
			Peran:     pengguna.Peran,
		},
	}, nil
}

// VerifikasiToken memvalidasi tanda tangan HS256 dan masa berlaku JWT.
func (s *AuthService) VerifikasiToken(tokenString string) (*KlaimPengguna, error) {
	if strings.TrimSpace(tokenString) == "" {
		return nil, errTidakTerautentikasi("Token tidak boleh kosong")
	}

	klaim := &klaimJWT{}
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithTimeFunc(s.nowFunc),
	)

	token, err := parser.ParseWithClaims(tokenString, klaim, func(t *jwt.Token) (any, error) {
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid || klaim.Subject == "" || klaim.Peran == "" {
		return nil, errTidakTerautentikasi("Token tidak valid atau sudah kedaluwarsa")
	}

	return &KlaimPengguna{
		IDPengguna: klaim.IDPengguna,
		Identitas:  klaim.Subject,
		Peran:      klaim.Peran,
	}, nil
}

// CekPemilikProyek memastikan mitra hanya boleh mengubah/mengajukan proyek miliknya sendiri.
func CekPemilikProyek(peran, identitasJWT, kodeMitraProyek string) error {
	if peran == PeranKoordinator {
		return nil
	}
	if peran == PeranMitra && identitasJWT == kodeMitraProyek {
		return nil
	}
	return errDilarang("Anda tidak berhak mengakses proyek milik mitra lain")
}

func (s *AuthService) terlaluBanyakGagal(identitas string, sekarang time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	batasWaktu := sekarang.Add(-jendelaRateLimit)
	riwayat := s.gagalLogin[identitas]
	masihAktif := make([]time.Time, 0, len(riwayat))
	for _, t := range riwayat {
		if t.After(batasWaktu) {
			masihAktif = append(masihAktif, t)
		}
	}
	s.gagalLogin[identitas] = masihAktif
	return len(masihAktif) >= batasGagalLogin
}

func (s *AuthService) catatGagal(identitas string, sekarang time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gagalLogin[identitas] = append(s.gagalLogin[identitas], sekarang)
}

func (s *AuthService) resetGagal(identitas string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.gagalLogin, identitas)
}
