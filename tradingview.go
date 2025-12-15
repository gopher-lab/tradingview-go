// Package tradingview provides a Go SDK for real-time market data from TradingView.
//
// It offers two interfaces:
//
//   - Streamer: Persistent WebSocket connections for real-time OHLCV data
//   - Fetcher: One-shot requests for historical candle data
//
// Basic usage:
//
//	// Stream real-time data
//	streamer := tradingview.NewStreamer(logger, tradingview.DefaultConfig())
//	streamer.Subscribe("BTCUSDT", "1H", func(c tradingview.Candle) {
//	    fmt.Printf("New candle: %+v\n", c)
//	})
//
//	// Fetch historical data
//	fetcher := tradingview.NewFetcher(logger, tradingview.DefaultConfig())
//	data, _ := fetcher.Fetch(ctx, "BTCUSDT", "1D", 100)
package tradingview
