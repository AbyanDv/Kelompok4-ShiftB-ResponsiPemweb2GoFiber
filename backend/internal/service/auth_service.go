package service

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"simorg/internal/apperror"
	"simorg/internal/auth"
	"simorg/internal/config"
	"simorg/internal/model"
	"simorg/internal/repository"
)

type AuthService struct {
	repo repository.UserRepository
	cfg  *config.Config
}

func NewAuthService(repo repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{repo: repo, cfg: cfg}
}

// LoginResult adalah data yang dikembalikan endpoint login.
type LoginResult struct {
	Token     string             `json:"token"`
	TokenType string             `json:"token_type"`
	ExpiresIn int64              `json:"expires_in"`
	User      model.UserResponse `json:"user"`
}

// ProfileResponse menambahkan tanggal bergabung khusus untuk endpoint profil.
type ProfileResponse struct {
	model.UserResponse
	CreatedAt time.Time `json:"created_at"`
}

func (s *AuthService) Register(nama, email, password string) (*model.UserResponse, error) {
	nama = strings.TrimSpace(nama)
	email = strings.ToLower(strings.TrimSpace(email))

	if _, err := s.repo.FindByEmail(email); err == nil {
		return nil, apperror.Conflict("Email sudah terdaftar")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.Internal(err)
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	// Role selalu user; permintaan publik tidak boleh membuat admin.
	user := &model.User{
		Nama:     nama,
		Email:    email,
		Password: hash,
		Role:     model.RoleUser,
	}

	if err := s.repo.Create(user); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apperror.Conflict("Email sudah terdaftar")
		}
		return nil, apperror.Internal(err)
	}

	res := user.ToResponse()
	return &res, nil
}

func (s *AuthService) Login(email, password string) (*LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.repo.FindByEmail(email)
	if err != nil {
		// Pesan disamakan agar tidak membocorkan email mana yang salah.
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.Unauthorized("Email atau password salah")
		}
		return nil, apperror.Internal(err)
	}

	if !auth.CheckPassword(user.Password, password) {
		return nil, apperror.Unauthorized("Email atau password salah")
	}

	token, expiresIn, err := auth.GenerateToken(user.ID, user.Role, s.cfg.JWTSecret, s.cfg.JWTExpireHours)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &LoginResult{
		Token:     token,
		TokenType: "Bearer",
		ExpiresIn: expiresIn,
		User:      user.ToResponse(),
	}, nil
}

func (s *AuthService) Profile(userID uint) (*ProfileResponse, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("User tidak ditemukan")
		}
		return nil, apperror.Internal(err)
	}

	return &ProfileResponse{UserResponse: user.ToResponse(), CreatedAt: user.CreatedAt}, nil
}
