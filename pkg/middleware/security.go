package middleware

import (
	"github.com/labstack/echo/v4"
)

// SecurityHeaders adds security-related HTTP headers to responses
// This middleware helps protect against various web vulnerabilities
func SecurityHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Prevent clickjacking attacks
		c.Response().Header().Set("X-Frame-Options", "DENY")

		// Prevent MIME type sniffing
		c.Response().Header().Set("X-Content-Type-Options", "nosniff")

		// Enable XSS protection
		c.Response().Header().Set("X-XSS-Protection", "1; mode=block")

		// Enforce HTTPS for 1 year (include subdomains)
		c.Response().Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

		// Prevent referrer leakage
		c.Response().Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Control feature policy
		c.Response().Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		return next(c)
	}
}
