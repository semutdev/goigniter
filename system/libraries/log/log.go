// Package log provides structured application logging built on Go's standard log/slog,
// supporting dynamic severity levels (DEBUG, INFO, WARN, ERROR) and text/JSON output formats.
package log

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/semutdev/goigniter/system/core"
)

// Level represents a log severity level.
type Level = slog.Level

// Standard severity levels.
const (
	LevelDebug = slog.LevelDebug
	LevelInfo  = slog.LevelInfo
	LevelWarn  = slog.LevelWarn
	LevelError = slog.LevelError
)

// Output formats.
const (
	FormatText = "text"
	FormatJSON = "json"
)

// Config configures a structured Logger.
type Config struct {
	Level     string    // "debug", "info", "warn", "error" (default "info")
	Format    string    // "text" or "json" (default "text")
	Output    io.Writer // destination writer (default os.Stdout)
	AddSource bool      // include file:line source attribute
}

// Logger wraps slog.Logger with dynamic level control and ergonomic helpers.
type Logger struct {
	slogger  *slog.Logger
	levelVar *slog.LevelVar
}

var (
	defaultMu     sync.RWMutex
	defaultLogger = New(Config{Level: "info", Format: FormatText, Output: os.Stdout})
)

// ParseLevel converts a level name ("debug", "info", "warn", "error") into a Level.
func ParseLevel(s string) Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug
	case "warn", "warning":
		return LevelWarn
	case "error", "err":
		return LevelError
	default:
		return LevelInfo
	}
}

// New creates a new structured Logger from cfg.
func New(cfg Config) *Logger {
	out := cfg.Output
	if out == nil {
		out = os.Stdout
	}

	lv := &slog.LevelVar{}
	lv.Set(ParseLevel(cfg.Level))

	opts := &slog.HandlerOptions{
		Level:     lv,
		AddSource: cfg.AddSource,
	}

	var handler slog.Handler
	if strings.EqualFold(strings.TrimSpace(cfg.Format), FormatJSON) {
		handler = slog.NewJSONHandler(out, opts)
	} else {
		handler = slog.NewTextHandler(out, opts)
	}

	return &Logger{
		slogger:  slog.New(handler),
		levelVar: lv,
	}
}

// NewFromAppConfig constructs a Logger from a core.Config using LOG_LEVEL and LOG_FORMAT.
// Defaults: "debug" + "text" in development/test, and "info" + "json" in production.
func NewFromAppConfig(appCfg *core.Config) *Logger {
	if appCfg == nil {
		appCfg = core.DefaultConfig()
	}
	defLevel := "debug"
	defFormat := FormatText
	if appCfg.IsProduction() {
		defLevel = "info"
		defFormat = FormatJSON
	}
	return New(Config{
		Level:  appCfg.String("LOG_LEVEL", defLevel),
		Format: appCfg.String("LOG_FORMAT", defFormat),
		Output: os.Stdout,
	})
}

// NewFile creates a Logger writing to the file at path (creating parent directories if needed).
// The caller is responsible for closing the returned *os.File during shutdown.
func NewFile(path string, cfg Config) (*Logger, *os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return nil, nil, err
	}
	cfg.Output = f
	return New(cfg), f, nil
}

// SetLevel dynamically updates the minimum severity level of this logger (and derived child loggers).
func (l *Logger) SetLevel(level string) {
	if l != nil && l.levelVar != nil {
		l.levelVar.Set(ParseLevel(level))
	}
}

// With returns a child Logger pre-populated with key-value attributes.
func (l *Logger) With(args ...any) *Logger {
	return &Logger{
		slogger:  l.slogger.With(args...),
		levelVar: l.levelVar,
	}
}

// Slog returns the underlying *slog.Logger.
func (l *Logger) Slog() *slog.Logger {
	return l.slogger
}

// Debug logs a message at DEBUG level with optional key-value pairs.
func (l *Logger) Debug(msg string, args ...any) {
	l.slogger.Debug(msg, args...)
}

// Info logs a message at INFO level with optional key-value pairs.
func (l *Logger) Info(msg string, args ...any) {
	l.slogger.Info(msg, args...)
}

// Warn logs a message at WARN level with optional key-value pairs.
func (l *Logger) Warn(msg string, args ...any) {
	l.slogger.Warn(msg, args...)
}

// Error logs a message at ERROR level with optional key-value pairs.
func (l *Logger) Error(msg string, args ...any) {
	l.slogger.Error(msg, args...)
}

// SetDefault replaces the process-wide default Logger.
func SetDefault(l *Logger) {
	if l == nil {
		return
	}
	defaultMu.Lock()
	defaultLogger = l
	defaultMu.Unlock()
}

// Default returns the process-wide default Logger.
func Default() *Logger {
	defaultMu.RLock()
	l := defaultLogger
	defaultMu.RUnlock()
	return l
}

// Init configures and sets the process-wide default Logger.
func Init(cfg Config) *Logger {
	l := New(cfg)
	SetDefault(l)
	return l
}

// InitFromAppConfig configures and sets the process-wide default Logger from core.Config.
func InitFromAppConfig(appCfg *core.Config) *Logger {
	l := NewFromAppConfig(appCfg)
	SetDefault(l)
	return l
}

// With returns a child Logger from Default() with key-value attributes.
func With(args ...any) *Logger { return Default().With(args...) }

// Debug logs at DEBUG level using Default().
func Debug(msg string, args ...any) { Default().Debug(msg, args...) }

// Info logs at INFO level using Default().
func Info(msg string, args ...any) { Default().Info(msg, args...) }

// Warn logs at WARN level using Default().
func Warn(msg string, args ...any) { Default().Warn(msg, args...) }

// Error logs at ERROR level using Default().
func Error(msg string, args ...any) { Default().Error(msg, args...) }
