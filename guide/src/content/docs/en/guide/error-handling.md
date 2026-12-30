---
title: Error Handling & Shutdown
description: Centralized HTTP error handling, content negotiation, and graceful server shutdown in Goigniter.
sidebar:
  badge:
    text: New
    variant: tip
---

Goigniter provides centralized error handling (`core.ErrorHandler` and `core.HTTPError`) alongside built-in graceful shutdown (`app.RunGraceful` and `app.Shutdown`) for zero-downtime deployments.

## Returning `HTTPError` from Handlers

Return `core.NewHTTPError(code, message)` or `core.WrapHTTPError(code, cause, message)` from any route handler or controller action:

```go
app.GET("/orders/:id", func(c *core.Context) error {
	id, err := c.ParamInt("id")
	if err != nil || id <= 0 {
		return core.NewHTTPError(http.StatusBadRequest, "Invalid order ID")
	}

	order, err := models.FindOrderByID(config.DB, int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return core.NewHTTPError(http.StatusNotFound, "Order not found")
	}
	if err != nil {
		// Internal cause is logged server-side, never leaked in production!
		return core.WrapHTTPError(http.StatusInternalServerError, err, "Could not load order")
	}

	return c.JSON(http.StatusOK, order)
})
```

You can also return `validation.Errors` directly from a handler — Goigniter automatically maps it to `422 Unprocessable Entity`!

## Automatic Content Negotiation & Production Safety

`core.DefaultErrorHandler` inspects the incoming `Accept` and `Content-Type` headers:
- **JSON clients** (`Accept: application/json` or `Content-Type: application/json`): receive `{"error": "...", "errors": ...}` with `application/json`.
- **Browser HTML clients** (`Accept: text/html`): receive an HTML-escaped status page.
- **Plain HTTP clients**: receive `text/plain` status output.

When `app.SetDebug(false)` is active (the default, and automatic when `APP_ENV=production`), internal `5xx` error details (SQL errors, file paths, stack details) are **never sent to the client** — only logged server-side.

## Custom Error Handler

Install a custom error handler (for example, to render branded `views/errors/404.html` templates):

```go
app.SetErrorHandler(func(c *core.Context, err error) {
	if c.Written() {
		return
	}
	code := core.StatusFromError(err)
	if c.WantsJSON() {
		core.DefaultErrorHandler(c, err)
		return
	}
	if code == http.StatusNotFound {
		_ = c.ViewWithCode(http.StatusNotFound, "errors/404", core.Map{"Title": "Page Not Found"})
		return
	}
	core.DefaultErrorHandler(c, err)
})
```

## Graceful Shutdown

Use `app.RunGraceful(addr, timeout...)` in `main.go` to listen for `SIGINT` (`Ctrl+C`) and `SIGTERM` (`docker stop`, Kubernetes, systemd) and drain in-flight requests cleanly (default timeout `10s`):

```go
// Drains active requests for up to 15 seconds on SIGINT/SIGTERM, then returns nil
if err := app.RunGraceful(cfg.Port(), 15*time.Second); err != nil {
	log.Fatal(err)
}
```

For custom lifecycles or programmatic shutdown, call `app.Shutdown(ctx)` or `app.RunServerGraceful(ctx, srv, timeout)`.

---

Next: [Structured Logging](/en/guide/logging) for JSON and text application logs.
