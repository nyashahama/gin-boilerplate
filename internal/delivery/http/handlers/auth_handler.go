// internal/delivery/http/handlers/auth_handler.go
package handlers

import (
	"job-matching/internal/domain/entities"
	"job-matching/internal/domain/services"
	"job-matching/internal/infrastructure/email"
	"job-matching/internal/pkg/logger"
	"job-matching/internal/pkg/response"

	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService  *services.AuthService
	emailService email.Service
	log          *logger.Logger
}

func NewAuthHandler(authService *services.AuthService, emailService email.Service, log *logger.Logger) *AuthHandler {
	return &AuthHandler{
		authService:  authService,
		emailService: emailService,
		log:          log,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req entities.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	user, err := h.authService.Register(c.Request.Context(), &req)
	if err != nil {
		if err == services.ErrUserExists {
			response.Error(c, http.StatusConflict, err.Error())
			return
		}
		h.log.Errorw("Failed to register user", "error", err)
		response.Error(c, http.StatusInternalServerError, "Failed to register user")
		return
	}

	// Send welcome email asynchronously
	go func() {
		if err := h.emailService.SendWelcomeEmail(user.Email, user.Name); err != nil {
			h.log.Errorw("Failed to send welcome email", "error", err, "email", user.Email)
		}
	}()

	response.Success(c, http.StatusCreated, "User registered successfully", user.ToResponse())
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req entities.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	authResponse, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		if err == services.ErrInvalidCredentials || err == services.ErrInactiveAccount {
			response.Error(c, http.StatusUnauthorized, err.Error())
			return
		}
		h.log.Errorw("Failed to login", "error", err)
		response.Error(c, http.StatusInternalServerError, "Failed to login")
		return
	}

	response.Success(c, http.StatusOK, "Login successful", authResponse)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req entities.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	authResponse, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		if err == services.ErrInvalidToken || err == services.ErrExpiredToken {
			response.Error(c, http.StatusUnauthorized, err.Error())
			return
		}
		h.log.Errorw("Failed to refresh token", "error", err)
		response.Error(c, http.StatusInternalServerError, "Failed to refresh token")
		return
	}

	response.Success(c, http.StatusOK, "Token refreshed successfully", authResponse)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	refreshToken := c.PostForm("refresh_token")
	if refreshToken == "" {
		var req entities.RefreshTokenRequest
		if err := c.ShouldBindJSON(&req); err == nil {
			refreshToken = req.RefreshToken
		}
	}

	if refreshToken != "" {
		if err := h.authService.Logout(c.Request.Context(), refreshToken); err != nil {
			h.log.Errorw("Failed to logout", "error", err)
		}
	}

	response.Success(c, http.StatusOK, "Logged out successfully", nil)
}
