package middleware

import (
	"net/http"
	"sync"
	"time"

	chimw "github.com/go-chi/chi/v5/middleware"
)

type CircuitBreaker struct {
	mu           sync.RWMutex
	failures     int
	threshold    int
	resetTimeout time.Duration
	state        cbState
	lastFailure  time.Time
}

type cbState int

const (
	cbClosed cbState = iota
	cbOpen
	cbHalfOpen
)

func NewCircuitBreaker(threshold int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		threshold:    threshold,
		resetTimeout: resetTimeout,
		state:        cbClosed,
	}
}

func (cb *CircuitBreaker) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !cb.allowRequest() {
			http.Error(w, `{"error":"service unavailable (circuit open)"}`, http.StatusServiceUnavailable)
			return
		}

		ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)

		if ww.Status() >= 500 {
			cb.recordFailure()
		} else {
			cb.recordSuccess()
		}
	})
}

func (cb *CircuitBreaker) allowRequest() bool {
	cb.mu.RLock()
	state := cb.state
	lastFail := cb.lastFailure
	cb.mu.RUnlock()

	switch state {
	case cbClosed:
		return true
	case cbOpen:
		if time.Since(lastFail) > cb.resetTimeout {
			cb.mu.Lock()
			cb.state = cbHalfOpen
			cb.mu.Unlock()
			return true
		}
		return false
	case cbHalfOpen:
		return true
	}
	return true
}

func (cb *CircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures++
	cb.lastFailure = time.Now()
	if cb.failures >= cb.threshold {
		cb.state = cbOpen
	}
}

func (cb *CircuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if cb.state == cbHalfOpen {
		cb.state = cbClosed
		cb.failures = 0
	}
}
