package tradingview

import (
	"math/rand"
	"sync"
	"time"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// backoff implements exponential backoff with jitter
type backoff struct {
	baseDelay  time.Duration
	maxDelay   time.Duration
	multiplier float64
	attempt    int
	mu         sync.Mutex
}

func newBackoff(baseDelay, maxDelay time.Duration) *backoff {
	return &backoff{
		baseDelay:  baseDelay,
		maxDelay:   maxDelay,
		multiplier: 2.0,
	}
}

func (b *backoff) next() time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()

	delay := float64(b.baseDelay) * pow(b.multiplier, float64(b.attempt))

	if delay > float64(b.maxDelay) {
		delay = float64(b.maxDelay)
	}

	// Add jitter (±25%)
	jitter := delay * 0.25 * (2*rng.Float64() - 1)
	b.attempt++

	return time.Duration(delay + jitter)
}

func (b *backoff) reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.attempt = 0
}

func pow(base, exp float64) float64 {
	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	return result
}

