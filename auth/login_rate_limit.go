package auth

import (
	"fmt"
	"go_dm_api/utils"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// LoginRateLimiter tracks failed login attempts per IP
type LoginRateLimiter struct {
	attempts map[string]*LoginAttempt
	mutex    sync.RWMutex
}

// LoginAttempt holds failed login attempt information
type LoginAttempt struct {
	count       int
	resetTime   time.Time
	lastAttempt time.Time
}

var loginRateLimiter = &LoginRateLimiter{
	attempts: make(map[string]*LoginAttempt),
}

// LoginRateLimitMiddleware limits login attempts
func LoginRateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		utils.EnableCORS(&w)

		if r.Method == "OPTIONS" {
			next.ServeHTTP(w, r)
			return
		}

		ip := getClientIP(r)

		if !loginRateLimiter.isAllowed(ip, 5, 15*time.Minute) {
			log.Println(fmt.Sprintf("Too many login attempts from: %s", ip))
			http.Error(w, "Too Many Login Attempts", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// isAllowed checks if login attempt from IP is allowed
func (rl *LoginRateLimiter) isAllowed(ip string, maxAttempts int, window time.Duration) bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()

	// Clean up old entries
	for ipAddr, attempt := range rl.attempts {
		if now.After(attempt.resetTime) {
			delete(rl.attempts, ipAddr)
		}
	}

	// Check if IP exists in attempts
	attempt, exists := rl.attempts[ip]
	if !exists {
		// Create new attempt for this IP
		rl.attempts[ip] = &LoginAttempt{
			count:       1,
			resetTime:   now.Add(window),
			lastAttempt: now,
		}
		return true
	}

	// Reset if window has passed
	if now.After(attempt.resetTime) {
		attempt.count = 1
		attempt.resetTime = now.Add(window)
		attempt.lastAttempt = now
		return true
	}

	// Check if within limit
	if attempt.count < maxAttempts {
		attempt.count++
		attempt.lastAttempt = now
		return true
	}

	return false
}

// RecordFailedLogin records a failed login attempt
func (rl *LoginRateLimiter) RecordFailedLogin(ip string) {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()

	attempt, exists := rl.attempts[ip]
	if !exists {
		rl.attempts[ip] = &LoginAttempt{
			count:       1,
			resetTime:   now.Add(15 * time.Minute),
			lastAttempt: now,
		}
		return
	}

	attempt.count++
	attempt.lastAttempt = now
}

// RecordSuccessfulLogin clears failed attempts for successful login
func (rl *LoginRateLimiter) RecordSuccessfulLogin(ip string) {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	delete(rl.attempts, ip)
}

// getClientIP gets the real IP address from request
func getClientIP(r *http.Request) string {
	// Try X-Forwarded-For header first (for proxies)
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// Return first IP in list
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Try X-Real-IP header
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return xri
	}

	// Fallback to remote address
	return r.RemoteAddr
}
