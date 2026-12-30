package core

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/semutdev/goigniter/system/libraries/validation"
)

func TestCentralizedErrorHandlerContentNegotiation(t *testing.T) {
	app := New()

	app.GET("/forbidden", func(c *Context) error {
		return NewHTTPError(http.StatusForbidden, "Insufficient permissions")
	})
	app.GET("/validate-err", func(c *Context) error {
		return validation.Errors{"email": "Invalid email"}
	})
	app.GET("/boom", func(c *Context) error {
		return WrapHTTPError(http.StatusInternalServerError, errors.New("sql secret password"), "Database error")
	})

	// 1. JSON client on 403
	reqJSON := httptest.NewRequest("GET", "/forbidden", nil)
	reqJSON.Header.Set("Accept", "application/json")
	recJSON := httptest.NewRecorder()
	app.ServeHTTP(recJSON, reqJSON)
	if recJSON.Code != http.StatusForbidden || !strings.Contains(recJSON.Body.String(), `"error":"Insufficient permissions"`) {
		t.Errorf("JSON 403 = %d %s", recJSON.Code, recJSON.Body.String())
	}

	// 2. JSON client on validation.Errors -> 422 with field map
	reqVal := httptest.NewRequest("GET", "/validate-err", nil)
	reqVal.Header.Set("Accept", "application/json")
	recVal := httptest.NewRecorder()
	app.ServeHTTP(recVal, reqVal)
	if recVal.Code != http.StatusUnprocessableEntity || !strings.Contains(recVal.Body.String(), `"email":"Invalid email"`) {
		t.Errorf("JSON 422 = %d %s", recVal.Code, recVal.Body.String())
	}

	// 3. HTML browser client on 404
	reqHTML := httptest.NewRequest("GET", "/does-not-exist", nil)
	reqHTML.Header.Set("Accept", "text/html,application/xhtml+xml")
	recHTML := httptest.NewRecorder()
	app.ServeHTTP(recHTML, reqHTML)
	if recHTML.Code != http.StatusNotFound || !strings.Contains(recHTML.Header().Get("Content-Type"), "text/html") {
		t.Errorf("HTML 404 = %d ct=%s", recHTML.Code, recHTML.Header().Get("Content-Type"))
	}

	// 4. Production hides internal 500 cause
	reqBoom := httptest.NewRequest("GET", "/boom", nil)
	reqBoom.Header.Set("Accept", "application/json")
	recBoom := httptest.NewRecorder()
	app.ServeHTTP(recBoom, reqBoom)
	if recBoom.Code != http.StatusInternalServerError || strings.Contains(recBoom.Body.String(), "sql secret") {
		t.Errorf("production 500 leaked internal cause: %s", recBoom.Body.String())
	}
}

func TestCustomErrorHandlerOverride(t *testing.T) {
	app := New()
	app.SetErrorHandler(func(c *Context, err error) {
		_ = c.JSON(http.StatusTeapot, Map{"custom": err.Error()})
	})
	app.GET("/fail", func(c *Context) error {
		return errors.New("custom failure")
	})

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest("GET", "/fail", nil))
	if rec.Code != http.StatusTeapot || !strings.Contains(rec.Body.String(), `"custom":"custom failure"`) {
		t.Errorf("custom ErrorHandler failed: %d %s", rec.Code, rec.Body.String())
	}
}

func TestGracefulShutdownDrainsInFlightRequests(t *testing.T) {
	app := New()
	inHandler := make(chan struct{})
	allowFinish := make(chan struct{})

	app.GET("/slow", func(c *Context) error {
		close(inHandler)
		<-allowFinish
		return c.String(http.StatusOK, "drained-cleanly")
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := &http.Server{Addr: addr, Handler: app}
	doneCh := make(chan error, 1)
	go func() {
		doneCh <- app.RunServerGraceful(ctx, srv, 5*time.Second)
	}()

	// Wait until server accepts connections
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if conn, err := net.Dial("tcp", addr); err == nil {
			_ = conn.Close()
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	type respResult struct {
		body string
		code int
		err  error
	}
	respCh := make(chan respResult, 1)
	go func() {
		resp, err := http.Get("http://" + addr + "/slow")
		if err != nil {
			respCh <- respResult{err: err}
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		respCh <- respResult{body: string(b), code: resp.StatusCode}
	}()

	// Wait for request to enter handler, then trigger graceful shutdown!
	<-inHandler
	cancel()

	// Unblock the slow handler 50ms later; Shutdown must wait for it!
	time.Sleep(50 * time.Millisecond)
	close(allowFinish)

	res := <-respCh
	if res.err != nil || res.code != http.StatusOK || res.body != "drained-cleanly" {
		t.Fatalf("in-flight request failed during graceful shutdown: %+v", res)
	}

	if err := <-doneCh; err != nil {
		t.Fatalf("RunServerGraceful returned unexpected error: %v", err)
	}
}
