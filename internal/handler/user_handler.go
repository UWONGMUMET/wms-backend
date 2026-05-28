package handler

import (
	"errors"
	"net/http"
	"wms-backend/internal/entity"
	userUsecase "wms-backend/internal/usecase/user"
	"wms-backend/pkg/response"
	"wms-backend/pkg/validator"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userUsecase userUsecase.UseCase
}

func NewUserHandler(uc userUsecase.UseCase) *UserHandler {
	return &UserHandler{
		userUsecase: uc,
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req userUsecase.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		validationErrs := validator.FormatErrors(err)
		if len(validationErrs) > 0 {
			response.BadRequest(c, "Validation failed", validationErrs)
		} else {
			response.BadRequest(c, "Invalid request body", err.Error())
		}
		return
	}

	result, err := h.userUsecase.Register(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrConflict):
			response.Conflict(c, "Email already registered")
		case errors.Is(err, entity.ErrBadRequest):
			response.BadRequest(c, err.Error(), nil)
		default:
			c.Error(err)
			response.InternalServerError(c, "Failed to register user", nil)
		}
		return
	}
	response.Created(c, "User registered successfully", result)
}

func (h *UserHandler) Login(c *gin.Context) {
	var req userUsecase.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	result, err := h.userUsecase.Login(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrInvalidCredentials):
			response.Unauthorized(c, "Invalid email or password")
		case errors.Is(err, entity.ErrForbidden):
			response.Forbidden(c, "Account is inactive")
		default:
			c.Error(err)
			response.InternalServerError(c, "Failed to login", nil)
		}
		return
	}
	response.OK(c, "Login successful", result)
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "Unauthorized")
		return
	}

	result, err := h.userUsecase.GetByID(c.Request.Context(), userID.(string))
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrNotFound):
			response.NotFound(c, "User not found")
		default:
			c.Error(err)
			response.InternalServerError(c, "Failed to get user profile", nil)
		}
		return
	}
	response.OK(c, "Get profile successful", result)
}

func (h *UserHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "refresh_token is required", nil)
		return
	}

	result, err := h.userUsecase.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrTokenInvalid),
			errors.Is(err, entity.ErrTokenExpired):
			response.Unauthorized(c, "Invalid or expired refresh token")
		default:
			c.Error(err)
			response.InternalServerError(c, "Failed to refresh token", nil)
		}
		return
	}
	response.OK(c, "Refresh token successful", result)
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": " Admin only endpoint works!",
		"role": c.GetString("user_role"),
	})
}