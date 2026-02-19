package middleware

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/kuntardivyang/cortexapi/internal/store"
)

func RateLimit(redis *store.RedisStore, defaultLimit int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if redis == nil {
				next.ServeHTTP(w, r)
				return
			}

			// Determine key and limit
			key := r.RemoteAddr
			limit := defaultLimit

			consumer := GetConsumer(r)
			if consumer != nil {
				key = consumer.ID
				if consumer.RateLimit > 0 {
					limit = consumer.RateLimit
				}
			}

			if limit <= 0 {
				next.ServeHTTP(w, r)
				return
			}

			result, err := redis.CheckRateLimit(r.Context(), key, limit, 60)
			if err != nil {
				// Fail open on Redis errors
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", result.ResetAt.Unix()))

			if !result.Allowed {
				http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
