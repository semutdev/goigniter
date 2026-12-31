package middleware

import (
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/semutdev/goigniter/system/core"
)

func TestCSRFRejectsMalformedInjectedCookieAndEscapesHTML(t *testing.T) {
	app := core.New()
	app.Use(CSRF())

	var fieldHTML, metaHTML, tok string
	app.GET("/form", func(c *core.Context) error {
		tok = CSRFToken(c)
		fieldHTML = CSRFFormField(c)
		metaHTML = CSRFMetaTag(c)
		return c.String(http.StatusOK, fieldHTML)
	})

	req := httptest.NewRequest(http.MethodGet, "/form", nil)
	req.AddCookie(&http.Cookie{
		Name:  "csrf_token",
		Value: `"><script>alert(1)</script>`,
	})
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if len(tok) != 64 {
		t.Fatalf("expected regenerated 64-char hex CSRF token, got %q", tok)
	}
	if _, err := hex.DecodeString(tok); err != nil {
		t.Fatalf("regenerated token is not valid hex: %v", err)
	}
	if strings.Contains(fieldHTML, "<script>") || strings.Contains(metaHTML, "<script>") {
		t.Fatalf("XSS payload leaked into CSRF HTML helpers: %s / %s", fieldHTML, metaHTML)
	}
}
