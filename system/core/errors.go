package core

import (
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"strings"

	"github.com/semutdev/goigniter/system/libraries/validation"
)

// ErrorHandler handles errors returned from route handlers, middleware, and unmatched routes.
type ErrorHandler func(c *Context, err error)

// HTTPError represents an HTTP error with an explicit status code, safe client-facing
// message, optional structured details (e.g. validation field errors), and optional internal cause.
type HTTPError struct {
	Code     int
	Message  string
	Details  any
	Internal error
}

// NewHTTPError creates a new HTTPError for code. If message is omitted, http.StatusText(code) is used.
func NewHTTPError(code int, message ...string) *HTTPError {
	if code < 100 || code > 599 {
		code = http.StatusInternalServerError
	}
	msg := http.StatusText(code)
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return &HTTPError{
		Code:    code,
		Message: msg,
	}
}

// WrapHTTPError creates an HTTPError wrapping an internal error cause.
// In production (!debug), 5xx internal error causes are logged server-side and never sent to clients.
func WrapHTTPError(code int, internal error, message ...string) *HTTPError {
	he := NewHTTPError(code, message...)
	he.Internal = internal
	return he
}

// WithDetails attaches structured error details (such as field-level validation errors) and returns e.
func (e *HTTPError) WithDetails(details any) *HTTPError {
	e.Details = details
	return e
}

// Error implements the error interface.
func (e *HTTPError) Error() string {
	if e.Internal != nil {
		return fmt.Sprintf("code=%d, message=%s, internal=%v", e.Code, e.Message, e.Internal)
	}
	return fmt.Sprintf("code=%d, message=%s", e.Code, e.Message)
}

// Unwrap returns the underlying internal error, if any.
func (e *HTTPError) Unwrap() error {
	return e.Internal
}

// SetErrorHandler installs a custom centralized error handler on the application.
func (app *Application) SetErrorHandler(fn ErrorHandler) {
	app.errorHandler = fn
}

// ErrorHandler returns the active error handler (defaulting to DefaultErrorHandler).
func (app *Application) ErrorHandler() ErrorHandler {
	if app.errorHandler != nil {
		return app.errorHandler
	}
	return DefaultErrorHandler
}

// WantsJSON reports whether the client prefers a JSON response based on Accept and Content-Type headers.
func (c *Context) WantsJSON() bool {
	if c == nil || c.Request == nil {
		return false
	}
	accept := strings.ToLower(c.Request.Header.Get("Accept"))
	if strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/html") {
		return true
	}
	if accept == "" || accept == "*/*" {
		ct := strings.ToLower(c.Request.Header.Get("Content-Type"))
		if strings.HasPrefix(ct, "application/json") {
			return true
		}
	}
	return false
}

// DefaultErrorHandler formats errors as JSON, HTML, or plain text depending on the client's
// Accept/Content-Type headers, hiding internal 5xx details when debug mode is off.
func DefaultErrorHandler(c *Context, err error) {
	if c == nil || err == nil || c.Written() {
		return
	}

	debug := c.app != nil && c.app.debug
	code, msg, details := classifyError(err, debug)

	if c.WantsJSON() {
		payload := Map{"error": msg}
		if details != nil {
			payload["errors"] = details
		}
		_ = c.JSON(code, payload)
		return
	}

	accept := strings.ToLower(c.Header("Accept"))
	if strings.Contains(accept, "text/html") {
		title := fmt.Sprintf("%d %s", code, http.StatusText(code))
		body := fmt.Sprintf(
			"<!DOCTYPE html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>%s</title>"+
				"<style>body{font-family:system-ui,-apple-system,sans-serif;max-width:600px;margin:4rem auto;padding:0 1.5rem;color:#1f2937}h1{font-size:1.5rem;margin-bottom:.5rem}p{color:#4b5563;line-height:1.5}</style>"+
				"</head><body><h1>%s</h1><p>%s</p></body></html>",
			html.EscapeString(title),
			html.EscapeString(title),
			html.EscapeString(msg),
		)
		_ = c.HTML(code, body)
		return
	}

	http.Error(c.Response, msg, code)
}

// StatusFromError returns the HTTP status code that DefaultErrorHandler assigns to err.
func StatusFromError(err error) int {
	if err == nil {
		return http.StatusOK
	}
	code, _, _ := classifyError(err, false)
	return code
}

func classifyError(err error, debug bool) (code int, message string, details any) {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		code = httpErr.Code
		if code < 100 || code > 599 {
			code = http.StatusInternalServerError
		}
		details = httpErr.Details
		message = httpErr.Message
		if message == "" {
			message = http.StatusText(code)
		}
		if code >= 500 && debug && httpErr.Internal != nil {
			message = fmt.Sprintf("%s: %v", message, httpErr.Internal)
		}
		return code, message, details
	}

	var valErrs validation.Errors
	if errors.As(err, &valErrs) {
		return http.StatusUnprocessableEntity, "Validation failed", valErrs
	}

	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) || errors.Is(err, ErrBodyTooLarge) {
		code = http.StatusRequestEntityTooLarge
		if debug {
			return code, err.Error(), nil
		}
		return code, http.StatusText(code), nil
	}

	code = http.StatusInternalServerError
	if debug {
		return code, err.Error(), nil
	}
	return code, http.StatusText(code), nil
}

// handleError logs unexpected handler errors and delegates response rendering to ErrorHandler.
func (app *Application) handleError(c *Context, err error, logErr bool) {
	if logErr {
		log.Printf("[ERROR] %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	}
	if c.Written() {
		return
	}
	app.ErrorHandler()(c, err)
}
