---
title: Structured Logging
description: Structured application and HTTP request logging with severity levels and JSON/text output in Goigniter.
sidebar:
  badge:
    text: New
    variant: tip
---

Goigniter includes a zero-dependency structured logging library (`system/libraries/log`) built on Go's standard `log/slog`, with dynamic severity levels (`DEBUG`, `INFO`, `WARN`, `ERROR`) and `text` or `json` output formats.

## Configuration via `.env`

Initialize the default logger from `core.Config`:

```bash
# .env
LOG_LEVEL=info   # debug, info, warn, error
LOG_FORMAT=json  # text or json
```

> When `LOG_LEVEL` / `LOG_FORMAT` are omitted, `InitFromAppConfig(cfg)` defaults to `debug` + `text` in development and `info` + `json` in production (`APP_ENV=production`).

```go
import (
	"github.com/semutdev/goigniter/system/core"
	giLog "github.com/semutdev/goigniter/system/libraries/log"
	"github.com/semutdev/goigniter/system/middleware"
)

func main() {
	cfg, _ := core.LoadConfig()
	logger := giLog.InitFromAppConfig(cfg)

	app := core.New()
	app.Use(middleware.StructuredLogger(logger))
	// ...
}
```

## Logging in Application Code

Pass structured key-value pairs after the message:

```go
giLog.Debug("cache miss", "key", "product:42")
giLog.Info("order placed", "order_id", 1084, "user_id", 7, "total", 149000)
giLog.Warn("slow external API", "provider", "shipping", "duration_ms", 1840)
giLog.Error("payment webhook failed", "err", err, "invoice", "INV-2026-99")
```

Create scoped child loggers with `.With(...)` and adjust levels at runtime with `.SetLevel(...)`:

```go
billingLog := giLog.With("module", "billing", "env", cfg.Env())
billingLog.Info("invoice generated", "invoice_id", 501)

// Dynamically enable debug logs without restarting
giLog.Default().SetLevel("debug")
```

## Writing Logs to a File

Use `log.NewFile(path, cfg)` to append structured logs to a file on disk:

```go
fileLog, fileHandle, err := giLog.NewFile("./storage/logs/app.log", giLog.Config{
	Level:  "info",
	Format: giLog.FormatJSON,
})
if err != nil {
	panic(err)
}
defer fileHandle.Close()

fileLog.Info("worker started", "pid", os.Getpid())
```

---

Next: [Validation](/en/guide/validation) for validating forms, query parameters, and JSON requests.
