# Contributing to GoIgniter

Thank you for your interest in contributing to **GoIgniter**! This guide covers our design principles, repository layout, test suite, and pull request workflow.

---

## Core Design Principles

1. **Stdlib First (`net/http`)**: GoIgniter's HTTP layer is built directly on Go's standard `net/http` with zero external HTTP router/framework dependencies.
2. **Human & AI Readable (No ORM by Design)**: GoIgniter intentionally pairs conventional MVC layout with a fluent SQL Query Builder (`system/libraries/database`), plain Go structs, raw SQL (`db.Query` / `db.Exec`), and direct `*sql.DB` access (`db.Conn()`) rather than a magic ORM.
3. **Zero CGO Required**: SQLite (`modernc.org/sqlite`), MySQL (`go-sql-driver/mysql`), and PostgreSQL (`lib/pq`) work out of the box without a C compiler on Linux, macOS, and Windows.
4. **Semantic Versioning (`v1.x`)**: Starting with `v1.0.0`, exported signatures across `system/` follow Semantic Versioning — avoid breaking changes to public APIs in `v1.x`.

---

## Prerequisites

- **Go 1.24+** ([download](https://go.dev/dl/))
- **Node.js 20+** *(optional, only required when editing the Astro Starlight documentation website in `guide/`)*

---

## Repository Structure

```
goigniter/
├── system/
│   ├── core/               # Application, Config/.env, Router, Context, Controller, HTTPError, Shutdown
│   ├── middleware/         # Logger, StructuredLogger, Recovery, CORS, CSRF, RateLimit, SecurityHeaders, Auth
│   ├── libraries/
│   │   ├── database/       # Fluent SQL Query Builder, pagination helper, SQLite/MySQL/PostgreSQL drivers
│   │   ├── migration/      # Tracked SQL & Go database schema migrations
│   │   ├── validation/     # Form, query, and struct validator
│   │   ├── pagination/     # Pagination metadata & HTML/HTMX link builder
│   │   ├── session/        # HMAC-SHA256 signed + AES-256-GCM encrypted cookie sessions
│   │   ├── upload/         # MIME-validated file uploads & pure-Go image processing
│   │   ├── cache/          # Thread-safe Memory & File cache stores
│   │   ├── email/          # Pure-Go SMTPMailer & test MemoryMailer
│   │   └── log/            # Structured slog-based application logger
│   └── helpers/            # URL, HTML template functions, and debug helpers
├── cmd/goigniter/          # CLI binary (`new`, `make:*`, `migrate*`) + embedded scaffold templates
├── skills/ci3-to-goigniter/# Agentic CodeIgniter 3 -> GoIgniter migration toolkit
├── starter/                # Minimal standalone starter project
├── examples/               # Runnable example applications
└── guide/                  # Bilingual (EN & ID) Astro Starlight documentation site
```

---

## Running Tests & Verification

Before opening a pull request, run the verification checks from the repository root:

```bash
# Static analysis
go vet ./...

# Full unit & integration test suite
go test -count=1 ./system/... ./skills/... ./cmd/...

# With race detector (when CGO/gcc is available; also runs automatically in GitHub Actions CI)
go test -race ./system/... ./skills/... ./cmd/...

# Core & Query Builder benchmarks
go test -bench=. -benchmem ./system/core ./system/libraries/database

# Verify examples compile
go build ./examples/simple ./examples/autoroute ./examples/views ./examples/database
(cd examples/full-crud && go vet ./... && go build .)
```

### Documentation Website (`guide/`)

Whenever you add or modify a public API, update both the English (`guide/src/content/docs/en/`) and Indonesian (`guide/src/content/docs/id/`) guides, then verify the static site build:

```bash
cd guide
npm install
npm run build
```

---

## Pull Request Guidelines

1. **Keep PRs focused**: One feature, bug fix, or documentation improvement per pull request.
2. **Add tests**: Every bug fix or new feature in `system/` or `cmd/goigniter/` must include unit tests covering happy paths and edge/error cases.
3. **Security mindset**: Validate SQL identifiers (`validateIdentifier` / `ErrInvalidIdentifier`), escape HTML output, use constant-time comparisons for secrets/tokens, and never expose internal error details when `app.IsDebug()` is `false`.
4. **Update `CHANGELOG.md`**: Summarize user-visible additions, fixes, or security improvements under `[Unreleased]` following [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## Reporting Security Issues

Please review [docs/security.md](./docs/security.md) and report security vulnerabilities privately via GitHub Security Advisories rather than opening a public issue.
