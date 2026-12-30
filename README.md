# GoIgniter

<p align="center">
  <img src="logo.png" alt="GoIgniter Logo" width="200">
</p>

<p align="center">
  <strong>A lightweight Go web framework inspired by CodeIgniter, built on net/http stdlib.</strong><br>
  <a href="https://github.com/semutdev/goigniter/releases/tag/v0.6.0"><img src="https://img.shields.io/badge/version-v0.6.0-00ADD8" alt="Version v0.6.0"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/go-1.24%2B-00ADD8" alt="Go 1.24+"></a>
</p>

> **Under Development** - This framework is still in active development. API may change without notice. Not recommended for production use yet.

## Features

- Zero external HTTP dependencies (net/http stdlib)
- CodeIgniter-inspired routing & controllers
- **CI3-style Query Builder** (no ORM by design — SQLite, MySQL & PostgreSQL out of the box)
- **Database Migrations** (`up`, `rollback`, `reset`, `status` via CLI or Go/`embed.FS`)
- **Form & Request Validation** (form, query, and JSON struct validation)
- **Pagination library** with Query Builder & HTML/HTMX link integration
- **Central Config & `.env` loader** (zero external dependencies)
- **Production ready:** Graceful shutdown (`SIGINT`/`SIGTERM`), centralized `HTTPError` handler (JSON/HTML negotiation), and structured `slog` logging (`text`/`json`)
- **Email & Cache libraries:** Pure-Go SMTP + mock mailer, and thread-safe Memory & File caches
- Built-in middleware (logger, structured logger, recovery, CORS, rate limit, auth)
- **Security features:** CSRF protection, Security headers, Encrypted sessions
- Template engine with hot reload
- Session management (cookie-based, HMAC signed + AES encrypted)
- Auto-routing support
- **CLI tooling** - `goigniter new`, `make:controller`, `make:model`, `make:migration`, `migrate`
- Secure file upload with MIME validation

---

## Create New Project

All you need is [Go](https://go.dev/dl/) 1.24+. No C compiler, no database server: SQLite is built in. Works the same on Windows, macOS and Linux.

```bash
go install github.com/semutdev/goigniter/cmd/goigniter@latest
goigniter new myapp
cd myapp
go run .
```

Open http://localhost:8080 and log in as `admin@admin.com`. The admin password is printed in the console on the first run (or set `ADMIN_PASSWORD` in `.env` before starting). Tables are created automatically.

Without installing the CLI:

```bash
go run github.com/semutdev/goigniter/cmd/goigniter@latest new myapp
```

### Options

| Flag | Description | Default |
|------|-------------|---------|
| `--module` | Go module path | (project name) |
| `--db` | Database type (sqlite/mysql/postgres) | sqlite |
| `--db-host` | Database host | 127.0.0.1 |
| `--db-port` | Database port | 3306 (mysql), 5432 (postgres) |
| `--db-user` | Database user | root (mysql), postgres (postgres) |
| `--db-pass` | Database password | (empty) |
| `--db-name` | Database name | (project name) |
| `--skip-tidy` | Don't run `go mod tidy` | false |

```bash
goigniter new myapp --db=mysql --db-user=root --db-pass=password --db-name=myapp
goigniter new myapp --db=postgres --db-user=postgres --db-pass=password --db-name=myapp
```

### Generated Project Includes

- **Login System** - Session-based authentication
- **Admin Dashboard** - Stats, user management (CRUD), settings
- **HTMX + Minimal CSS** - Modern UI without page reloads
- **SQLite/MySQL** - Choose your database

The old `curl ... setup.sh | bash` one-liner still works; it now runs this CLI.

---

## Manual Quick Start

If you prefer to build manually without the setup script:

```go
package main

import (
    "goigniter/system/core"
    "goigniter/system/middleware"
)

func main() {
    app := core.New()

    app.Use(middleware.Logger())
    app.Use(middleware.Recovery())

    app.GET("/", func(c *core.Context) error {
        return c.JSON(200, core.Map{"message": "Hello GoIgniter!"})
    })

    app.Run(":8080")
}
```

---

## Examples

| Example | Description | Run |
|---------|-------------|-----|
| `examples/simple` | Basic routing & JSON response | `go run examples/simple/main.go` |
| `examples/autoroute` | Controller auto-routing | `go run examples/autoroute/main.go` |
| `examples/views` | Template rendering | `cd examples/views && go run main.go` |
| `examples/database` | Query builder (SQLite) | `go run examples/database/main.go` |
| `examples/full-crud` | Full CRUD with database (Query Builder) | `cd examples/full-crud && go run main.go` |

## Documentation

- [Documentation Site](https://goigniter.semut.dev) - Bilingual guide (EN & ID)
- [Examples](./examples/) - Usage patterns
- [Security Guide](./docs/security.md) - Security best practices
- [Changelog](./CHANGELOG.md) - Release history (`v0.6.0`)
- [v1.0.0 Roadmap](./docs/roadmap-v1.md) - Milestone & issue plan

## Project Structure

```
goigniter/
├── system/
│   ├── core/           # Core framework (router, context, controller)
│   ├── middleware/     # Built-in middleware
│   ├── libraries/      # Session, database query builder
│   └── helpers/        # URL helpers, template funcs
├── cmd/goigniter/      # CLI: `goigniter new` (templates/ holds the generated files)
├── examples/           # Usage examples
├── starter/            # Minimal starter template
└── setup/setup.sh      # Legacy curl installer, runs the CLI
```

## License

MIT