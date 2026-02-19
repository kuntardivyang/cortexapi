package adaptive

import (
	"context"
	"log/slog"

	"github.com/kuntardivyang/cortexapi/internal/store"
)

// AdaptiveLimiter makes rate limit decisions based on learned baselines.
type AdaptiveLimiter struct {
	learner          *Learner
	redis            *store.RedisStore
	bufferMultiplier float64
	minSamples       int
	defaultLimit     int
}

func NewAdaptiveLimiter(learner *Learner, redis *store.RedisStore, bufferMult float64, minSamples, defaultLimit int) *AdaptiveLimiter {
	if bufferMult <= 0 {
		bufferMult = 1.5
	}
	if minSamples <= 0 {
		minSamples = 100
	}
	if defaultLimit <= 0 {
		defaultLimit = 100
	}
	return &AdaptiveLimiter{
		learner:          learner,
		redis:            redis,
		bufferMultiplier: bufferMult,
		minSamples:       minSamples,
		defaultLimit:     defaultLimit,
	}
}

// GetLimit returns the adaptive rate limit for a consumer (requests per minute).
func (a *AdaptiveLimiter) GetLimit(consumerID string) int {
	baseline, err := a.learner.GetBaseline(consumerID)
	if err != nil {
		slog.Debug("no baseline found, using default", "consumer", consumerID)
		return a.defaultLimit
	}

	// Adaptive limit = mean + buffer_multiplier * stddev
	adaptiveLimit := float64(baseline.RequestCount) + a.bufferMultiplier*baseline.StddevCount

	// Ensure minimum reasonable limit
	if adaptiveLimit < 10 {
		adaptiveLimit = 10
	}

	return int(adaptiveLimit)
}

// Check performs the adaptive rate limit check.
func (a *AdaptiveLimiter) Check(ctx context.Context, consumerID string) (*store.RateLimitResult, error) {
	if a.redis == nil {
		return &store.RateLimitResult{Allowed: true, Remaining: -1}, nil
	}

	limit := a.GetLimit(consumerID)

	result, err := a.redis.CheckRateLimit(ctx, "adaptive:"+consumerID, limit, 60)
	if err != nil {
		// Fail open
		return &store.RateLimitResult{Allowed: true, Remaining: -1}, nil
	}

	return result, nil
}
