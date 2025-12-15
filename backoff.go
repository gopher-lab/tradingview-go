package tradingview

import (
	"math"
	"math/rand"
	"sync"
	"time"
)

// backoff implements exponential backoff with jitter
type backoff struct {
	baseDelay  time.Duration
	maxDelay   time.Duration
	multiplier float64
	attempt    int
	mu         sync.Mutex
	rng        *rand.Rand
}

func newBackoff(baseDelay, maxDelay time.Duration) *backoff {
	return &backoff{
		baseDelay:  baseDelay,
		maxDelay:   maxDelay,
		multiplier: 2.0,
		rng:        rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (b *backoff) next() time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()

	delay := float64(b.baseDelay) * math.Pow(b.multiplier, float64(b.attempt))

	if delay > float64(b.maxDelay) {
		delay = float64(b.maxDelay)
	}

	// Add jitter (±25%)
	jitter := delay * 0.25 * (2*b.rng.Float64() - 1)
	b.attempt++

	return time.Duration(delay + jitter)
}

func (b *backoff) reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.attempt = 0
}

