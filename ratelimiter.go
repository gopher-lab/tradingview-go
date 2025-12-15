package tradingview

import (
	"sync"
	"time"
)

// rateLimiter implements a token bucket rate limiter
type rateLimiter struct {
	mu         sync.Mutex
	tokens     float64
	maxTokens  float64
	refillRate float64
	lastRefill time.Time
	logger     Logger
}

func newRateLimiter(maxRequests, requestsPerSecond float64, logger Logger) *rateLimiter {
	return &rateLimiter{
		tokens:     maxRequests,
		maxTokens:  maxRequests,
		refillRate: requestsPerSecond,
		lastRefill: time.Now(),
		logger:     logger,
	}
}

func (r *rateLimiter) wait() {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(r.lastRefill).Seconds()
	r.tokens = min(r.maxTokens, r.tokens+elapsed*r.refillRate)
	r.lastRefill = now

	if r.tokens < 1 {
		waitTime := (1 - r.tokens) / r.refillRate

		if r.logger != nil {
			r.logger.Warnf("Rate limit hit, waiting %.2fs", waitTime)
		}

		r.mu.Unlock()
		time.Sleep(time.Duration(waitTime * float64(time.Second)))
		r.mu.Lock()

		now = time.Now()
		elapsed = now.Sub(r.lastRefill).Seconds()
		r.tokens = min(r.maxTokens, r.tokens+elapsed*r.refillRate)
		r.lastRefill = now
	}

	r.tokens--
}

func (r *rateLimiter) adjust(factor float64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.refillRate *= factor
	if r.refillRate < 0.1 {
		r.refillRate = 0.1
	}
	if r.refillRate > 10 {
		r.refillRate = 10
	}
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

