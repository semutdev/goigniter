package log

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/semutdev/goigniter/system/core"
)

func TestLoggerJSONAndLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	l := New(Config{
		Level:  "warn",
		Format: FormatJSON,
		Output: &buf,
	})

	l.Debug("debug-ignored", "k", 1)
	l.Info("info-ignored", "k", 2)
	l.Warn("disk-space-low", "free_mb", 128)

	if strings.Contains(buf.String(), "ignored") {
		t.Fatalf("filtered levels leaked into output: %s", buf.String())
	}

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("invalid JSON log output: %v\nraw: %s", err, buf.String())
	}
	if entry["msg"] != "disk-space-low" || entry["level"] != "WARN" || entry["free_mb"] != float64(128) {
		t.Errorf("unexpected JSON fields: %+v", entry)
	}

	// Dynamic SetLevel enables DEBUG at runtime
	buf.Reset()
	child := l.With("service", "billing")
	l.SetLevel("debug")
	child.Debug("debug-enabled")
	if !strings.Contains(buf.String(), `"service":"billing"`) || !strings.Contains(buf.String(), `"msg":"debug-enabled"`) {
		t.Errorf("child logger with dynamic debug level failed: %s", buf.String())
	}
}

func TestNewFileAndAppConfigDefaults(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "logs", "app.log")
	fl, f, err := NewFile(logPath, Config{Level: "info", Format: FormatText})
	if err != nil {
		t.Fatalf("NewFile failed: %v", err)
	}
	fl.Info("hello-file", "port", 8080)
	_ = f.Close()

	prodCfg := core.NewConfig(map[string]string{"APP_ENV": "production"})
	pl := NewFromAppConfig(prodCfg)
	if pl.Slog() == nil {
		t.Error("expected non-nil slogger")
	}
}
