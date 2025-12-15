package tradingview

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Streamer manages persistent WebSocket connections for real-time data
type Streamer struct {
	config  Config
	logger  Logger
	limiter *rateLimiter

	connections map[string]*streamConn
	mu          sync.RWMutex
	wg          sync.WaitGroup

	ctx    context.Context
	cancel context.CancelFunc
}

// streamConn wraps a connection with streaming state
type streamConn struct {
	*conn
	symbol     string
	resolution string
	candles    []Candle
	candleMu   sync.RWMutex
	reconnects int
	errors     int
	lastError  string
	stopCh     chan struct{}
	stopOnce   sync.Once
	onCandle   func(Candle)
}

// NewStreamer creates a new Streamer
func NewStreamer(logger Logger, config Config) *Streamer {
	if logger == nil {
		logger = &NoopLogger{}
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Streamer{
		config:      config,
		logger:      logger,
		limiter:     newRateLimiter(config.BurstCapacity, config.RateLimit, logger),
		connections: make(map[string]*streamConn),
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Subscribe starts streaming data for a symbol/resolution
func (s *Streamer) Subscribe(symbol, resolution string, onCandle func(Candle)) error {
	key := s.key(symbol, resolution)

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.connections[key]; exists {
		return nil // Already subscribed
	}

	// Check connection limit
	if s.config.MaxConnections > 0 && len(s.connections) >= s.config.MaxConnections {
		return fmt.Errorf("max connections reached (%d)", s.config.MaxConnections)
	}

	sc := &streamConn{
		symbol:     symbol,
		resolution: resolution,
		candles:    make([]Candle, 0, s.config.CandleHistory),
		stopCh:     make(chan struct{}),
		onCandle:   onCandle,
	}

	s.connections[key] = sc
	s.wg.Add(1)
	go s.runConnection(sc)

	return nil
}

// Unsubscribe stops streaming for a symbol/resolution
func (s *Streamer) Unsubscribe(symbol, resolution string) {
	key := s.key(symbol, resolution)

	s.mu.Lock()
	sc, exists := s.connections[key]
	if exists {
		delete(s.connections, key)
	}
	s.mu.Unlock()

	if exists && sc != nil {
		sc.stopOnce.Do(func() {
			close(sc.stopCh)
		})
		if sc.conn != nil {
			sc.conn.close()
		}
	}
}

// GetCandles returns cached candles for a symbol/resolution
func (s *Streamer) GetCandles(symbol, resolution string) []Candle {
	key := s.key(symbol, resolution)

	s.mu.RLock()
	sc, exists := s.connections[key]
	s.mu.RUnlock()

	if !exists {
		return nil
	}

	sc.candleMu.RLock()
	defer sc.candleMu.RUnlock()

	result := make([]Candle, len(sc.candles))
	copy(result, sc.candles)
	return result
}

// GetLatestCandle returns the most recent candle
func (s *Streamer) GetLatestCandle(symbol, resolution string) *Candle {
	candles := s.GetCandles(symbol, resolution)
	if len(candles) == 0 {
		return nil
	}
	return &candles[len(candles)-1]
}

// Stats returns statistics for all connections
func (s *Streamer) Stats() []ConnectionStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := make([]ConnectionStats, 0, len(s.connections))
	for key, sc := range s.connections {
		sc.candleMu.RLock()
		candleCount := len(sc.candles)
		var lastTs int64
		if candleCount > 0 {
			lastTs = sc.candles[candleCount-1].Timestamp
		}
		sc.candleMu.RUnlock()

		stats = append(stats, ConnectionStats{
			ID:                  key,
			Symbol:              sc.symbol,
			Resolution:          sc.resolution,
			IsHealthy:           sc.conn != nil && sc.conn.isHealthy(),
			ReconnectCount:      sc.reconnects,
			CandleCount:         candleCount,
			LastCandleTimestamp: lastTs,
			ErrorCount:          sc.errors,
			LastError:           sc.lastError,
		})
	}
	return stats
}

// Close stops all streaming connections and waits for goroutines to finish
func (s *Streamer) Close() {
	s.cancel()

	s.mu.Lock()
	for key, sc := range s.connections {
		sc.stopOnce.Do(func() {
			close(sc.stopCh)
		})
		if sc.conn != nil {
			sc.conn.close()
		}
		delete(s.connections, key)
	}
	s.mu.Unlock()

	// Wait for all connection goroutines to finish
	s.wg.Wait()
}

// runConnection maintains a persistent connection
func (s *Streamer) runConnection(sc *streamConn) {
	defer s.wg.Done()
	backoff := newBackoff(s.config.ReconnectDelay, 5*time.Minute)

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-sc.stopCh:
			return
		default:
		}

		s.limiter.wait()

		// Connect
		c, err := dial(s.ctx, s.logger)
		if err != nil {
			sc.errors++
			sc.lastError = err.Error()
			s.logger.Warnf("Connect failed for %s: %v", sc.symbol, err)

			select {
			case <-time.After(backoff.next()):
			case <-s.ctx.Done():
				return
			case <-sc.stopCh:
				return
			}
			continue
		}

		sc.conn = c
		backoff.reset()

		// Subscribe
		if err := c.subscribe(sc.symbol, sc.resolution, s.config.CandleHistory); err != nil {
			sc.errors++
			sc.lastError = err.Error()
			c.close()
			continue
		}

		s.logger.Infof("Connected to %s/%s", sc.symbol, sc.resolution)

		// Read loop
		s.readLoop(sc)

		sc.reconnects++
		s.logger.Infof("Reconnecting %s/%s (attempt %d)", sc.symbol, sc.resolution, sc.reconnects)
	}
}

// readLoop reads data from the connection
func (s *Streamer) readLoop(sc *streamConn) {
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-sc.stopCh:
			return
		default:
		}

		candles, hasData, err := sc.conn.read()
		if err != nil {
			sc.errors++
			sc.lastError = err.Error()
			return // Reconnect
		}

		if hasData {
			s.storeCandles(sc, candles)
		}
	}
}

// storeCandles adds candles to the buffer
func (s *Streamer) storeCandles(sc *streamConn, candles []Candle) {
	sc.candleMu.Lock()
	defer sc.candleMu.Unlock()

	for _, c := range candles {
		// Update existing or append
		updated := false
		for i := len(sc.candles) - 1; i >= 0; i-- {
			if sc.candles[i].Timestamp == c.Timestamp {
				sc.candles[i] = c
				updated = true
				break
			}
		}

		if !updated {
			sc.candles = append(sc.candles, c)
		}

		// Trigger callback
		if sc.onCandle != nil {
			sc.onCandle(c)
		}
	}

	// Trim to max history
	if len(sc.candles) > s.config.CandleHistory {
		sc.candles = sc.candles[len(sc.candles)-s.config.CandleHistory:]
	}
}

// key generates a unique key for a symbol/resolution
func (s *Streamer) key(symbol, resolution string) string {
	return fmt.Sprintf("%s:%s", buildSymbol(symbol), buildResolution(resolution))
}
