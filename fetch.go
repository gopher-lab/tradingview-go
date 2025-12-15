package tradingview

import (
	"context"
	"fmt"
	"time"
)

// Fetcher provides one-shot candle fetching
type Fetcher struct {
	config  Config
	limiter *rateLimiter
	logger  Logger
}

// NewFetcher creates a new Fetcher
func NewFetcher(logger Logger, config Config) *Fetcher {
	if logger == nil {
		logger = &NoopLogger{}
	}
	return &Fetcher{
		config:  config,
		limiter: newRateLimiter(config.BurstCapacity, config.RateLimit, logger),
		logger:  logger,
	}
}

// Fetch retrieves candles for a symbol/resolution (one-shot)
func (f *Fetcher) Fetch(ctx context.Context, symbol, resolution string, bars int) (*ChartData, error) {
	f.limiter.wait()

	backoff := newBackoff(time.Second, f.config.RequestTimeout)

	var lastErr error
	for attempt := 0; attempt <= f.config.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := backoff.next()
			f.logger.Debugf("Retry %d for %s, waiting %v", attempt, symbol, delay)

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		data, err := f.fetchOnce(ctx, symbol, resolution, bars)
		if err == nil {
			return data, nil
		}

		lastErr = err
		f.logger.Warnf("Fetch attempt %d failed: %v", attempt+1, err)
	}

	return nil, fmt.Errorf("fetch failed after %d attempts: %w", f.config.MaxRetries+1, lastErr)
}

// fetchOnce performs a single fetch attempt
func (f *Fetcher) fetchOnce(ctx context.Context, symbol, resolution string, bars int) (*ChartData, error) {
	ctx, cancel := context.WithTimeout(ctx, f.config.RequestTimeout)
	defer cancel()

	// Connect
	c, err := dial(ctx, f.logger)
	if err != nil {
		return nil, err
	}
	defer c.close()

	// Subscribe
	if err := c.subscribe(symbol, resolution, bars); err != nil {
		return nil, err
	}

	// Read data
	candles, err := c.readUntilData(ctx)
	if err != nil {
		return nil, err
	}

	return &ChartData{
		Symbol:     symbol,
		Resolution: resolution,
		Candles:    candles,
		Timestamp:  time.Now().Unix(),
	}, nil
}

