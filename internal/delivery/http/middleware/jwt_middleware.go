package middleware

import (
	"net/http"
	"wekomerz-backend/pkg/utils"

	"github.com/labstack/echo/v4"
)

func JWTMiddleware(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get token from Authorization header
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"success": false,
					"error": map[string]interface{}{
						"code":    "UNAUTHORIZED",
						"message": "Missing authorization header",
					},
				})
			}

			// Extract Bearer token
			tokenString := ""
			if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
				tokenString = authHeader[7:]
			} else {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"success": false,
					"error": map[string]interface{}{
						"code":    "UNAUTHORIZED",
						"message": "Invalid authorization header format",
					},
				})
			}

			// Validate access token
			claims, err := utils.ValidateAccessToken(tokenString, secret)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"success": false,
					"error": map[string]interface{}{
						"code":    "UNAUTHORIZED",
						"message": "Invalid or expired access token",
					},
				})
			}

			// Set user claims in context
			c.Set("user_id", claims.UserID)
			c.Set("email", claims.Email)
			c.Set("role", claims.Role)

			return next(c)
		}
	}
}
