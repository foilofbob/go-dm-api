package utils

import (
	"encoding/json"
	"go_dm_api/config"
	"log"
	"net/http"

	"golang.org/x/time/rate"
)

var globalLimiter *rate.Limiter

func init() {
	cfg := config.Cfg()
	globalLimiter = rate.NewLimiter(rate.Limit(cfg.RateLimit.RequestsPerSecond), cfg.RateLimit.Burst)
}

// RateLimitMiddleware applies rate limiting to all requests.
// It uses a global token bucket limiter to prevent abuse.
func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !globalLimiter.Allow() {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Rate limit exceeded. Please try again later.",
			})
			log.Println("Global rate limiter tripped")
			return
		}

		next.ServeHTTP(w, r)
	})
}
