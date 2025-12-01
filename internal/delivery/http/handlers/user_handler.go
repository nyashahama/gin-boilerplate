// internal/delivery/http/handlers/user_handler.go
package handlers

import (
	"net/http"

	"job-matching/internal/domain/entities"
	"job-matching/internal/domain/services"
	"job-matching/internal/pkg/logger"
	"job-matching/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *services.UserService
	log         *logger.Logger
}

func NewUserHandler(userService *services.UserService, log *logger.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		log:         log,
	}
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	profile, err := h.userService.GetProfile(c.Request.Context(), userID.(uint))
	if err != nil {
		if err == services.ErrUserNotFoundService {
			response.Error(c, http.StatusNotFound, "User not found")
			return
		}
		h.log.Errorw("Failed to get profile", "error", err)
		response.Error(c, http.StatusInternalServerError, "Failed to retrieve profile")
		return
	}

	response.Success(c, http.StatusOK, "Profile retrieved successfully", profile)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req entities.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	profile, err := h.userService.UpdateProfile(c.Request.Context(), userID.(uint), &req)
	if err != nil {
		if err == services.ErrUserNotFoundService {
			response.Error(c, http.StatusNotFound, "User not found")
			return
		}
		h.log.Errorw("Failed to update profile", "error", err)
		response.Error(c, http.StatusInternalServerError, "Failed to update profile")
		return
	}

	response.Success(c, http.StatusOK, "Profile updated successfully", profile)
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req entities.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	err := h.userService.ChangePassword(c.Request.Context(), userID.(uint), &req)
	if err != nil {
		if err == services.ErrUserNotFoundService {
			response.Error(c, http.StatusNotFound, "User not found")
			return
		}
		if err == services.ErrInvalidOldPassword {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		h.log.Errorw("Failed to change password", "error", err)
		response.Error(c, http.StatusInternalServerError, "Failed to change password")
		return
	}

	response.Success(c, http.StatusOK, "Password changed successfully", nil)
}
