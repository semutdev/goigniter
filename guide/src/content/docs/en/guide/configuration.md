---
title: Configuration & .env
description: Load .env files and read typed configuration values in Goigniter.
sidebar:
  badge:
    text: New
    variant: tip
---

Goigniter includes a built-in `.env` loader and thread-safe configuration helper in `system/core` with **zero external dependencies** (no `godotenv` needed).

## Quick Start

Call `core.LoadConfig()` at the top of `main.go`:

```go
package main

import (
	"log"

	"github.com/semutdev/goigniter/system/core"
)

func main() {
	cfg, err := core.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	app := core.New()
	app.SetConfig(cfg)
	app.SetDebug(cfg.Debug())

	log.Fatal(app.Run(cfg.Port()))
}
```

### How `.env` Loading Works

- **Missing `.env` is safe in production**: Calling `core.LoadConfig()` or `core.LoadEnv()` without arguments loads `.env` if present and silently continues when the file does not exist (ideal for Docker/Kubernetes where variables come from OS env).
- **OS environment takes precedence**: `LoadConfig()` and `LoadEnv()` never overwrite variables already set in the OS environment. Use `core.OverloadEnv()` if you explicitly want file values to win.
- **Multiple files**: Pass explicit paths such as `core.LoadConfig(".env.local", ".env")`. When explicit filenames are provided, a missing file returns an error.

## `.env` Syntax

The built-in parser (`core.ParseEnv`) supports standard `.env` conventions:

```bash
# Comments and blank lines
APP_ENV=development
APP_PORT=:8080
export APP_URL=http://localhost:8080

# Quoted values
APP_NAME="My GoIgniter App\nAdmin Portal"
RAW_SECRET='literal value # not a comment'

# Inline comments on unquoted values
MAX_UPLOAD_MB=10 # maximum upload size
FEATURE_REGISTRATION=true
REQUEST_TIMEOUT=30s
ALLOWED_ORIGINS=https://app.example.com, https://admin.example.com
```

## Typed Accessors

Read typed values with optional default fallbacks:

```go
appName := cfg.String("APP_NAME", "GoIgniter")
maxItems := cfg.Int("MAX_UPLOAD_MB", 5)
maxBytes := cfg.Int64("MAX_BODY_BYTES", 32<<20)
taxRate := cfg.Float64("TAX_RATE", 0.11)
canRegister := cfg.Bool("FEATURE_REGISTRATION", false)
timeout := cfg.Duration("REQUEST_TIMEOUT", 15*time.Second)
origins := cfg.Strings("ALLOWED_ORIGINS", ",")
```

- **`Bool`** accepts `true`/`false`, `1`/`0`, `yes`/`no`, and `on`/`off` (case-insensitive).
- **`Duration`** accepts Go duration strings (`"500ms"`, `"30s"`, `"5m"`) as well as plain integer seconds (`"30"` → `30s`).
- **`Set(key, value)`** overrides a key in memory (useful in tests with `core.NewConfig(map[string]string{...})`).
- **`core.Env("KEY", "default")`** provides a quick package-level string lookup against `core.DefaultConfig()`.

## Built-in Application & Database Helpers

`core.Config` standardizes common GoIgniter environment variables:

| Variable | Helper | Behavior |
|---|---|---|
| `APP_ENV` | `cfg.Env()` | Normalizes to `"development"`, `"production"` (`prod`/`production`), or `"test"` (`test`/`testing`) |
| `APP_ENV` | `cfg.IsDevelopment()` / `cfg.IsProduction()` / `cfg.IsTest()` | Boolean environment checks (also available on `app.IsProduction()`, etc.) |
| `APP_DEBUG` | `cfg.Debug()` | Uses `APP_DEBUG` if set; otherwise `true` outside production and `false` in production |
| `APP_PORT` | `cfg.Port()` | Defaults to `":8080"`; bare numbers like `"8080"` are normalized to `":8080"` |
| `APP_URL` | `cfg.AppURL()` | Defaults to `"http://localhost" + cfg.Port()` |
| `APP_KEY` | `cfg.AppKey()` | Secret key for session signing & encryption |
| `DB_DRIVER` | `cfg.DBDriver()` | Lowercased database driver, defaulting to `"sqlite"` |
| `DB_DSN` | `cfg.DBDSN()` | Returns `DB_DSN`, or builds a DSN from `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`/`DB_PASS`, `DB_NAME` (or `"./app.db"` for SQLite) |

---

Next: [Routing](/en/guide/03-routing) to learn how URLs map to handlers and controllers.
