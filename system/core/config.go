package core

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Standard application environments recognized by GoIgniter.
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
	EnvTest        = "test"
)

// Config provides thread-safe, typed configuration lookups backed by optional
// in-memory values and OS environment variables.
type Config struct {
	mu     sync.RWMutex
	values map[string]string
}

var defaultConfig = NewConfig()

// DefaultConfig returns the process-wide default configuration instance.
func DefaultConfig() *Config {
	return defaultConfig
}

// NewConfig creates a new Config instance, optionally seeded with key-value maps.
func NewConfig(maps ...map[string]string) *Config {
	c := &Config{
		values: make(map[string]string),
	}
	for _, m := range maps {
		for k, v := range m {
			c.values[k] = v
		}
	}
	return c
}

// LoadConfig loads one or more .env files (without overwriting existing OS
// environment variables) and returns the default Config instance.
// When called with no filenames, a missing ".env" file is ignored so
// containerized deployments configured solely via OS environment work out of the box.
func LoadConfig(filenames ...string) (*Config, error) {
	if err := LoadEnv(filenames...); err != nil {
		return nil, err
	}
	return defaultConfig, nil
}

// LoadEnv reads .env file(s) and sets any variables not already present in
// the OS environment. If no filenames are given, ".env" is loaded if it exists.
func LoadEnv(filenames ...string) error {
	return loadEnvFiles(false, filenames...)
}

// OverloadEnv reads .env file(s) and overwrites any existing OS environment variables.
func OverloadEnv(filenames ...string) error {
	return loadEnvFiles(true, filenames...)
}

