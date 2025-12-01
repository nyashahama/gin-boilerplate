// internal/domain/services/container.go
package services

import (
	"job-matching/internal/config"
	"job-matching/internal/domain/repositories"
	"job-matching/internal/infrastructure/cache"
	"job-matching/internal/infrastructure/email"
	"job-matching/internal/pkg/logger"
)

// ServiceContainer holds all application services
type ServiceContainer struct {
	Config *config.Config
	Logger *logger.Logger

	AuthService  *AuthService
	UserService  *UserService
	EmailService email.Service
	Cache        cache.Service
}

// NewServiceContainer creates a new service container with all dependencies
func NewServiceContainer(
	cfg *config.Config,
	log *logger.Logger,
	userRepo repositories.UserRepository,
	tokenRepo repositories.TokenRepository,
	emailService email.Service,
	cacheService cache.Service,
) *ServiceContainer {
	authService := NewAuthService(cfg, log, userRepo, tokenRepo)
	userService := NewUserService(cfg, log, userRepo, tokenRepo)

	return &ServiceContainer{
		Config:       cfg,
		Logger:       log,
		AuthService:  authService,
		UserService:  userService,
		EmailService: emailService,
		Cache:        cacheService,
	}
}
