package handler

import (
	"wekomerz-backend/internal/config"
	"wekomerz-backend/internal/usecase"
	"wekomerz-backend/pkg/response"
	"wekomerz-backend/pkg/utils"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	authUsecase *usecase.AuthUsecase
	config      *config.Config
	validator   *validator.Validate
}

func NewAuthHandler(authUsecase *usecase.AuthUsecase, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		authUsecase: authUsecase,
		config:      cfg,
		validator:   validator.New(),
	}
}

// Login authenticates a user and returns JWT tokens
// @Summary User login
// @Description Authenticate user with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body usecase.LoginRequest true "Login credentials"
// @Success 200 {object} response.Response{data=usecase.LoginResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c echo.Context) error {
	var req usecase.LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if err := h.validator.Struct(req); err != nil {
		return response.BadRequest(c, utils.GetValidationErrors(err))
	}

	result, err := h.authUsecase.Login(req)
	if err != nil {
		return response.Unauthorized(c, err.Error())
	}

	return response.Success(c, "Login successful", result)
}

// RefreshToken generates new access token from refresh token
// @Summary Refresh access token
// @Description Generate new access token using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body usecase.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} response.Response{data=usecase.LoginResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c echo.Context) error {
	var req usecase.RefreshTokenRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if err := h.validator.Struct(req); err != nil {
		return response.BadRequest(c, utils.GetValidationErrors(err))
	}

	result, err := h.authUsecase.RefreshToken(req)
	if err != nil {
		return response.Unauthorized(c, err.Error())
	}

	return response.Success(c, "Token refreshed successfully", result)
}
