package middleware

import (
	"context"
	"net/http"

	"github.com/kuntardivyang/cortexapi/internal/store"
)

type contextKey string

const ConsumerKey contextKey = "consumer"

func APIKeyAuth(s *store.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				apiKey = r.URL.Query().Get("api_key")
			}

			if apiKey == "" {
				http.Error(w, `{"error":"missing API key"}`, http.StatusUnauthorized)
				return
			}

			consumer, err := s.GetConsumerByAPIKey(apiKey)
			if err != nil {
				http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
				return
			}
			if consumer == nil {
				http.Error(w, `{"error":"invalid API key"}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), ConsumerKey, consumer)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetConsumer(r *http.Request) *store.Consumer {
	val := r.Context().Value(ConsumerKey)
	if val == nil {
		return nil
	}
	return val.(*store.Consumer)
}
