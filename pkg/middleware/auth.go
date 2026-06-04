package middleware

import (
	"net/http"
	"strings"
	"wecomerz-be/pkg/jwt"

	"github.com/labstack/echo/v4"
)

// AuthMiddleware validates JWT token from Authorization header
func AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Get Authorization header
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"error": "Missing access token",
			})
		}

		// Extract token from "Bearer {token}"
		tokenString := authHeader
		if strings.Contains(authHeader, "Bearer") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		}

		// Validate token
		claims, err := jwt.ValidateToken(tokenString)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"error": "Invalid access token",
			})
		}

		// Store claims in context for use in handlers
		c.Set("user_id", claims.UserID)
		c.Set("tenant_id", claims.TenantID)
		c.Set("role", claims.Role)
		c.Set("email", claims.Email)

		return next(c)
	}
}
