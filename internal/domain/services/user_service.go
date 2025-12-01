// internal/domain/services/user_service.go
package services

import (
	"context"
	"errors"

	"job-matching/internal/config"
	"job-matching/internal/domain/entities"
	"job-matching/internal/domain/repositories"
	"job-matching/internal/pkg/logger"
	"job-matching/internal/pkg/utils"
)

var (
	ErrUserNotFoundService = errors.New("user not found")
	ErrInvalidOldPassword  = errors.New("invalid old password")
)

type UserService struct {
	cfg       *config.Config
	log       *logger.Logger
	userRepo  repositories.UserRepository
	tokenRepo repositories.TokenRepository
}

func NewUserService(
	cfg *config.Config,
	log *logger.Logger,
	userRepo repositories.UserRepository,
	tokenRepo repositories.TokenRepository,
) *UserService {
	return &UserService{
		cfg:       cfg,
		log:       log,
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
	}
}

func (s *UserService) GetProfile(ctx context.Context, userID uint) (*entities.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFoundService
	}

	return user.ToResponse(), nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID uint, req *entities.UpdateProfileRequest) (*entities.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFoundService
	}

	user.Name = req.Name

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	s.log.Infow("User profile updated", "user_id", userID)
	return user.ToResponse(), nil
}

func (s *UserService) ChangePassword(ctx context.Context, userID uint, req *entities.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFoundService
	}

	// Verify old password
	if !utils.CheckPasswordHash(req.OldPassword, user.Password) {
		return ErrInvalidOldPassword
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	user.Password = hashedPassword

	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	// Invalidate all refresh tokens for security
	s.tokenRepo.DeleteByUserID(ctx, user.ID)

	s.log.Infow("User password changed", "user_id", userID)
	return nil
}

func (s *UserService) ListUsers(ctx context.Context, offset, limit int) ([]*entities.UserResponse, error) {
	users, err := s.userRepo.List(ctx, offset, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]*entities.UserResponse, len(users))
	for i, user := range users {
		responses[i] = user.ToResponse()
	}

	return responses, nil
}
