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

GoIgniter is an AI-friendly, human-readable Go MVC web framework built on `net/http` stdlib with zero external HTTP dependencies and a built-in fluent SQL Query Builder (no ORM by design).

### Framework Layout (`system/`)

- `system/core/`: `Application` (including `RunGraceful`, `Shutdown`, `SetErrorHandler`, `HTTPError`), `Config` & `.env` loader (`config.go`), radix-tree router (`internal/radix/`), `Context` (including `BindForm`, `BindAndValidate`, `ValidateForm`, `StatusCode`), `Controller`, `Registry` (`AutoRoute`), `Version`
- `system/middleware/`: `Logger`, `StructuredLogger`, `Recovery`, `CORS`, `CSRF`, `RateLimit`, `SecurityHeaders`, `Auth`
- `system/libraries/database/`: Fluent SQL Query Builder (`DB`, `Builder`, `RawResult`, `Paginate`, `Like`, `WhereGroup`, `InsertBatch`, `UpdateBatch`), struct scanning via `db`/`json` tags, transactions, pure-Go SQLite (`modernc.org/sqlite`), MySQL (`go-sql-driver/mysql`), and PostgreSQL (`lib/pq` with `$1, $2` placeholder rebinding & `RETURNING id`) drivers
- `system/libraries/migration/`: Versioned database schema migrations (`Up`, `Rollback`, `RollbackSteps`, `Reset`, `Refresh`, `Status`) supporting SQL files, `embed.FS`, and programmatic Go callbacks
- `system/libraries/validation/`: Form, query, map, and struct validator (`Rule`/`SetRules`, `ValidateStruct`, custom rules)
- `system/libraries/pagination/`: Pagination metadata & HTML/HTMX link renderer (`New`, `Result.Links`)
- `system/libraries/log/`: Structured logger built on `log/slog` (`DEBUG`/`INFO`/`WARN`/`ERROR`, `text`/`json`, file output)
- `system/libraries/email/`: `Mailer` interface, pure-Go `SMTPMailer` (MIME attachments, HTML templates, header-injection protection), and `MemoryMailer` for tests
- `system/libraries/cache/`: `Store` interface with thread-safe `MemoryStore` and SHA-256 `FileStore`, TTL support, and generic `GetAs[T]` / `RememberAs[T]`
- `system/libraries/session/`: HMAC-SHA256 signed + AES-256-GCM encrypted cookie sessions & flash messages
- `system/libraries/upload/`: Secure file upload with MIME validation & image processing
- `system/helpers/`: URL helpers, template funcs, debug helpers

### CLI (`cmd/goigniter/`)

- `goigniter new <name>` scaffolds a complete application from embedded templates (`cmd/goigniter/templates/`) supporting `--db=sqlite|mysql|postgres`.
- `goigniter make:controller`, `goigniter make:model`, `goigniter make:migration` generate MVC & migration files.
- `goigniter migrate`, `migrate:rollback`, `migrate:reset`, `migrate:status` manage database schema migrations.

### Application Patterns (Starter & Generated Apps)

- **Controllers** (`application/controllers/`): Embed `core.Controller` and register with `core.Register(...)`. `AutoRoute` maps `/:controller/:method` and `/:controller/:method/:id` via reflection, with optional `Routes()`, `AllowedMethods()`, and `MiddlewareFor()`.
- **Models** (`application/models/`): Plain Go structs with `db` / `json` tags and explicit query functions using `*database.DB` (`db.Table("...")`).
- **Views** (`application/views/`): Go `html/template` files rendered via `c.View(...)` with hot reload in development.
- **Database** (`application/config/database.go`): Uses `database.Open(driver, dsn)` (`sqlite`, `mysql`, or `postgres`) and `database.SetDefault(db)`.

## Roadmap & Releases

See [docs/roadmap-v1.x.md](./docs/roadmap-v1.x.md), [docs/roadmap-v1.md](./docs/roadmap-v1.md), and [CHANGELOG.md](./CHANGELOG.md) for the framework roadmap and `v1.0.0` release history.
