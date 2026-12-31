# Changelog

All notable changes to **GoIgniter** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-12-31

### Added
- **Stable `v1.0.0` Public API Freeze**: finalized and audited all public packages across `system/core`, `system/middleware`, `system/libraries/*` (`database`, `migration`, `validation`, `pagination`, `session`, `upload`, `cache`, `email`, `log`), `system/helpers`, and `cmd/goigniter` under Semantic Versioning guarantees.
- **Complete `system/` Test & Benchmark Coverage**:
  - Unit tests for URL, template, and debug helpers (`system/helpers/helpers_test.go`), database driver registration (`system/libraries/database/drivers/drivers_test.go`), and CSRF cookie/HTML hardening (`system/middleware/csrf_hardening_test.go`) — eliminating `[no test files]` across all framework packages.
  - HTTP routing, `Context` pooling, and JSON response benchmarks (`system/core/benchmark_test.go`) plus SQLite/PostgreSQL Query Builder compilation & `:memory:` execution benchmarks (`system/libraries/database/benchmark_test.go`).
- **Contributor Guide** (`CONTRIBUTING.md`): documented core design principles (`net/http` stdlib, No ORM by design, zero CGO, SemVer `v1.x`), repository architecture, verification suite, and PR guidelines.

### Changed
- **Documentation & Examples Synchronized for `v1.0.0`**:
  - Rewrote **Templates**, **Helpers & Security**, **File Upload**, **Middleware**, and **Agentic Migration** bilingual guides (`guide/` EN & ID) so every import path and code snippet matches the real `v1.0.0` APIs.
  - Updated `starter/` to support SQLite (default), MySQL, and PostgreSQL out of the box via `core.LoadConfig()`.
  - Updated `examples/autoroute` (`Routes()` + `RunGraceful`) and `examples/full-crud` (migrated from `godotenv` to built-in `core.LoadConfig()`).
  - Updated `README.md` for production `v1.0.0` release (removed pre-1.0 development warning banner).
- Replaced deprecated `strings.Title` usage in `system/helpers/template.go` (`title` template helper) with a UTF-8 title-casing implementation.

### Security
- **CSRF Middleware Hardening** (`system/middleware/csrf.go`): validated incoming `csrf_token` cookie format (strict hex length check preventing malformed or injected cookie values from being echoed), escaped HTML attributes in `CSRFFormField` / `CSRFMetaTag`, and switched token verification to `crypto/subtle.ConstantTimeCompare`.

### Fixed
- Protected lazy initialization and reads/writes of `baseURL` in `system/helpers/url.go` with `sync.RWMutex` (eliminating concurrent request race conditions) and added `helpers.Reset()`.
- Fixed `Application.Static(prefix, root)` in `system/core/application.go` to serve `GET` and `HEAD` requests via `http.StripPrefix` without mutating `c.Request.URL.Path`, and fixed `printBanner` URL formatting when binding to an explicit host (`127.0.0.1:8080`).

## [0.7.0] - 2026-12-30

### Added
- **Graceful Shutdown** (`system/core/shutdown.go`): `Application.Shutdown(ctx)`, `Application.RunGraceful(addr, timeout...)`, and `Application.RunServerGraceful(...)` for draining in-flight HTTP requests on `SIGINT`/`SIGTERM` (enabled by default in `goigniter new` and `starter/`).
- **Centralized Error Handler & `HTTPError`** (`system/core/errors.go`, `system/core/context.go`): `core.NewHTTPError`, `core.WrapHTTPError`, `HTTPError.WithDetails`, `Application.SetErrorHandler`, `Context.StatusCode`, `Context.Written`, `Context.WantsJSON`, automatic JSON/HTML/text content negotiation, automatic `422 Unprocessable Entity` formatting for `validation.Errors`, and safe `5xx` internal detail hiding in production.
- **Structured Logging Library** (`system/libraries/log`, `system/middleware/logger.go`): `log/slog`-backed structured logger (`DEBUG`, `INFO`, `WARN`, `ERROR`, `text` and `json` formats, `NewFromAppConfig`, `NewFile`, dynamic `SetLevel`, child `.With(...)`) and `middleware.StructuredLogger`.
- **Email Library (SMTP & Memory)** (`system/libraries/email`): `Mailer` interface, pure-Go `SMTPMailer` (STARTTLS & port 465 implicit TLS, `NewSMTPFromConfig`, `CC`/`BCC`, Go `html/template` rendering via `SetHTMLTemplate`, file & byte attachments, `ErrHeaderInjection` guard), and thread-safe `MemoryMailer` for unit testing.
- **Cache Library (Memory & File)** (`system/libraries/cache`): `Store` interface (`Get`, `Set`, `Delete`, `Has`, `Flush`, `Remember`), `MemoryStore` with TTL janitor, `FileStore` with atomic writes and SHA-256 key hashing, and generic `cache.GetAs[T]` / `cache.RememberAs[T]`.
- **Bilingual Production Guides** (`guide/` EN & ID): added dedicated guides for **Error Handling & Shutdown**, **Structured Logging**, **Caching**, and **Email (SMTP)**.