func loadEnvFiles(overwrite bool, filenames ...string) error {
	implicit := len(filenames) == 0
	if implicit {
		filenames = []string{".env"}
	}

	for _, name := range filenames {
		f, err := os.Open(name)
		if err != nil {
			if implicit && errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return fmt.Errorf("config: open %s: %w", name, err)
		}

		parsed, parseErr := ParseEnv(f)
		closeErr := f.Close()
		if parseErr != nil {
			return fmt.Errorf("config: parse %s: %w", name, parseErr)
		}
		if closeErr != nil {
			return fmt.Errorf("config: close %s: %w", name, closeErr)
		}

		for k, v := range parsed {
			if overwrite {
				if err := os.Setenv(k, v); err != nil {
					return err
				}
				continue
			}
			if _, exists := os.LookupEnv(k); !exists {
				if err := os.Setenv(k, v); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// ParseEnv parses KEY=VALUE lines from r without any external dependencies.
// It supports comments (#), blank lines, optional "export " prefixes,
// single-quoted literals, double-quoted strings with escapes, and inline comments.
func ParseEnv(r io.Reader) (map[string]string, error) {
	result := make(map[string]string)
	scanner := bufio.NewScanner(r)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if lineNum == 1 {
			line = strings.TrimPrefix(line, "\xef\xbb\xbf") // UTF-8 BOM
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "export ") || strings.HasPrefix(line, "export\t") {
			line = strings.TrimSpace(line[len("export"):])
		}

		eqIdx := strings.IndexByte(line, '=')
		if eqIdx <= 0 {
			return nil, fmt.Errorf("line %d: invalid assignment %q", lineNum, line)
		}

		key := strings.TrimSpace(line[:eqIdx])
		if key == "" || strings.ContainsAny(key, " \t\"'") {
			return nil, fmt.Errorf("line %d: invalid key %q", lineNum, key)
		}

		rawVal := strings.TrimSpace(line[eqIdx+1:])
		val, err := parseEnvValue(rawVal, lineNum)
		if err != nil {
			return nil, err
		}
		result[key] = val
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func parseEnvValue(raw string, lineNum int) (string, error) {
	if raw == "" {
		return "", nil
	}

	// Single-quoted literal: 'value'
	if raw[0] == '\'' {
		end := strings.IndexByte(raw[1:], '\'')
		if end < 0 {
			return "", fmt.Errorf("line %d: unterminated single-quoted value", lineNum)
		}
		rest := strings.TrimSpace(raw[end+2:])
		if rest != "" && !strings.HasPrefix(rest, "#") {
			return "", fmt.Errorf("line %d: unexpected trailing characters %q", lineNum, rest)
		}
		return raw[1 : end+1], nil
	}

	// Double-quoted value with escape sequences: "value\n"
	if raw[0] == '"' {
		var b strings.Builder
		escaped := false
		closed := false
		endIdx := 0
		for i := 1; i < len(raw); i++ {
			ch := raw[i]
			if escaped {
				switch ch {
				case 'n':
					b.WriteByte('\n')
				case 'r':
					b.WriteByte('\r')
				case 't':
					b.WriteByte('\t')
				case '"', '\\', '$':
					b.WriteByte(ch)
				default:
					b.WriteByte('\\')
					b.WriteByte(ch)
				}
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				closed = true
				endIdx = i
				break
			}
			b.WriteByte(ch)
		}
		if !closed {
			return "", fmt.Errorf("line %d: unterminated double-quoted value", lineNum)
		}
		rest := strings.TrimSpace(raw[endIdx+1:])
		if rest != "" && !strings.HasPrefix(rest, "#") {
			return "", fmt.Errorf("line %d: unexpected trailing characters %q", lineNum, rest)
		}
		return b.String(), nil
	}

	// Unquoted value: strip trailing inline comment preceded by whitespace
	for i := 0; i < len(raw); i++ {
		if raw[i] == '#' && (i == 0 || raw[i-1] == ' ' || raw[i-1] == '\t') {
			raw = raw[:i]
			break
		}
	}
	return strings.TrimSpace(raw), nil
}

// Set stores an in-memory configuration override for key.
func (c *Config) Set(key, value string) {
	c.mu.Lock()
	c.values[key] = value
	c.mu.Unlock()
}

// Get returns the value for key (checking in-memory overrides first, then OS
// environment variables) and whether a non-empty or explicit entry was found.
func (c *Config) Get(key string) (string, bool) {
	c.mu.RLock()
	val, ok := c.values[key]
	c.mu.RUnlock()
	if ok {
		return val, true
	}
	return os.LookupEnv(key)
}

// String returns the string value for key, or fallback if unset or empty.
func (c *Config) String(key string, fallback ...string) string {
	if v, ok := c.Get(key); ok && v != "" {
		return v
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return ""
}

// Int returns the integer value for key, or fallback if unset or invalid.
func (c *Config) Int(key string, fallback ...int) int {
	if v, ok := c.Get(key); ok && strings.TrimSpace(v) != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return 0
}

// Int64 returns the int64 value for key, or fallback if unset or invalid.
func (c *Config) Int64(key string, fallback ...int64) int64 {
	if v, ok := c.Get(key); ok && strings.TrimSpace(v) != "" {
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			return n
		}
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return 0
}

// Float64 returns the float64 value for key, or fallback if unset or invalid.
func (c *Config) Float64(key string, fallback ...float64) float64 {
	if v, ok := c.Get(key); ok && strings.TrimSpace(v) != "" {
		if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return f
		}
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return 0
}

// Bool returns the boolean value for key, or fallback if unset or invalid.
// Recognized values (case-insensitive): true/false, 1/0, yes/no, on/off.
func (c *Config) Bool(key string, fallback ...bool) bool {
	if v, ok := c.Get(key); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off":
			return false
		}
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return false
}

// Duration returns the time.Duration value for key (e.g. "30s", "5m", or plain
// integer seconds), or fallback if unset or invalid.
func (c *Config) Duration(key string, fallback ...time.Duration) time.Duration {
	if v, ok := c.Get(key); ok {
		s := strings.TrimSpace(v)
		if s != "" {
			if d, err := time.ParseDuration(s); err == nil {
				return d
			}
			if secs, err := strconv.ParseInt(s, 10, 64); err == nil {
				return time.Duration(secs) * time.Second
			}
		}
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return 0
}

// Strings splits the value for key by sep, trimming whitespace and dropping empty items.
func (c *Config) Strings(key, sep string) []string {
	raw := c.String(key)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// Env returns the normalized application environment:
// EnvProduction ("production"), EnvTest ("test"), or EnvDevelopment ("development").
func (c *Config) Env() string {
	switch strings.ToLower(strings.TrimSpace(c.String("APP_ENV"))) {
	case "production", "prod":
		return EnvProduction
	case "test", "testing":
		return EnvTest
	default:
		return EnvDevelopment
	}
}

// IsProduction reports whether APP_ENV is production.
func (c *Config) IsProduction() bool {
	return c.Env() == EnvProduction
}

// IsDevelopment reports whether APP_ENV is development (including "local", "dev", or empty).
func (c *Config) IsDevelopment() bool {
	return c.Env() == EnvDevelopment
}

// IsTest reports whether APP_ENV is test.
func (c *Config) IsTest() bool {
	return c.Env() == EnvTest
}

// Debug returns APP_DEBUG when explicitly set, or !IsProduction() otherwise.
func (c *Config) Debug() bool {
	if _, ok := c.Get("APP_DEBUG"); ok {
		return c.Bool("APP_DEBUG", !c.IsProduction())
	}
	return !c.IsProduction()
}

// Port returns the normalized listen address from APP_PORT (default ":8080").
// Bare port numbers like "8080" are normalized to ":8080".
func (c *Config) Port() string {
	port := strings.TrimSpace(c.String("APP_PORT", ":8080"))
	if !strings.Contains(port, ":") {
		return ":" + port
	}
	return port
}

// AppURL returns APP_URL, defaulting to "http://localhost" + Port().
func (c *Config) AppURL() string {
	if u := strings.TrimSpace(c.String("APP_URL")); u != "" {
		return u
	}
	port := c.Port()
	if strings.HasPrefix(port, ":") {
		return "http://localhost" + port
	}
	return "http://" + port
}

// AppKey returns APP_KEY (used for session signing & encryption).
func (c *Config) AppKey() string {
	return c.String("APP_KEY")
}

// DBDriver returns DB_DRIVER (default "sqlite").
func (c *Config) DBDriver() string {
	return strings.ToLower(strings.TrimSpace(c.String("DB_DRIVER", "sqlite")))
}

// DBDSN returns DB_DSN if set, or constructs a driver-specific DSN from
// DB_HOST, DB_PORT, DB_USER, DB_PASSWORD/DB_PASS, and DB_NAME.
func (c *Config) DBDSN() string {
	if dsn := strings.TrimSpace(c.String("DB_DSN")); dsn != "" {
		return dsn
	}
	switch c.DBDriver() {
	case "mysql":
		host := c.String("DB_HOST", "127.0.0.1")
		port := c.String("DB_PORT", "3306")
		user := c.String("DB_USER", "root")
		pass := c.String("DB_PASSWORD")
		if pass == "" {
			pass = c.String("DB_PASS")
		}
		name := c.String("DB_NAME", "goigniter")
		auth := user
		if pass != "" {
			auth += ":" + pass
		}
		return fmt.Sprintf("%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			auth, host, port, name)
	case "postgres", "postgresql":
		host := c.String("DB_HOST", "127.0.0.1")
		port := c.String("DB_PORT", "5432")
		user := c.String("DB_USER", "postgres")
		pass := c.String("DB_PASSWORD")
		if pass == "" {
			pass = c.String("DB_PASS")
		}
		name := c.String("DB_NAME", "goigniter")
		sslmode := c.String("DB_SSLMODE", "disable")
		auth := user
		if pass != "" {
			auth += ":" + pass
		}
		return fmt.Sprintf("postgres://%s@%s:%s/%s?sslmode=%s",
			auth, host, port, name, sslmode)
	default:
		return "./app.db"
	}
}

// Env is a package-level shortcut for DefaultConfig().String(key, fallback...).
func Env(key string, fallback ...string) string {
	return defaultConfig.String(key, fallback...)
}
