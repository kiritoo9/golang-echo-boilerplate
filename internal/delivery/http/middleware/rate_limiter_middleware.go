package middleware

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/labstack/echo/v4"
	"golang.org/x/time/rate"
)

// RateLimiterConfig holds configuration for rate limiter
type RateLimiterConfig struct {
	// RequestsPerSecond is the number of requests allowed per second
	RequestsPerSecond float64
	// Burst is the maximum burst size
	Burst int
	// GenerateKey generates a unique key for each request
	// Default is to use client IP
	GenerateKey func(c echo.Context) string
	// ErrorHandler is called when rate limit is exceeded
	ErrorHandler func(c echo.Context) error
}

// IPRateLimiter is a rate limiter that limits by IP address
type IPRateLimiter struct {
	ips map[string]*rate.Limiter
	mu  sync.RWMutex
	r   rate.Limit
	b   int
}

// NewIPRateLimiter creates a new IP-based rate limiter
func NewIPRateLimiter(r rate.Limit, b int) *IPRateLimiter {
	return &IPRateLimiter{
		ips: make(map[string]*rate.Limiter),
		r:   r,
		b:   b,
	}
}

// AddIP creates a new rate limiter for an IP if it doesn't exist
func (i *IPRateLimiter) AddIP(ip string) *rate.Limiter {
	i.mu.Lock()
	defer i.mu.Unlock()

	limiter := rate.NewLimiter(i.r, i.b)
	i.ips[ip] = limiter

	return limiter
}

// GetLimiter returns the rate limiter for the provided IP address
func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	i.mu.Lock()
	limiter, exists := i.ips[ip]

	if !exists {
		i.mu.Unlock()
		return i.AddIP(ip)
	}

	i.mu.Unlock()
	return limiter
}

// RateLimiterMiddleware creates a rate limiting middleware
func RateLimiterMiddleware(config RateLimiterConfig) echo.MiddlewareFunc {
	// Default configuration
	if config.RequestsPerSecond <= 0 {
		config.RequestsPerSecond = 10 // Default: 10 requests per second
	}
	if config.Burst <= 0 {
		config.Burst = 20 // Default: 20 burst
	}
	if config.GenerateKey == nil {
		// Default: use client IP
		config.GenerateKey = func(c echo.Context) string {
			return c.RealIP()
		}
	}
	if config.ErrorHandler == nil {
		// Default error handler
		config.ErrorHandler = func(c echo.Context) error {
			return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "Too many requests. Please try again later.",
				},
			})
		}
	}

	// Create rate limiter
	limiter := NewIPRateLimiter(rate.Limit(config.RequestsPerSecond), config.Burst)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Generate key
			key := config.GenerateKey(c)

			// Get limiter for this key
			ipLimiter := limiter.GetLimiter(key)

			// Check if request is allowed
			if !ipLimiter.Allow() {
				return config.ErrorHandler(c)
			}

			return next(c)
		}
	}
}

// AuthRateLimiterConfig returns a rate limiter config for auth endpoints
// Stricter limits: 5 requests per minute, burst of 10
func AuthRateLimiterConfig() RateLimiterConfig {
	return RateLimiterConfig{
		RequestsPerSecond: 5.0 / 60.0, // 5 requests per minute
		Burst:             10,
		ErrorHandler: func(c echo.Context) error {
			return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "Too many authentication attempts. Please try again in a few minutes.",
				},
			})
		},
	}
}

// StandardRateLimiterConfig returns a standard rate limiter config
// Standard limits: 100 requests per second, burst of 200
func StandardRateLimiterConfig() RateLimiterConfig {
	return RateLimiterConfig{
		RequestsPerSecond: 100,
		Burst:             200,
	}
}

// UserIDKeyGenerator generates a rate limiter key based on user ID if authenticated
func UserIDKeyGenerator(c echo.Context) string {
	// Try to get user ID from context
	if userID := c.Get("user_id"); userID != nil {
		return fmt.Sprintf("user:%v", userID)
	}
	// Fallback to IP
	return c.RealIP()
}
