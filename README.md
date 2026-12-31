# GoIgniter

<p align="center">
  <img src="logo.png" alt="GoIgniter Logo" width="200">
</p>

<p align="center">
  <strong>An AI-friendly, human-readable MVC web framework for Go — built on net/http stdlib, compiled to a single binary.</strong><br>
  <a href="https://github.com/semutdev/goigniter/releases/tag/v1.0.0"><img src="https://img.shields.io/badge/version-v1.0.0-00ADD8" alt="Version v1.0.0"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/go-1.24%2B-00ADD8" alt="Go 1.24+"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-00ADD8" alt="MIT License"></a>
</p>

## Why GoIgniter?

- **Built for Humans & AI** — Predictable MVC structure (`controllers`, `models`, `views`, `migrations`) and explicit Go types give AI coding agents strict guardrails against hallucination, while keeping every line clean and transparent when you code by hand.
- **No Magic ORM** — Uses a fluent, method-chaining SQL Query Builder paired with plain Go structs and raw SQL / `*sql.DB` access whenever you need it.
- **Single-Binary Performance** — Zero external HTTP dependencies (`net/http` stdlib) and pure-Go **SQLite**, **MySQL**, and **PostgreSQL** drivers (`CGO_ENABLED=0`). Compile once, deploy anywhere with minimal memory.

## Features

- **Zero external HTTP dependencies** — built directly on Go's `net/http` stdlib with a custom radix-tree router & `sync.Pool` context
- **Conventional MVC & AutoRoute** — explicit routing, route groups, and reflection-based controller auto-routing
- **Fluent SQL Query Builder** — no ORM by design; pure-Go **SQLite**, **MySQL**, and **PostgreSQL** (`$1, $2` rebinding & `RETURNING id`) out of the box with zero CGO
- **Database Migrations** — tracked schema migrations (`up`, `rollback`, `reset`, `status`) via CLI, SQL files, `embed.FS`, or Go callbacks
- **Request & Struct Validation** — HTML form, query, and JSON struct validation (`required`, `email`, `min_length`, custom rules, `BindAndValidate`)
- **Pagination Library** — Query Builder `Paginate` integration with JSON metadata and XSS-safe HTML/HTMX links
- **Central Config & `.env` Loader** — zero-dependency `.env` parser and typed config accessors
- **Production Runtime** — graceful `SIGINT`/`SIGTERM` shutdown (`RunGraceful`), centralized `HTTPError` handler (JSON/HTML content negotiation), and structured `slog` logging (`text`/`json`)
- **Email & Cache Libraries** — pure-Go `SMTPMailer` + test `MemoryMailer`, and thread-safe `MemoryStore` & `FileStore` caches
- **Built-in Middleware & Security** — CSRF protection, Security Headers, HMAC-SHA256 + AES-256-GCM encrypted cookie sessions, CORS, Rate Limiting, Recovery, and Auth
- **Template Engine & Secure Uploads** — `html/template` with hot reload & built-in URL/formatting helpers, plus MIME-validated file uploads and pure-Go image processing
- **CLI Tooling** — `goigniter new`, `make:controller`, `make:model`, `make:migration`, and `migrate`

---

## Create a New Project

