package routes

import (
	"wekomerz-backend/internal/delivery/http/handler"

	"github.com/labstack/echo/v4"
)

// SetupAuthRoutes configures authentication-related routes
func SetupAuthRoutes(e *echo.Echo, authHandler *handler.AuthHandler) {
	authGroup := e.Group("/api/v1/auth")
	authGroup.POST("/login", authHandler.Login)
	authGroup.POST("/refresh", authHandler.RefreshToken)
}
