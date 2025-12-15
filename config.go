package tradingview

import "time"

// Config holds all configuration for the SDK
type Config struct {
	// Connection settings
	MaxConnections     int           // Max WebSocket connections (0 = unlimited)
	ConnectionLifetime time.Duration // How long to keep connections alive
	ReconnectDelay     time.Duration // Delay before reconnecting
	HeartbeatTimeout   time.Duration // Max time without heartbeat

	// Data settings
	CandleHistory int // Number of candles to keep in memory

	// Rate limiting
	RateLimit     float64 // Requests per second
	BurstCapacity float64 // Max burst capacity

	// Timeouts
	RequestTimeout time.Duration // Timeout for fetch requests
	MaxRetries     int           // Max retry attempts
}

// DefaultConfig returns sensible defaults
func DefaultConfig() Config {
	return Config{
		MaxConnections:     50,
		ConnectionLifetime: 2 * time.Hour,
		ReconnectDelay:     5 * time.Second,
		HeartbeatTimeout:   2 * time.Minute,
		CandleHistory:      300,
		RateLimit:          2.0,
		BurstCapacity:      5.0,
		RequestTimeout:     30 * time.Second,
		MaxRetries:         3,
	}
}

// TradingView WebSocket constants
const (
	wsScheme    = "wss"
	wsHost      = "prodata.tradingview.com"
	wsPath      = "/socket.io/websocket"
	wsOrigin    = "https://www.tradingview.com"
	wsUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36"

	handshakeTimeout = 10 * time.Second
	maxActivityGap   = 30 * time.Second
	maxPongGap       = 35 * time.Second
)

