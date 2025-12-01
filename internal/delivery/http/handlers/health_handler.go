// internal/delivery/http/handlers/health_handler.go
package handlers

import (
	config "job-matching/internal/config"
	"job-matching/internal/infrastructure/cache"
	"job-matching/internal/infrastructure/database"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	cfg   *config.Config
	db    *database.DB
	cache cache.Service
}

func NewHealthHandler(cfg *config.Config, db *database.DB, cache cache.Service) *HealthHandler {
	return &HealthHandler{
		cfg:   cfg,
		db:    db,
		cache: cache,
	}
}

func (h *HealthHandler) Check(c *gin.Context) {
	health := gin.H{
		"status": "ok",
		"app":    h.cfg.Name,
		"env":    h.cfg.Environment,
	}

	// Check database
	if err := h.db.Health(); err != nil {
		health["database"] = "unhealthy"
		health["status"] = "degraded"
		c.JSON(http.StatusServiceUnavailable, health)
		return
	}
	health["database"] = "healthy"

	// Check cache (Redis) - optional
	if h.cache != nil {
		if err := h.cache.Ping(c.Request.Context()); err != nil {
			health["cache"] = "unhealthy"
			health["status"] = "degraded"
			// Don't return error - cache is optional
		} else {
			health["cache"] = "healthy"
		}
	}

	c.JSON(http.StatusOK, health)
}

func (h *HealthHandler) Ready(c *gin.Context) {
	// Check if all critical services are ready
	if err := h.db.Health(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not ready",
			"error":  "database unavailable",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}

func (h *HealthHandler) Live(c *gin.Context) {
	// Simple liveness check
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
	})
}
