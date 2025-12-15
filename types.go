package tradingview

// Candle represents a single OHLCV candlestick
type Candle struct {
	Timestamp int64   `json:"t"`
	Open      float64 `json:"o"`
	High      float64 `json:"h"`
	Low       float64 `json:"l"`
	Close     float64 `json:"c"`
	Volume    float64 `json:"v"`
}

// ChartData contains candles for a symbol/resolution
type ChartData struct {
	Symbol     string   `json:"symbol"`
	Resolution string   `json:"resolution"`
	Candles    []Candle `json:"candles"`
	Timestamp  int64    `json:"timestamp"`
}

// ConnectionStats represents statistics for a connection
type ConnectionStats struct {
	ID                  string `json:"id"`
	Symbol              string `json:"symbol"`
	Resolution          string `json:"resolution"`
	IsHealthy           bool   `json:"is_healthy"`
	ReconnectCount      int    `json:"reconnect_count"`
	CandleCount         int    `json:"candle_count"`
	LastCandleTimestamp int64  `json:"last_candle_timestamp"`
	ErrorCount          int    `json:"error_count"`
	LastError           string `json:"last_error,omitempty"`
}

// tvMessage represents a TradingView protocol message
type tvMessage struct {
	Method string        `json:"m"`
	Params []interface{} `json:"p"`
}

// seriesInfo tracks an active data series
type seriesInfo struct {
	SeriesID   string
	Symbol     string
	Resolution string
	Bars       int
}

// ValidResolutions is the list of valid TradingView resolutions
var ValidResolutions = []string{
	"1", "5", "15", "30", "60", "120", "240", "D", "W", "M",
}

// TimeframeResolutions maps friendly names to TradingView resolutions
var TimeframeResolutions = map[string]string{
	"1M":  "1",
	"5M":  "5",
	"15M": "15",
	"30M": "30",
	"1H":  "60",
	"2H":  "120",
	"4H":  "240",
	"1D":  "D",
	"1W":  "W",
	"1MN": "M",
}

