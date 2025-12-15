package tradingview

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

var sessionCounter int64

// conn wraps a WebSocket connection with TradingView protocol
type conn struct {
	ws          *websocket.Conn
	sessionID   string
	chartID     string
	seriesInfo  *seriesInfo
	mu          sync.Mutex
	logger      Logger
	lastPong    time.Time
	lastMessage time.Time
}

// dial creates a new TradingView WebSocket connection
func dial(ctx context.Context, logger Logger) (*conn, error) {
	u := url.URL{
		Scheme:   wsScheme,
		Host:     wsHost,
		Path:     wsPath,
		RawQuery: "type=chart",
	}

	dialer := websocket.Dialer{
		HandshakeTimeout: handshakeTimeout,
	}

	headers := http.Header{
		"Origin":     {wsOrigin},
		"User-Agent": {wsUserAgent},
	}

	ws, _, err := dialer.DialContext(ctx, u.String(), headers)
	if err != nil {
		return nil, fmt.Errorf("dial failed: %w", err)
	}

	c := &conn{
		ws:          ws,
		sessionID:   generateSessionID("cs"),
		chartID:     generateSessionID("cs"),
		logger:      logger,
		lastPong:    time.Now(),
		lastMessage: time.Now(),
	}

	// Perform auth handshake
	if err := c.authenticate(); err != nil {
		ws.Close()
		return nil, fmt.Errorf("auth failed: %w", err)
	}

	return c, nil
}

// authenticate performs the TradingView authentication handshake
func (c *conn) authenticate() error {
	// Wait for server hello
	_, msg, err := c.ws.ReadMessage()
	if err != nil {
		return fmt.Errorf("read hello: %w", err)
	}

	// Check for expected format
	if !strings.Contains(string(msg), "~m~") {
		return fmt.Errorf("unexpected hello: %s", msg)
	}

	// Send auth command
	authMsg := tvMessage{
		Method: "set_auth_token",
		Params: []interface{}{"unauthorized_user_token"},
	}

	if err := c.send(authMsg); err != nil {
		return err
	}

	// Create chart session
	chartMsg := tvMessage{
		Method: "chart_create_session",
		Params: []interface{}{c.chartID, ""},
	}

	return c.send(chartMsg)
}

// subscribe starts receiving data for a symbol/resolution
func (c *conn) subscribe(symbol, resolution string, bars int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	seriesID := generateSessionID("sds")

	// Resolve symbol
	resolveMsg := tvMessage{
		Method: "resolve_symbol",
		Params: []interface{}{
			c.chartID,
			"sds_sym_1",
			fmt.Sprintf(`={"symbol":"%s","adjustment":"splits"}`, buildSymbol(symbol)),
		},
	}

	if err := c.send(resolveMsg); err != nil {
		return err
	}

	// Create series
	createMsg := tvMessage{
		Method: "create_series",
		Params: []interface{}{
			c.chartID,
			seriesID,
			"sds_1",
			"sds_sym_1",
			buildResolution(resolution),
			bars,
			"",
		},
	}

	if err := c.send(createMsg); err != nil {
		return err
	}

	c.seriesInfo = &seriesInfo{
		SeriesID:   seriesID,
		Symbol:     symbol,
		Resolution: resolution,
		Bars:       bars,
	}

	return nil
}

// read reads and decodes the next message
func (c *conn) read() ([]Candle, bool, error) {
	c.ws.SetReadDeadline(time.Now().Add(30 * time.Second))

	_, msg, err := c.ws.ReadMessage()
	if err != nil {
		return nil, false, err
	}

	c.lastMessage = time.Now()
	raw := string(msg)

	// Handle ping/pong
	if strings.Contains(raw, "~h~") {
		c.sendPong(raw)
		c.lastPong = time.Now()
		return nil, false, nil
	}

	// Parse messages
	messages := decodeMessages(raw)
	var candles []Candle

	for _, m := range messages {
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(m), &data); err != nil {
			continue
		}

		// Check for candle data
		if method, ok := data["m"].(string); ok {
			if method == "du" || method == "timescale_update" {
				if params, ok := data["p"].([]interface{}); ok && len(params) > 1 {
					if chartData, ok := params[1].(map[string]interface{}); ok {
						parsed, err := parseCandles(chartData)
						if err != nil {
							c.logger.Debugf("Failed to parse candles: %v", err)
						}
						candles = append(candles, parsed...)
					}
				}
			}
		}
	}

	return candles, len(candles) > 0, nil
}

// readUntilData reads until we get candle data or timeout
func (c *conn) readUntilData(ctx context.Context) ([]Candle, error) {
	deadline := time.Now().Add(30 * time.Second)

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		candles, hasData, err := c.read()
		if err != nil {
			return nil, err
		}
		if hasData {
			return candles, nil
		}
	}

	return nil, fmt.Errorf("timeout waiting for data")
}

// send sends a message
func (c *conn) send(msg tvMessage) error {
	encoded, err := encodeMessage(msg)
	if err != nil {
		return err
	}
	return c.ws.WriteMessage(websocket.TextMessage, []byte(encoded))
}

// sendPong responds to a ping
func (c *conn) sendPong(raw string) {
	// Extract heartbeat number
	start := strings.Index(raw, "~h~")
	if start == -1 {
		return
	}
	end := strings.Index(raw[start+3:], "~")
	if end == -1 {
		return
	}
	num := raw[start+3 : start+3+end]
	pong := fmt.Sprintf("~m~%d~m~~h~%s", len(num)+3, num)
	c.ws.WriteMessage(websocket.TextMessage, []byte(pong))
}

// close closes the connection
func (c *conn) close() error {
	return c.ws.Close()
}

// isHealthy checks if the connection is healthy
func (c *conn) isHealthy() bool {
	return time.Since(c.lastMessage) < maxActivityGap &&
		time.Since(c.lastPong) < maxPongGap
}

// generateSessionID creates a unique session ID
func generateSessionID(prefix string) string {
	n := atomic.AddInt64(&sessionCounter, 1)
	return fmt.Sprintf("%s_%d_%d", prefix, time.Now().UnixNano(), n)
}
