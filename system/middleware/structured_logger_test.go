package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/semutdev/goigniter/system/core"
	giLog "github.com/semutdev/goigniter/system/libraries/log"
)

func TestStructuredLoggerMiddleware(t *testing.T) {
	var buf bytes.Buffer
	sl := giLog.New(giLog.Config{
		Level:  "debug",
		Format: giLog.FormatJSON,
		Output: &buf,
	})

	app := core.New()
	app.Use(StructuredLogger(sl))

	app.GET("/ok", func(c *core.Context) error {
		return c.JSON(http.StatusCreated, core.Map{"ok": true})
	})
	app.GET("/denied", func(c *core.Context) error {
		return core.NewHTTPError(http.StatusForbidden, "no access")
	})

	// 1. 201 Created -> INFO
	rec1 := httptest.NewRecorder()
	app.ServeHTTP(rec1, httptest.NewRequest("GET", "/ok", nil))
	var line1 map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line1); err != nil {
		t.Fatalf("parse log 1: %v\nraw: %s", err, buf.String())
	}
	if line1["level"] != "INFO" || line1["status"] != float64(201) || line1["path"] != "/ok" {
		t.Errorf("unexpected log 1: %+v", line1)
	}

	// 2. 403 HTTPError -> WARN with accurate status even before DefaultErrorHandler writes response
	buf.Reset()
	rec2 := httptest.NewRecorder()
	app.ServeHTTP(rec2, httptest.NewRequest("GET", "/denied", nil))
	firstLine := strings.Split(strings.TrimSpace(buf.String()), "\n")[0]
	var line2 map[string]any
	if err := json.Unmarshal([]byte(firstLine), &line2); err != nil {
		t.Fatalf("parse log 2: %v\nraw: %s", err, buf.String())
	}
	if line2["level"] != "WARN" || line2["status"] != float64(403) {
		t.Errorf("unexpected log 2: %+v", line2)
	}
}