All you need is [Go](https://go.dev/dl/) 1.24+. No C compiler, no database server: pure-Go SQLite is built in. Works identically on Linux, macOS, and Windows.

```bash
go install github.com/semutdev/goigniter/cmd/goigniter@latest
goigniter new myapp
cd myapp
go run .
```

Open http://localhost:8080 and log in as `admin@admin.com`. The initial admin password is generated and printed in the console on the first run (or set `ADMIN_PASSWORD` in `.env` before starting). Database migrations run automatically on startup.

Without installing the CLI binary globally:

```bash
go run github.com/semutdev/goigniter/cmd/goigniter@latest new myapp
```

### CLI Options (`goigniter new`)

| Flag | Description | Default |
|------|-------------|---------|
| `--module` | Go module path | `(project name)` |
| `--db` | Database driver (`sqlite`, `mysql`, `postgres`) | `sqlite` |
| `--db-host` | Database host | `127.0.0.1` |
| `--db-port` | Database port | `3306` (mysql), `5432` (postgres) |
| `--db-user` | Database user | `root` (mysql), `postgres` (postgres) |
| `--db-pass` | Database password | `(empty)` |
| `--db-name` | Database name | `(project name)` |
| `--skip-tidy` | Skip running `go mod tidy` | `false` |

```bash
goigniter new myapp --db=mysql --db-user=root --db-pass=password --db-name=myapp
goigniter new myapp --db=postgres --db-user=postgres --db-pass=password --db-name=myapp
```

### Code Generators & Migrations

Inside an existing project:

```bash
goigniter make:controller Product
goigniter make:model Product
goigniter make:migration create_products_table

goigniter migrate
goigniter migrate:status
goigniter migrate:rollback
```

### Generated Project Includes

- **Authentication** — Encrypted session login/logout & CSRF protection
- **Admin Dashboard** — Overview stats, user CRUD with validation & pagination, settings
- **Tracked SQL Migrations** — `database/migrations/` + automatic startup runner
- **HTMX + Minimal CSS** — Fast interactive UI without heavy frontend build steps
- **SQLite / MySQL / PostgreSQL** — Switchable via `.env`

---

## Manual Quick Start

To embed GoIgniter directly in your own Go module:

```go
package main

import (
	"log"

	"github.com/semutdev/goigniter/system/core"
	"github.com/semutdev/goigniter/system/middleware"
)

func main() {
	app := core.New()

	app.Use(middleware.Logger())
	app.Use(middleware.Recovery())

	app.GET("/", func(c *core.Context) error {
		return c.JSON(200, core.Map{"message": "Hello GoIgniter!"})
	})

	if err := app.RunGraceful(":8080"); err != nil {
		log.Fatal(err)
	}
}
```

---

## Examples

| Example | Description | Run |
|---------|-------------|-----|
| `examples/simple` | Routing, groups, sessions & JSON/HTML responses | `go run ./examples/simple` |
| `examples/autoroute` | Reflection-based controller `AutoRoute` & `Routes()` | `go run ./examples/autoroute` |
| `examples/views` | `html/template` rendering, helpers & flash messages | `cd examples/views && go run .` |
| `examples/database` | Fluent SQL Query Builder (SQLite/MySQL) | `go run ./examples/database` |
| `examples/full-crud` | Complete MVC CRUD application | `cd examples/full-crud && go run .` |

## Documentation

- [Documentation Site](https://goigniter.semut.dev) — Bilingual guide (English & Bahasa Indonesia)
- [Examples](./examples/) — Runnable usage patterns
- [Security Guide](./docs/security.md) — Security architecture & best practices
- [Changelog](./CHANGELOG.md) — Release history (`v1.0.0`)
- [Contributing](./CONTRIBUTING.md) — Development workflow & guidelines
- [Post-1.0 Roadmap (`v1.x`)](./docs/roadmap-v1.x.md) — Upcoming AI-native DX & framework roadmap
- [v1.0.0 Roadmap Archive](./docs/roadmap-v1.md) — Milestone history leading to `v1.0.0`

## Project Structure

```
goigniter/
├── system/
│   ├── core/           # Application, Config/.env, Radix Router, Context, Controller, HTTPError, Shutdown
│   ├── middleware/     # Logger, StructuredLogger, Recovery, CORS, CSRF, RateLimit, SecurityHeaders, Auth
│   ├── libraries/
│   │   ├── database/   # Fluent SQL Query Builder & SQLite/MySQL/PostgreSQL drivers
│   │   ├── migration/  # Versioned database schema migrations
│   │   ├── validation/ # Form, query & struct validator
│   │   ├── pagination/ # Pagination metadata & HTML/HTMX links
│   │   ├── session/    # Signed & AES-256-GCM encrypted cookie sessions
│   │   ├── upload/     # MIME-validated uploads & pure-Go image processing
│   │   ├── cache/      # Thread-safe Memory & File caches
│   │   ├── email/      # Pure-Go SMTPMailer & MemoryMailer
│   │   └── log/        # Structured slog logger
│   └── helpers/        # URL, HTML template & debug helpers
├── cmd/goigniter/      # CLI (`new`, `make:*`, `migrate*`) & project templates
├── skills/             # Agentic legacy MVC (CI3 -> GoIgniter) migration toolkit
├── examples/           # Runnable example apps
├── starter/            # Minimal standalone starter template
└── guide/              # Bilingual Astro Starlight documentation website
```

## License

MIT
