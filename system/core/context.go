package core

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

// Context represents the context of an HTTP request.
type Context struct {
	Request  *http.Request
	Response http.ResponseWriter

	recorder   responseRecorder
	params     map[string]string
	query      url.Values
	store      map[string]any
	controller ControllerInterface
	written    bool
	app        *Application
}

type responseRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (r *responseRecorder) WriteHeader(code int) {
	if !r.written {
		r.status = code
		r.written = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	if !r.written {
		r.status = http.StatusOK
		r.written = true
	}
	return r.ResponseWriter.Write(b)
}

func (r *responseRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (r *responseRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := r.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, errors.New("http.Hijacker not supported by underlying ResponseWriter")
}

func (r *responseRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

var contextPool = sync.Pool{
	New: func() any {
		return &Context{
			params: make(map[string]string),
			store:  make(map[string]any),
		}
	},
}

func acquireContext(w http.ResponseWriter, r *http.Request, app *Application) *Context {
	ctx := contextPool.Get().(*Context)
	ctx.Request = r
	ctx.recorder = responseRecorder{
		ResponseWriter: w,
		status:         http.StatusOK,
		written:        false,
	}
	ctx.Response = &ctx.recorder
	ctx.query = nil
	ctx.written = false
	ctx.app = app
	return ctx
}

func releaseContext(ctx *Context) {
	ctx.Request = nil
	ctx.Response = nil
	ctx.recorder.ResponseWriter = nil
	ctx.controller = nil
	ctx.app = nil
	for k := range ctx.params {
		delete(ctx.params, k)
	}
	for k := range ctx.store {
		delete(ctx.store, k)
	}
	contextPool.Put(ctx)
}

// StatusCode returns the HTTP status code written to the response (defaults to 200).
func (c *Context) StatusCode() int {
	if c.recorder.ResponseWriter != nil {
		return c.recorder.status
	}
	return http.StatusOK
}

// Written reports whether response headers or body bytes have already been sent.
func (c *Context) Written() bool {
	return c.written || c.recorder.written
}

// --- Response Helpers ---

func (c *Context) JSON(code int, data any) error {
	c.Response.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.Response.WriteHeader(code)
	c.written = true
	return json.NewEncoder(c.Response).Encode(data)
}

func (c *Context) HTML(code int, html string) error {
	c.Response.Header().Set("Content-Type", "text/html; charset=utf-8")
	c.Response.WriteHeader(code)
	c.written = true
	_, err := c.Response.Write([]byte(html))
	return err
}

func (c *Context) String(code int, s string) error {
	c.Response.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.Response.WriteHeader(code)
	c.written = true
	_, err := c.Response.Write([]byte(s))
	return err
}

func (c *Context) Redirect(code int, url string) error {
	if code < 300 || code > 308 {
		code = http.StatusFound
	}
	http.Redirect(c.Response, c.Request, url, code)
	c.written = true
	return nil
}

func (c *Context) File(filepath string) error {
	http.ServeFile(c.Response, c.Request, filepath)
	c.written = true
	return nil
}

func (c *Context) NoContent(code int) error {
	c.Response.WriteHeader(code)
	c.written = true
	return nil
}

func (c *Context) Blob(code int, contentType string, data []byte) error {
	c.Response.Header().Set("Content-Type", contentType)
	c.Response.WriteHeader(code)
	c.written = true
	_, err := c.Response.Write(data)
	return err
}

// --- Input Helpers ---

func (c *Context) Param(name string) string {
	return c.params[name]
}

func (c *Context) ParamInt(name string) (int, error) {
	return strconv.Atoi(c.params[name])
}

func (c *Context) Query(name string) string {
	if c.query == nil {
		c.query = c.Request.URL.Query()
	}
	return c.query.Get(name)
}

func (c *Context) QueryDefault(name, def string) string {
	if c.query == nil {
		c.query = c.Request.URL.Query()
	}
	if v := c.query.Get(name); v != "" {
		return v
	}
	return def
}

func (c *Context) QueryInt(name string) (int, error) {
	return strconv.Atoi(c.Query(name))
}

func (c *Context) QueryIntDefault(name string, def int) int {
	if v, err := c.QueryInt(name); err == nil {
		return v
	}
	return def
}

func (c *Context) Form(name string) string {
	return c.Request.FormValue(name)
}

// FormValue is an alias for Form (for compatibility).
func (c *Context) FormValue(name string) string {
	return c.Request.FormValue(name)
}

func (c *Context) Bind(dest any) error {
	contentType := strings.ToLower(c.Request.Header.Get("Content-Type"))
	switch {
	case strings.HasPrefix(contentType, "application/x-www-form-urlencoded"),
		strings.HasPrefix(contentType, "multipart/form-data"):
		return c.BindForm(dest)
	default:
		err := json.NewDecoder(c.Request.Body).Decode(dest)
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return ErrBodyTooLarge
		}
		return err
	}
}

// BindWithLimit binds JSON body with a maximum size limit (in bytes).
// Prevents memory exhaustion attacks from large request bodies.
func (c *Context) BindWithLimit(dest any, maxBytes int64) error {
	// Check Content-Length header first
	if c.Request.ContentLength > maxBytes {
		return ErrBodyTooLarge
	}

	// Limit the reader; MaxBytesReader reports overflow as an error
	// instead of silently truncating the JSON.
	limitedReader := http.MaxBytesReader(c.Response, c.Request.Body, maxBytes)
	decoder := json.NewDecoder(limitedReader)

	err := decoder.Decode(dest)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return ErrBodyTooLarge
		}
		return err
	}

	return nil
}

