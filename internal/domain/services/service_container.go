// // internal/domain/services/service_container.go
package services

//
// import (
// 	"job-matching/internal/config"
// 	"job-matching/internal/domain/repositories"
// 	"job-matching/pkg/logger"
// )
//
// type ServiceContainer struct {
// 	Config *config.Config
// 	Logger *logger.Logger
//
// 	UserService  *UserService
// 	AuthService  *AuthService
// 	EmailService *EmailService
// }
//
// func NewServiceContainer(
// 	cfg *config.Config,
// 	log *logger.Logger,
// 	userRepo repositories.UserRepository,
// 	tokenRepo repositories.TokenRepository,
// ) *ServiceContainer {
// 	emailService := NewEmailService(cfg, log)
// 	authService := NewAuthService(cfg, log, userRepo, tokenRepo)
// 	userService := NewUserService(cfg, log, userRepo, authService)
//
// 	return &ServiceContainer{
// 		Config:       cfg,
// 		Logger:       log,
// 		UserService:  userService,
// 		AuthService:  authService,
// 		EmailService: emailService,
// 	}
// }
