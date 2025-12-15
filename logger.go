package tradingview

// Logger is the interface for logging in the tradingview-go SDK.
// Compatible with most Go loggers (slog, zap, logrus, etc.)
//
// Example adapters:
//
//	// For slog
//	type SlogAdapter struct{ *slog.Logger }
//	func (s *SlogAdapter) Debugf(f string, a ...interface{}) { s.Debug(fmt.Sprintf(f, a...)) }
//	func (s *SlogAdapter) Infof(f string, a ...interface{})  { s.Info(fmt.Sprintf(f, a...)) }
//	func (s *SlogAdapter) Warnf(f string, a ...interface{})  { s.Warn(fmt.Sprintf(f, a...)) }
//	func (s *SlogAdapter) Errorf(f string, a ...interface{}) { s.Error(fmt.Sprintf(f, a...)) }
//
//	// For zap
//	type ZapAdapter struct{ *zap.SugaredLogger }
//	func (z *ZapAdapter) Debugf(f string, a ...interface{}) { z.SugaredLogger.Debugf(f, a...) }
//	// ... etc
type Logger interface {
	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
}

// NoopLogger is a no-op logger that discards all log messages.
// Useful for testing or when logging is not needed.
type NoopLogger struct{}

func (n *NoopLogger) Debugf(format string, args ...interface{}) {}
func (n *NoopLogger) Infof(format string, args ...interface{})  {}
func (n *NoopLogger) Warnf(format string, args ...interface{})  {}
func (n *NoopLogger) Errorf(format string, args ...interface{}) {}

// Ensure NoopLogger implements Logger
var _ Logger = (*NoopLogger)(nil)

