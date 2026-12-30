package middleware

import (
	"fmt"
	"log"
	"time"

	"github.com/semutdev/goigniter/system/core"
	giLog "github.com/semutdev/goigniter/system/libraries/log"
)

// Logger returns a middleware that logs HTTP requests.
func Logger() core.Middleware {
	return func(next core.HandlerFunc) core.HandlerFunc {
		return func(c *core.Context) error {
			start := time.Now()
			err := next(c)
			latency := time.Since(start)
			log.Printf("[%s] %s %s %v",
				c.Method(),
				c.Path(),
				latency,
				err,
			)
			return err
		}
	}
}

// LoggerConfig holds configuration for the logger middleware.
type LoggerConfig struct {
	Format     string
	SkipPaths  []string
	Structured *giLog.Logger
}

// StructuredLogger returns an HTTP request logging middleware backed by a structured
// system/libraries/log.Logger (defaulting to log.Default() when omitted).
func StructuredLogger(logger ...*giLog.Logger) core.Middleware {
	var target *giLog.Logger
	if len(logger) > 0 && logger[0] != nil {
		target = logger[0]
	} else {
		target = giLog.Default()
	}
	return LoggerWithConfig(LoggerConfig{Structured: target})
}

// LoggerWithConfig returns a Logger middleware with custom config.
func LoggerWithConfig(config LoggerConfig) core.Middleware {
	skipMap := make(map[string]bool)
	for _, path := range config.SkipPaths {
		skipMap[path] = true
	}

	return func(next core.HandlerFunc) core.HandlerFunc {
		return func(c *core.Context) error {
			if skipMap[c.Path()] {
				return next(c)
			}

			start := time.Now()
			err := next(c)
			latency := time.Since(start)

			if config.Structured != nil {
				status := c.StatusCode()
				if err != nil && !c.Written() {
					status = core.StatusFromError(err)
				}
				attrs := []any{
					"method", c.Method(),
					"path", c.Path(),
					"status", status,
					"duration_ms", float64(latency.Microseconds()) / 1000.0,
					"ip", c.IP(),
				}
				if err != nil {
					attrs = append(attrs, "error", err.Error())
				}
				switch {
				case status >= 500:
					config.Structured.Error("http_request", attrs...)
				case status >= 400:
					config.Structured.Warn("http_request", attrs...)
				default:
					config.Structured.Info("http_request", attrs...)
				}
				return err
			}

			if config.Format != "" {
				log.Printf(config.Format, c.Method(), c.Path(), latency)
			} else {
				log.Printf("[%s] %s %s",
					c.Method(),
					c.Path(),
					latency,
				)
			}

			return err
		}
	}
}

// ColorLogger returns a middleware that logs with colors.
func ColorLogger() core.Middleware {
	return func(next core.HandlerFunc) core.HandlerFunc {
		return func(c *core.Context) error {
			start := time.Now()
			err := next(c)
			latency := time.Since(start)

			methodColor := methodToColor(c.Method())
			resetColor := "\033[0m"

			fmt.Printf("%s[%s]%s %s %v\n",
				methodColor,
				c.Method(),
				resetColor,
				c.Path(),
				latency,
			)

			return err
		}
	}
}

func methodToColor(method string) string {
	switch method {
	case "GET":
		return "\033[32m"
	case "POST":
		return "\033[34m"
	case "PUT":
		return "\033[33m"
	case "DELETE":
		return "\033[31m"
	case "PATCH":
		return "\033[36m"
	default:
		return "\033[0m"
	}
}
