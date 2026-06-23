package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/pkg/response"
	"github.com/naren/b2b-backend/pkg/validator"
)

type AuthHandler struct {
	authUseCase usecases.AuthUseCase
	validator   *validator.CustomValidator
}

func NewAuthHandler(authUseCase usecases.AuthUseCase, validator *validator.CustomValidator) *AuthHandler {
	return &AuthHandler{
		authUseCase: authUseCase,
		validator:   validator,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.authUseCase.Register(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, usecases.ErrUserExists) {
			response.Error(c, http.StatusConflict, err.Error(), nil)
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "User registered successfully. Verification email sent.", res)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.authUseCase.Login(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, usecases.ErrInvalidCreds) {
			response.Unauthorized(c, err.Error())
			return
		}
		if errors.Is(err, usecases.ErrUserNotVerified) {
			response.Error(c, http.StatusForbidden, err.Error(), nil)
			return
		}
		if errors.Is(err, usecases.ErrUserInactive) {
			response.Error(c, http.StatusForbidden, err.Error(), nil)
			return
		}
		if errors.Is(err, usecases.ErrAccountLocked) {
			response.Error(c, http.StatusLocked, err.Error(), nil)
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Login successful", res)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}

	userID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	accessToken, _ := c.Get("AccessToken")
	tokenStr, _ := accessToken.(string)

	// In real application, compute the remaining expiry of JWT dynamically.
	// For simplicity, we blacklist the token for standard access token duration: 15m.
	err := h.authUseCase.Logout(c.Request.Context(), userID, tokenStr, 15*time.Minute)
	if err != nil {
		response.InternalServerError(c, "Logout failed")
		return
	}

	response.Success(c, http.StatusOK, "Logout successful", nil)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.authUseCase.Refresh(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "Invalid or expired refresh token", nil)
		return
	}

	response.Success(c, http.StatusOK, "Tokens refreshed successfully", res)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	err := h.authUseCase.ForgotPassword(c.Request.Context(), req)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Password reset email sent (if email exists)", nil)
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	err := h.authUseCase.ResetPassword(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Password has been reset successfully", nil)
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	uID, exists := c.Get("UserID")
	userID, ok := uID.(uuid.UUID)
	if !exists || !ok {
		response.Unauthorized(c, "Unauthorized request")
		return
	}

	err := h.authUseCase.ChangePassword(c.Request.Context(), userID, req)
	if err != nil {
		if errors.Is(err, usecases.ErrInvalidOldPassword) {
			response.BadRequest(c, err.Error(), nil)
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Password changed successfully", nil)
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	// Support both Query parameter and JSON body
	token := c.Query("token")
	if token == "" {
		var req dto.VerifyEmailRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Token is required", nil)
			return
		}
		token = req.Token
	}

	err := h.authUseCase.VerifyEmail(c.Request.Context(), dto.VerifyEmailRequest{Token: token})
	if err != nil {
		response.BadRequest(c, "Invalid or expired verification token", nil)
		return
	}

	response.Success(c, http.StatusOK, "Email verified successfully", nil)
}

func (h *AuthHandler) ResendVerification(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required" validate:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	err := h.authUseCase.ResendVerification(c.Request.Context(), req.Email)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Verification email resent successfully", nil)
}