// BodyWithLimit reads the request body with a size limit.
func (c *Context) BodyWithLimit(maxBytes int64) ([]byte, error) {
	if c.Request.ContentLength > maxBytes {
		return nil, ErrBodyTooLarge
	}
	limitedReader := io.LimitReader(c.Request.Body, maxBytes+1)
	body, err := io.ReadAll(limitedReader)
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > maxBytes {
		return nil, ErrBodyTooLarge
	}
	return body, nil
}

func (c *Context) Body() ([]byte, error) {
	return io.ReadAll(c.Request.Body)
}

// --- Request Info ---

func (c *Context) Method() string {
	return c.Request.Method
}

func (c *Context) Path() string {
	return c.Request.URL.Path
}

// IP returns the client IP address (without port).
//
// By default it is the address of the TCP peer. X-Forwarded-For and
// X-Real-IP are only honored when the peer is a trusted proxy registered
// with Application.SetTrustedProxies; otherwise any client could spoof
// them to evade rate limits or IP-based rules.
func (c *Context) IP() string {
	remote := c.Request.RemoteAddr
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remote = host
	}

	if c.app == nil || !c.app.isTrustedProxy(remote) {
		return remote
	}

	// Walk X-Forwarded-For right to left: entries appended by our own
	// proxies come last, the first untrusted one is the real client.
	if xff := c.Request.Header.Values("X-Forwarded-For"); len(xff) > 0 {
		parts := strings.Split(strings.Join(xff, ","), ",")
		for i := len(parts) - 1; i >= 0; i-- {
			ip := strings.TrimSpace(parts[i])
			if _, err := netip.ParseAddr(ip); err != nil {
				return remote
			}
			if !c.app.isTrustedProxy(ip) {
				return ip
			}
		}
		return strings.TrimSpace(parts[0])
	}

	if xri := strings.TrimSpace(c.Request.Header.Get("X-Real-IP")); xri != "" {
		if _, err := netip.ParseAddr(xri); err == nil {
			return xri
		}
	}
	return remote
}

func (c *Context) Header(name string) string {
	return c.Request.Header.Get(name)
}

func (c *Context) SetHeader(name, value string) {
	c.Response.Header().Set(name, value)
}

func (c *Context) Cookie(name string) (*http.Cookie, error) {
	return c.Request.Cookie(name)
}

func (c *Context) SetCookie(cookie *http.Cookie) {
	http.SetCookie(c.Response, cookie)
}

// --- Request-Scoped Storage ---

func (c *Context) Set(key string, value any) {
	c.store[key] = value
}

func (c *Context) Get(key string) any {
	return c.store[key]
}

func (c *Context) GetString(key string) string {
	if v, ok := c.store[key].(string); ok {
		return v
	}
	return ""
}

func (c *Context) GetInt(key string) int {
	if v, ok := c.store[key].(int); ok {
		return v
	}
	return 0
}

// --- View Rendering ---

func (c *Context) View(name string, data Map) error {
	if c.app == nil || c.app.renderer == nil {
		return c.HTML(200, "Template engine not configured")
	}
	// Only write header once (for multiple View() calls pattern)
	if !c.written {
		c.Response.Header().Set("Content-Type", "text/html; charset=utf-8")
		c.Response.WriteHeader(200)
		c.written = true
	}
	return c.app.renderer.Render(c.Response, name, data)
}

func (c *Context) ViewWithCode(code int, name string, data Map) error {
	if c.app == nil || c.app.renderer == nil {
		return c.HTML(code, "Template engine not configured")
	}
	// Only write header once (for multiple View() calls pattern)
	if !c.written {
		c.Response.Header().Set("Content-Type", "text/html; charset=utf-8")
		c.Response.WriteHeader(code)
		c.written = true
	}
	return c.app.renderer.Render(c.Response, name, data)
}

// Render renders a template to string for composition.
// Use this to render partials that will be passed to a layout.
// Example:
//
//	sidebar, _ := c.Render("partials/sidebar", data)
//	c.View("layouts/main", core.Map{"Sidebar": sidebar})
func (c *Context) Render(name string, data Map) (string, error) {
	if c.app == nil || c.app.renderer == nil {
		return "", &TemplateError{Message: "template engine not configured"}
	}

	var buf bytes.Buffer
	err := c.app.renderer.Render(&buf, name, data)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

// TemplateError represents a template rendering error.
type TemplateError struct {
	Message string
}

func (e *TemplateError) Error() string {
	return e.Message
}

// ErrBodyTooLarge is returned when the request body exceeds the limit.
var ErrBodyTooLarge = &BodySizeError{Message: "request body too large"}

// BodySizeError represents an error when request body is too large.
type BodySizeError struct {
	Message string
}

func (e *BodySizeError) Error() string {
	return e.Message
}
