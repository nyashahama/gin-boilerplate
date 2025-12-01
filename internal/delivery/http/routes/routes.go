// internal/delivery/http/routes/routes.go
package routes

import (
	config "job-matching/internal/config"
	"job-matching/internal/delivery/http/handlers"
	"job-matching/internal/delivery/http/middleware"
	"job-matching/internal/domain/services"
	"job-matching/internal/infrastructure/database"
	"job-matching/internal/pkg/logger"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	cfg *config.Config,
	container *services.ServiceContainer,
	log *logger.Logger,
) {
	// Apply global middleware
	router.Use(middleware.CORS(cfg))
	router.Use(log.GinLogger())

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler(cfg, container.Cache.(*database.DB), container.Cache)
	authHandler := handlers.NewAuthHandler(container.AuthService, container.EmailService, log)
	userHandler := handlers.NewUserHandler(container.UserService, log)

	// Health check routes
	router.GET("/health", healthHandler.Check)
	router.GET("/ready", healthHandler.Ready)
	router.GET("/live", healthHandler.Live)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.Auth(cfg))
		{
			// Auth
			protected.POST("/auth/logout", authHandler.Logout)

			// Users
			users := protected.Group("/users")
			{
				users.GET("/me", userHandler.GetProfile)
				users.PUT("/me", userHandler.UpdateProfile)
				users.PUT("/me/password", userHandler.ChangePassword)
			}
		}
	}
}