## [0.6.0] - 2026-12-30

### Added
- **PostgreSQL Driver & Dialect Rebinding** (`system/libraries/database/drivers/postgres.go`, `system/libraries/database/rebind.go`): pure-Go PostgreSQL support (`postgres` / `postgresql`, zero CGO), automatic `?` to `$1, $2, ...` parameter rebinding (ignoring quoted literals and identifiers), `RETURNING id` support in `InsertGetId`, `DB.Rebind(query)` helper, and automatic PostgreSQL DSN construction in `core.Config.DBDSN()`.
- **Database Migration System** (`system/libraries/migration`): versioned schema tracking (`migrations` table across SQLite, MySQL, and PostgreSQL) with batch numbers and transactional execution (`Up`, `Rollback`/`Down`, `RollbackSteps`, `Reset`, `Refresh`, `Status`). Supports single-file `-- +goigniter Up` / `-- +goigniter Down` SQL migrations, paired `.up.sql` / `.down.sql` files, `embed.FS` (`LoadFS`), and programmatic Go callbacks.
- **Expanded `goigniter` CLI** (`cmd/goigniter`):
  - `goigniter new <name> --db=sqlite|mysql|postgres`
  - `goigniter make:controller <name>` (supports nested prefixes such as `admin/orders`)
  - `goigniter make:model <name>` (generates CI3-style struct + Query Builder & Pagination helpers)
  - `goigniter make:migration <name>` (generates timestamped dialect-aware SQL migrations)
  - `goigniter migrate`, `goigniter migrate:rollback` (`--steps=N`), `goigniter migrate:reset`, and `goigniter migrate:status`
- **Bilingual Documentation Guides** (`guide/` EN & ID): added dedicated guides for **Configuration & `.env`**, **Validation**, **Pagination**, **CLI Tooling**, and **Migrations**, and updated **Database**, **Installation**, and **Intro** guides for `v0.6.0`.

### Changed
- Projects generated by `goigniter new` now manage database schemas via `./database/migrations/0001_create_initial_tables.sql` and `migration.New(db)` on startup instead of inline `CREATE TABLE` strings in Go code.

## [0.5.0] - 2026-12-29

### Added
- **Central Config & `.env` Loader** (`system/core/config.go`): zero-dependency `.env` parser (`LoadConfig`, `LoadEnv`, `OverloadEnv`, `ParseEnv`), typed accessors (`String`, `Int`, `Int64`, `Float64`, `Bool`, `Duration`, `Strings`), and standardized `APP_ENV` helpers (`development`, `production`, `test`) integrated into `core.Application`.
- **Form & Request Validation Library** (`system/libraries/validation`): CodeIgniter 3-inspired validator supporting form/query maps, `validate:"..."` struct tags, custom callbacks/rules, custom error messages, and both colon (`min_length:6`) and CI3 bracket (`min_length[6]`) rule syntax.
- **Context Binding & Validation Helpers** (`system/core/validation.go`): `Context.BindForm`, `Context.BindAndValidate`, and `Context.ValidateForm`.
- **Pagination Library & Query Builder Integration** (`system/libraries/pagination`, `system/libraries/database/paginate.go`): `pagination.New`, JSON metadata, XSS-safe HTML/HTMX link rendering (`Result.Links()` / `CreateLinks()`), `Builder.Paginate`, and generic `database.PaginateAll[T]`.
- **Query Builder CI3 Parity Methods** (`system/libraries/database`):
  - `Like`, `OrLike`, `NotLike`, `OrNotLike` with wildcard side control (`both`, `before`, `after`, `none`)
  - `WhereBetween`, `OrWhereBetween`, `WhereNotBetween`, `OrWhereNotBetween`
  - `WhereGroup`, `OrWhereGroup` (parenthesized nested condition groups, equivalent to CI3 `group_start()` / `group_end()`)
  - `OrWhereIn`, `OrWhereNotIn`
  - `InsertBatch` and `UpdateBatch` (single-statement batch writes via `VALUES` and `CASE`)
  - `Increment` and `Decrement` atomic counter updates
  - `Distinct()` and `Exists()`
  - Type-safe generic query helpers `database.GetAll[T]` and `database.FirstOf[T]`
- **GitHub Actions CI** (`.github/workflows/ci.yml`): automated matrix testing on Linux & Windows (`go vet`, `go test -race`, `examples/*` builds, and `starter/` verification).
- **Roadmap & Changelog Docs**: added `docs/roadmap-v1.md`, `CHANGELOG.md`, and bilingual version info + changelog pages on the documentation website (`guide/`).

### Changed
- **No ORM by Design in Project Generator**: `goigniter new` (`cmd/goigniter/templates/`) now generates projects using GoIgniter's built-in Query Builder (`system/libraries/database`), `core.LoadConfig()`, `validation`, and `pagination` — removing external dependencies on `gorm.io/*`, `github.com/glebarez/sqlite`, and `github.com/joho/godotenv`.
- Updated `starter/`, `CLAUDE.md`, `README.md`, and bilingual documentation (`guide/` EN & ID) to consistently reflect `net/http` stdlib + CI3-style Query Builder.

