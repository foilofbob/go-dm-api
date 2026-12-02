package auth

import (
	"net/http"
	"sync"
	"time"
)

// RateLimiter tracks request counts per IP
type RateLimiter struct {
	limits map[string]*RequestLimit
	mutex  sync.RWMutex
}

// RequestLimit holds the count and reset time for a specific IP
type RequestLimit struct {
	count     int
	resetTime time.Time
}

var rateLimiter = &RateLimiter{
	limits: make(map[string]*RequestLimit),
}

// NewRateLimiter creates a new rate limiter instance
func NewRateLimiter() *RateLimiter {
	return rateLimiter
}

// Middleware for rate limiting
func RateLimitMiddleware(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := getClientIP(r)
			
			if !rateLimiter.isAllowed(ip, maxRequests, window) {
				// Add CORS headers to the rate limit error response
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}

// isAllowed checks if a request from an IP is allowed
func (rl *RateLimiter) isAllowed(ip string, maxRequests int, window time.Duration) bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()
	
	// Clean up old entries
	for ipAddr, limit := range rl.limits {
		if now.After(limit.resetTime) {
			delete(rl.limits, ipAddr)
		}
	}

	// Check if IP exists in limits
	limit, exists := rl.limits[ip]
	if !exists {
		// Create new limit for this IP
		rl.limits[ip] = &RequestLimit{
			count:     1,
			resetTime: now.Add(window),
		}
		return true
	}

	// Reset if window has passed
	if now.After(limit.resetTime) {
		limit.count = 1
		limit.resetTime = now.Add(window)
		return true
	}

	// Check if within limit
	if limit.count < maxRequests {
		limit.count++
		return true
	}

	return false
}

