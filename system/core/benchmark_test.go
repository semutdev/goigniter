package core

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStaticServesGetAndHeadPreservingPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("static-ok"), 0o644); err != nil {
		t.Fatal(err)
	}

	app := New()
	var seenPath string
	app.Use(func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			err := next(c)
			seenPath = c.Path()
			return err
		}
	})
	app.Static("/static/", dir)

	recGet := httptest.NewRecorder()
	app.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/static/hello.txt", nil))
	if recGet.Code != http.StatusOK || recGet.Body.String() != "static-ok" {
		t.Fatalf("GET static = %d %q", recGet.Code, recGet.Body.String())
	}
	if seenPath != "/static/hello.txt" {
		t.Errorf("middleware saw mutated path %q, want /static/hello.txt", seenPath)
	}

	recHead := httptest.NewRecorder()
	app.ServeHTTP(recHead, httptest.NewRequest(http.MethodHead, "/static/hello.txt", nil))
	if recHead.Code != http.StatusOK || recHead.Body.Len() != 0 {
		t.Errorf("HEAD static = %d len=%d", recHead.Code, recHead.Body.Len())
	}
}

func BenchmarkApplicationStaticRoute(b *testing.B) {
	app := New()
	app.GET("/health", func(c *Context) error {
		return c.NoContent(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
	}
}

func BenchmarkApplicationParamRoute(b *testing.B) {
	app := New()
	app.GET("/api/v1/users/:id/orders/:orderId", func(c *Context) error {
		_ = c.Param("id")
		_ = c.Param("orderId")
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/42/orders/1084", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
	}
}

func BenchmarkApplicationJSONResponse(b *testing.B) {
	app := New()
	app.GET("/api/ping", func(c *Context) error {
		return c.JSON(http.StatusOK, Map{"status": "ok"})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/ping", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
	}
}