### Fixed
- Protected `DB.lastError` and `defaultDB` with mutexes so concurrent requests sharing a `*database.DB` handle do not race.
- Fixed `Builder.First()` producing invalid `OFFSET n LIMIT 1` SQL when `Offset()` was used without `Limit()`, and fixed `Offset()`-only `SELECT` queries.
- Fixed `Builder.Count()` when `GroupBy()` or `Distinct()` is present by wrapping the grouped query in a count subquery.
- Fixed `WhereIn` and `WhereNotIn` with empty slices (`1 = 0` / `1 = 1`) and added reflection support for custom slice types.
- Fixed `InsertStruct`, `InsertStructGetId`, and `UpdateStruct` to traverse embedded anonymous structs, support `db:"...,omitempty"`, and skip zero/primary-key `id` columns.
- Fixed `Context.Bind` handling of `Content-Type` headers with parameters (e.g. `application/json; charset=utf-8`) and form payloads.

## [0.4.0] - 2026-10-25

### Added
- **Go CLI Binary (`goigniter`)** (`cmd/goigniter`): `goigniter new <name>` cross-platform project generator with embedded templates (LF-normalized), `--db=sqlite|mysql` flags, random first-run admin password, and end-to-end HTTP smoke tests.
- **Bilingual Documentation Site** (`guide/`): Astro Starlight documentation in English and Bahasa Indonesia with root path redirects.

### Security
- Hardened SQL Query Builder identifier, operator, and `ORDER BY` direction validation (`ErrInvalidIdentifier`, `ErrInvalidOperator`, `ErrInvalidDirection`) and blocked `UPDATE`/`DELETE` without a `WHERE` clause (`ErrNoWhere`).
- Enforced POST-only defaults on mutating `AutoRoute` controller methods (`Store`, `Save`, `Insert`, `Update`, `Delete`, `Destroy`, `Remove`).
- Trusted `X-Forwarded-For` and `X-Real-IP` in `Context.IP()` only when the peer matches `Application.SetTrustedProxies`.
- Hardened session encryption/MAC verification, request body size limits (`DefaultBodyLimit`), upload filename/MIME checks, and hid internal error messages unless `Application.SetDebug(true)` is enabled.

## [0.3.1] - 2026-10-08

### Added
- **`ci3-to-goigniter` Agentic Migration Skill** (`skills/ci3-to-goigniter`): cross-agent migration workflow with zero-token helper scripts (`inspect`, `sql2struct`, `view2gotpl`) and comprehensive CI3-to-GoIgniter API mapping cheatsheet.
- Enhanced `AutoRoute` with `index` route aliases, `snake_case` URL mapping, and `*core.Context` controller action support.
- Global template parsing and cross-file partial includes in `TemplateEngine`.
- Security middleware & session cryptography: CSRF protection, security headers, HMAC-SHA256 + AES-256-GCM cookie sessions, and upload blocklists.
- `PATCH`, `OPTIONS`, and `HEAD` methods on `core.Group`, plus embedded struct scanning in `database`.
- Shell setup wizard (`setup/setup.sh`).

## [0.2.0] - 2026-03-26

### Added
- File upload library with MIME sniffing and pure-Go image processing (`resize`, `crop`, `fit`, `fill`, `rotate`, `thumbnail`) in `system/libraries/upload`.
- Startup ASCII banner and `core.Version` single source of truth (`system/core/version.go`, `banner.go`).
- Debug helpers (`system/helpers/debug.go`) and HTMX user CRUD module in `examples/full-crud`.

### Fixed
- Fixed duplicate `WriteHeader` calls across multi-view rendering and primitive type scanning in `database`.

## [0.1.1] - 2026-01-15

### Fixed
- Fixed default controller redirect URL and starter welcome page setup.

## [0.1.0] - 2026-01-15

### Added
- Initial release of GoIgniter on Go `net/http` stdlib: `Application`, custom radix-tree router, reflection-based `AutoRoute`, `Context` pool, `TemplateEngine` with hot reload, built-in middleware (`Logger`, `Recovery`, `CORS`, `RateLimit`, `Auth`), cookie sessions with flash messages, Query Builder with pure-Go SQLite and MySQL drivers, `starter/`, and `examples/`.

[1.0.0]: https://github.com/semutdev/goigniter/compare/v0.7.0...v1.0.0
[0.7.0]: https://github.com/semutdev/goigniter/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/semutdev/goigniter/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/semutdev/goigniter/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/semutdev/goigniter/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/semutdev/goigniter/compare/v0.2.0...v0.3.1
[0.2.0]: https://github.com/semutdev/goigniter/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/semutdev/goigniter/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/semutdev/goigniter/releases/tag/v0.1.0
