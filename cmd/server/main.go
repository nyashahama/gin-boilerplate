// cmd/server/main.go
package main

import (
	"context"
	"fmt"
	"job-matching/internal/config"
	"job-matching/internal/delivery/http/routes"
	"job-matching/internal/domain/repositories"
	"job-matching/internal/domain/services"
	"job-matching/internal/infrastructure/cache"
	"job-matching/internal/infrastructure/database"
	"job-matching/internal/infrastructure/email"
	"job-matching/internal/pkg/logger"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	appLogger := logger.New(cfg.Logging.Level, cfg.Environment)
	defer appLogger.Sync()

	appLogger.Info("Starting application...")

	// Initialize database
	db, err := database.New(&cfg.Database, appLogger)
	if err != nil {
		appLogger.Fatalf("Failed to initialize database: %v", err)
	}

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		appLogger.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Redis cache
	redisClient, err := cache.NewRedis(&cfg.Redis, appLogger)
	if err != nil {
		appLogger.Warnf("Failed to initialize Redis: %v", err)
		// Continue without Redis - implement graceful degradation
	}

	// Initialize email service
	emailService := email.NewSMTPService(&cfg.SMTP, appLogger)

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	tokenRepo := repositories.NewTokenRepository(db)

	// Initialize service container
	serviceContainer := services.NewServiceContainer(
		cfg,
		appLogger,
		userRepo,
		tokenRepo,
		emailService,
		redisClient,
	)

	// Setup Gin
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())

	// Setup routes
	routes.SetupRoutes(router, cfg, serviceContainer, appLogger)

	// Create HTTP server
	srv := &http.Server{
		Addr:           fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:        router,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		IdleTimeout:    cfg.Server.IdleTimeout,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Start server in goroutine
	go func() {
		appLogger.Infof("🚀 Server starting on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		appLogger.Errorf("Server forced to shutdown: %v", err)
	}

	appLogger.Info("Server exited")
}