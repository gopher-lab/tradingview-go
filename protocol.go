package tradingview

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var messageRegex = regexp.MustCompile(`~m~\d+~m~(.+)`)

// encodeMessage encodes a message for TradingView protocol
func encodeMessage(msg interface{}) (string, error) {
	data, err := json.Marshal(msg)
	if err != nil {
		return "", err
	}
	payload := string(data)
	return fmt.Sprintf("~m~%d~m~%s", len(payload), payload), nil
}

// decodeMessages decodes TradingView protocol messages
func decodeMessages(raw string) []string {
	var messages []string
	matches := messageRegex.FindAllStringSubmatch(raw, -1)
	for _, m := range matches {
		if len(m) > 1 {
			messages = append(messages, m[1])
		}
	}
	return messages
}

// parseCandles parses candle data from TradingView response
func parseCandles(data map[string]interface{}) ([]Candle, error) {
	var candles []Candle

	// Navigate to the series data
	sds, ok := data["sds"].(map[string]interface{})
	if !ok {
		return candles, nil
	}

	// Find the first series
	for _, v := range sds {
		series, ok := v.(map[string]interface{})
		if !ok {
			continue
		}

		s, ok := series["s"].([]interface{})
		if !ok {
			continue
		}

		// Parse each candle
		for _, item := range s {
			bar, ok := item.(map[string]interface{})
			if !ok {
				continue
			}

			values, ok := bar["v"].([]interface{})
			if !ok || len(values) < 6 {
				continue
			}

			candle := Candle{
				Timestamp: int64(toFloat64(values[0])),
				Open:      toFloat64(values[1]),
				High:      toFloat64(values[2]),
				Low:       toFloat64(values[3]),
				Close:     toFloat64(values[4]),
				Volume:    toFloat64(values[5]),
			}
			candles = append(candles, candle)
		}
		break // Only process first series
	}

	return candles, nil
}

// buildSymbol formats a symbol for TradingView
func buildSymbol(symbol string) string {
	// Already formatted
	if strings.Contains(symbol, ":") {
		return symbol
	}

	// Common crypto pairs
	symbol = strings.ToUpper(symbol)
	if strings.HasSuffix(symbol, "USDT") || strings.HasSuffix(symbol, "USD") {
		return "BINANCE:" + symbol
	}

	return symbol
}

// buildResolution converts a timeframe to TradingView resolution
func buildResolution(timeframe string) string {
	if res, ok := TimeframeResolutions[strings.ToUpper(timeframe)]; ok {
		return res
	}
	return timeframe
}

// toFloat64 safely converts an interface to float64
func toFloat64(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	default:
		return 0
	}
}

