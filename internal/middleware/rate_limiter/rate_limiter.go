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

				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte("Rate limit exceeded"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}