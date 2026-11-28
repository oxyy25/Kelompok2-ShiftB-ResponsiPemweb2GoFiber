package service

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"lab-booking/internal/config"
	"lab-booking/internal/dto"
	"lab-booking/internal/model"
	"lab-booking/internal/repository"
	"lab-booking/internal/util"
)

var (
	ErrEmailTerdaftar     = errors.New("email sudah terdaftar")
	ErrKredensialSalah    = errors.New("email atau password salah")
	ErrAkunTidakDitemukan = errors.New("akun tidak ditemukan")
	ErrTidakAdaPerubahan  = errors.New("tidak ada data yang diubah")
)

type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	User      *model.User
}

type AuthService struct {
	users repository.UserRepository
	cfg   *config.Config
}

func NewAuthService(users repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{users: users, cfg: cfg}
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func (s *AuthService) Register(req dto.RegisterRequest) (*model.User, error) {
	email := normalizeEmail(req.Email)

	_, err := s.users.CariByEmail(email)
	if err == nil {
		return nil, ErrEmailTerdaftar
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hash, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Nama:     strings.TrimSpace(req.Nama),
		Email:    email,
		Password: hash,
		Role:     model.RoleMahasiswa, // registrasi publik selalu mahasiswa
	}
	if err := s.users.Buat(user); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrEmailTerdaftar
		}
		return nil, err
	}
	return user, nil
}

func (s *AuthService) Login(req dto.LoginRequest) (*LoginResult, error) {
	user, err := s.users.CariByEmail(normalizeEmail(req.Email))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrKredensialSalah
		}
		return nil, err
	}
	if !util.CheckPassword(user.Password, req.Password) {
		return nil, ErrKredensialSalah
	}

	token, exp, err := util.GenerateToken(s.cfg, user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, ExpiresAt: exp, User: user}, nil
}

func (s *AuthService) Profil(userID uint) (*model.User, error) {
	user, err := s.users.CariByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAkunTidakDitemukan
		}
		return nil, err
	}
	return user, nil
}

func (s *AuthService) UbahProfil(userID uint, req dto.UpdateProfilRequest) (*model.User, error) {
	nama := strings.TrimSpace(req.Nama)
	if nama == "" && req.Password == "" {
		return nil, ErrTidakAdaPerubahan
	}

	user, err := s.Profil(userID)
	if err != nil {
		return nil, err
	}

	if nama != "" {
		user.Nama = nama
	}
	if req.Password != "" {
		hash, err := util.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		user.Password = hash
	}

	if err := s.users.Ubah(user); err != nil {
		return nil, err
	}
	return user, nil
}