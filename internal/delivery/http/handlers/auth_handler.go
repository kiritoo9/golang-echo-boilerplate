package handlers

import (
	"net"
	"net/http"
	"wecomerz-be/internal/delivery/http/dto"
	"wecomerz-be/internal/usecase"
	"wecomerz-be/pkg/logger"
	"wecomerz-be/pkg/ratelimiter"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type AuthHandler struct {
	authUC      *usecase.AuthUsecase
	rateLimiter *ratelimiter.IPRateLimiter
	db          *gorm.DB
}

func NewAuthHandler(
	authUC *usecase.AuthUsecase,
	db *gorm.DB,
) *AuthHandler {
	return &AuthHandler{
		authUC:      authUC,
		rateLimiter: ratelimiter.NewLoginRateLimiter(),
		db:          db,
	}
}

// Login handles user authentication
// @Summary User login
// @Description Authenticate user with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} dto.LoginResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 429 {object} dto.ErrorResponse
// @Router /login [post]
func (h *AuthHandler) Login(c echo.Context) error {
	// Get client IP for rate limiting
	clientIP := c.RealIP()
	if clientIP == "" {
		// Fallback to RemoteAddr if RealIP is empty
		ip, _, err := net.SplitHostPort(c.Request().RemoteAddr)
		if err == nil {
			clientIP = ip
		} else {
			clientIP = c.Request().RemoteAddr
		}
	}

	// Check rate limiter
	if !h.rateLimiter.Check(clientIP) {
		logger.Warn(
			"rate limit exceeded",
			"ip", clientIP,
		)
		return c.JSON(http.StatusTooManyRequests, dto.ErrorResponse{
			Error: "Too many requests. Please try again later.",
		})
	}

	// Bind and validate request
	var req dto.LoginRequest
	if err := c.Bind(&req); err != nil {
		logger.Error(
			"failed to bind login request",
			"ip", clientIP,
			"err", err,
		)
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid Credential",
		})
	}

	// Validate body
	if err := c.Validate(&req); err != nil {
		logger.Error(
			"failed to validate login request",
			"ip", clientIP,
			"email", req.Email,
			"err", err,
		)
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid Credential",
		})
	}

	// Call usecase
	result, err := h.authUC.Login(req)
	if err != nil {
		logger.Error(
			"failed to login",
			"ip", clientIP,
			"email", req.Email,
			"err", err,
		)
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Log successful login
	logger.Info(
		"user logged in successfully",
		"email", req.Email,
		"ip", clientIP,
	)

	return c.JSON(http.StatusOK, result)
}

// Register handles user + tenant registration
// @Summary User + Tenant Registration
// @Description Register a new user and create a tenant with owner role
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Registration data"
// @Success 200 {object} dto.RegisterResponse
// @Failure 400 {object} dto.ErrorResponse
// @Router /regist [post]
func (h *AuthHandler) Register(c echo.Context) error {
	// Get client IP
	clientIP := c.RealIP()
	if clientIP == "" {
		ip, _, err := net.SplitHostPort(c.Request().RemoteAddr)
		if err == nil {
			clientIP = ip
		} else {
			clientIP = c.Request().RemoteAddr
		}
	}

	// Bind and validate request
	var req dto.RegisterRequest
	if err := c.Bind(&req); err != nil {
		logger.Error(
			"failed to bind register request",
			"ip", clientIP,
			"err", err,
		)
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid request format",
		})
	}

	// Validate using Echo's validator
	if err := c.Validate(&req); err != nil {
		logger.Error(
			"failed to validate register request",
			"ip", clientIP,
			"err", err,
		)
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Validation failed",
		})
	}

	// Call usecase
	result, err := h.authUC.Register(req, h.db)
	if err != nil {
		logger.Error(
			"failed to register",
			"ip", clientIP,
			"email", req.Account.Email,
			"err", err,
		)
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Log successful registration
	logger.Info(
		"user registered successfully",
		"email", req.Account.Email,
		"ip", clientIP,
		"user_id", result.UserID,
		"tenant_id", result.TenantID,
	)

	return c.JSON(http.StatusOK, result)
}

// Logout handles user logout
// @Summary User logout
// @Description Invalidate refresh token by deleting session
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.MessageResponse
// @Failure 401 {object} dto.ErrorResponse
// @Router /logout [get]
func (h *AuthHandler) Logout(c echo.Context) error {
	// Get user_id from context (set by middleware)
	userID := c.Get("user_id")
	if userID == nil {
		logger.Error(
			"failed to logout: user_id not found in context",
			"err", "unauthorized",
		)
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "Unauthorized",
		})
	}

	// Call usecase to delete all sessions for this user
	if err := h.authUC.Logout(userID.(string)); err != nil {
		logger.Error(
			"failed to logout",
			"user_id", userID,
			"err", err,
		)
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "Unauthorized",
		})
	}

	logger.Info(
		"user logged out successfully",
		"user_id", userID,
	)

	return c.JSON(http.StatusOK, dto.MessageResponse{
		Message: "Logout successful",
	})
}

// RefreshToken handles token refresh
// @Summary Refresh access token
// @Description Refresh access and refresh tokens using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} dto.LoginResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Router /refresh_token [post]
func (h *AuthHandler) RefreshToken(c echo.Context) error {
	// Bind and validate request
	var req dto.RefreshTokenRequest
	if err := c.Bind(&req); err != nil {
		logger.Error(
			"failed to bind refresh token request",
			"ip", c.RealIP(),
			"err", err,
		)
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid Credential",
		})
	}

	// Validate using Echo's validator
	if err := c.Validate(&req); err != nil {
		logger.Error(
			"failed to validate refresh token request",
			"ip", c.RealIP(),
			"err", err,
		)
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid Credential",
		})
	}

	// Call usecase
	result, err := h.authUC.RefreshToken(req.RefreshToken)
	if err != nil {
		logger.Error(
			"failed to refresh token",
			"ip", c.RealIP(),
			"err", err,
		)
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: err.Error(),
		})
	}

	logger.Info(
		"token refreshed successfully",
		"ip", c.RealIP(),
	)

	return c.JSON(http.StatusOK, result)
}
