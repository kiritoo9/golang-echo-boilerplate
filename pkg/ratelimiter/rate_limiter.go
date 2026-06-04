package ratelimiter

import (
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// IPRateLimiter manages rate limiting per IP address
type IPRateLimiter struct {
	ips map[string]*rate.Limiter
	mu  sync.Mutex
	r   rate.Limit // requests per second
	b   int        // burst size
}

// NewIPRateLimiter creates a new IP rate limiter
// r: requests per time unit
// b: burst size
func NewIPRateLimiter(r rate.Limit, b int) *IPRateLimiter {
	return &IPRateLimiter{
		ips: make(map[string]*rate.Limiter),
		r:   r,
		b:   b,
	}
}

// GetLimiter returns a rate limiter for the given IP address
func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	i.mu.Lock()
	defer i.mu.Unlock()

	limiter, exists := i.ips[ip]
	if !exists {
		limiter = rate.NewLimiter(i.r, i.b)
		i.ips[ip] = limiter
	}

	return limiter
}

// RemoveIP removes an IP from the rate limiter (for cleanup)
func (i *IPRateLimiter) RemoveIP(ip string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.ips, ip)
}

// Middleware returns an Echo middleware for rate limiting
func (i *IPRateLimiter) Middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "Unable to determine IP", http.StatusInternalServerError)
			return
		}

		limiter := i.GetLimiter(ip)
		if !limiter.Allow() {
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}

		next(w, r)
	}
}

// NewLoginRateLimiter creates a rate limiter for login endpoint
// 5 requests per 10 minutes = 0.083 requests per second
func NewLoginRateLimiter() *IPRateLimiter {
	return NewIPRateLimiter(rate.Every(10*time.Minute/5), 5)
}

// Check checks if a request from the given IP is allowed
func (i *IPRateLimiter) Check(ip string) bool {
	limiter := i.GetLimiter(ip)
	return limiter.Allow()
}
