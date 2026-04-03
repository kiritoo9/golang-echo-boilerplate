package middleware

import "github.com/labstack/echo/v4"

// SecurityHeadersMiddleware adds security headers to all responses
func SecurityHeadersMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Prevent MIME type sniffing
			c.Response().Header().Set("X-Content-Type-Options", "nosniff")

			// Prevent clickjacking
			c.Response().Header().Set("X-Frame-Options", "DENY")

			// Enable XSS protection (obsolete but kept for legacy browsers)
			c.Response().Header().Set("X-XSS-Protection", "1; mode=block")

			// Content Security Policy
			// Only allow resources from same origin
			c.Response().Header().Set("Content-Security-Policy",
				"default-src 'self'; "+
					"script-src 'self' 'unsafe-inline' 'unsafe-eval'; "+
					"style-src 'self' 'unsafe-inline'; "+
					"img-src 'self' data: https:; "+
					"font-src 'self' data:; "+
					"connect-src 'self'; "+
					"frame-ancestors 'none'; "+
					"base-uri 'self'; "+
					"form-action 'self';")

			// Strict Transport Security (HTTPS only)
			// Only enable this if you're using HTTPS
			// c.Response().Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

			// Referrer Policy
			c.Response().Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

			// Permissions Policy (formerly Feature Policy)
			c.Response().Header().Set("Permissions-Policy",
				"geolocation=(), "+
					"microphone=(), "+
					"camera=(), "+
					"payment=(), "+
					"usb=()")

			return next(c)
		}
	}
}
