// internal/domain/services/auth_service.go
package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"job-matching/internal/config"
	"job-matching/internal/domain/entities"
	"job-matching/internal/domain/repositories"
	"job-matching/internal/pkg/logger"
	"job-matching/internal/pkg/utils"
)

var (
	ErrUserExists         = errors.New("user with this email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInactiveAccount    = errors.New("account is deactivated")
	ErrInvalidToken       = errors.New("invalid refresh token")
	ErrExpiredToken       = errors.New("refresh token expired")
	ErrUserNotFound       = errors.New("user not found")
)

type AuthService struct {
	cfg       *config.Config
	log       *logger.Logger
	userRepo  repositories.UserRepository
	tokenRepo repositories.TokenRepository
}

func NewAuthService(
	cfg *config.Config,
	log *logger.Logger,
	userRepo repositories.UserRepository,
	tokenRepo repositories.TokenRepository,
) *AuthService {
	return &AuthService{
		cfg:       cfg,
		log:       log,
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
	}
}

func (s *AuthService) Register(ctx context.Context, req *entities.RegisterRequest) (*entities.User, error) {
	// Check if user exists
	existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrUserExists
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &entities.User{
		Email:    req.Email,
		Password: hashedPassword,
		Name:     req.Name,
		Role:     "user",
		IsActive: true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	s.log.Infow("User registered successfully", "email", user.Email, "id", user.ID)
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, req *entities.LoginRequest) (*entities.AuthResponse, error) {
	// Find user
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	// Check password
	if !utils.CheckPasswordHash(req.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	// Check if user is active
	if !user.IsActive {
		return nil, ErrInactiveAccount
	}

	// Generate tokens
	accessToken, err := utils.GenerateToken(user.ID, user.Email, s.cfg.JWT.Secret, s.cfg.JWT.AccessTokenExpiry)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.generateRefreshToken()
	if err != nil {
		return nil, err
	}

	// Save refresh token
	tokenModel := &entities.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshTokenExpiry),
	}

	if err := s.tokenRepo.Save(ctx, tokenModel); err != nil {
		return nil, err
	}

	s.log.Infow("User logged in successfully", "email", user.Email, "id", user.ID)

	return &entities.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user.ToResponse(),
	}, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*entities.AuthResponse, error) {
	// Find refresh token
	token, err := s.tokenRepo.FindByToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}
	if token == nil {
		return nil, ErrInvalidToken
	}

	// Check expiry
	if time.Now().After(token.ExpiresAt) {
		s.tokenRepo.Delete(ctx, refreshToken)
		return nil, ErrExpiredToken
	}

	// Get user
	user, err := s.userRepo.FindByID(ctx, token.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	// Generate new tokens
	accessToken, err := utils.GenerateToken(user.ID, user.Email, s.cfg.JWT.Secret, s.cfg.JWT.AccessTokenExpiry)
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := s.generateRefreshToken()
	if err != nil {
		return nil, err
	}

	// Delete old refresh token
	s.tokenRepo.Delete(ctx, refreshToken)

	// Save new refresh token
	tokenModel := &entities.RefreshToken{
		UserID:    user.ID,
		Token:     newRefreshToken,
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshTokenExpiry),
	}

	if err := s.tokenRepo.Save(ctx, tokenModel); err != nil {
		return nil, err
	}

	return &entities.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		User:         user.ToResponse(),
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.tokenRepo.Delete(ctx, refreshToken)
}

func (s *AuthService) generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
