package ratelimiter

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

func RateLimitMiddleware(limiter *TokenBucket, rateLimitCounter prometheus.Counter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.Allow() {
				rateLimitCounter.Inc()

				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
