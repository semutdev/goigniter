# CLAUDE.md

This file provides guidance to AI coding agents when working with code in this repository.

## Build & Test Commands

```bash
# Run all tests
go test ./...

# Run tests with race detector
go test -race ./...

# Run CLI end-to-end test (short skips generated project build)
go test -short ./cmd/goigniter/...

# Run an example
go run ./examples/simple
```

## Architecture

GoIgniter is a lightweight Go web framework inspired by CodeIgniter 3, built on `net/http` stdlib with zero external HTTP dependencies and a built-in CI3-style Query Builder (no ORM).

### Framework Layout (`system/`)

- `system/core/`: `Application`, `Config` & `.env` loader (`config.go`), radix-tree router (`internal/radix/`), `Context` (including `BindForm`, `BindAndValidate`, `ValidateForm`), `Controller`, `Registry` (`AutoRoute`), `Version`
- `system/middleware/`: `Logger`, `Recovery`, `CORS`, `CSRF`, `RateLimit`, `SecurityHeaders`, `Auth`
- `system/libraries/database/`: CI3-style Query Builder (`DB`, `Builder`, `RawResult`, `Paginate`, `Like`, `WhereGroup`, `InsertBatch`, `UpdateBatch`), struct scanning via `db`/`json` tags, transactions, MySQL + pure-Go SQLite (`modernc.org/sqlite`) drivers
- `system/libraries/validation/`: CI3-inspired form, map, and struct validator (`Rule`/`SetRules`, `ValidateStruct`, custom rules)
- `system/libraries/pagination/`: Pagination metadata & HTML/HTMX link renderer (`New`, `Result.Links`)
- `system/libraries/session/`: HMAC-SHA256 signed + AES-256-GCM encrypted cookie sessions & flash messages
- `system/libraries/upload/`: Secure file upload with MIME validation & image processing
- `system/helpers/`: URL helpers, template funcs, debug helpers

### Project Generator (`cmd/goigniter/`)

`goigniter new <name>` scaffolds a complete application from embedded templates (`cmd/goigniter/templates/`) using `system/core`, `system/libraries/database`, `system/libraries/session`, and HTMX.

### Application Patterns (Starter & Generated Apps)

- **Controllers** (`application/controllers/`): Embed `core.Controller` and register with `core.Register(...)`. `AutoRoute` maps `/:controller/:method` and `/:controller/:method/:id` via reflection, with optional `Routes()`, `AllowedMethods()`, and `MiddlewareFor()`.
- **Models** (`application/models/`): Plain Go structs with `db` / `json` tags and query functions using `*database.DB` (`db.Table("...")`), following CodeIgniter 3 conventions.
- **Views** (`application/views/`): Go `html/template` files rendered via `c.View(...)` with hot reload in development.
- **Database** (`application/config/database.go`): Uses `database.Open(driver, dsn)` (`sqlite` or `mysql`) and `database.SetDefault(db)`.

## Roadmap

See [docs/roadmap-v1.md](./docs/roadmap-v1.md) for the active milestone plan toward `v1.0.0`.
