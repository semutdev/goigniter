---
title: Changelog & Releases
description: Version history and release notes for Goigniter.
sidebar:
  order: 12
  badge:
    text: v1.0.0
    variant: tip
---

Current version: **`v1.0.0`** · [GitHub Releases](https://github.com/semutdev/goigniter/releases) · [v1.0.0 Roadmap](https://github.com/semutdev/goigniter/blob/main/docs/roadmap-v1.md)

---

## v1.0.0 — 2026-12-31

### Added
- **Stable `v1.0.0` Public API Freeze**: finalized and audited all public packages across `system/core`, `system/middleware`, `system/libraries/*` (`database`, `migration`, `validation`, `pagination`, `session`, `upload`, `cache`, `email`, `log`), `system/helpers`, and `cmd/goigniter` under Semantic Versioning guarantees.
- **Full `system/` Unit Test & Benchmark Coverage**: added unit tests for `system/helpers`, `system/libraries/database/drivers`, and `system/middleware` CSRF hardening, plus core router/context pool and Query Builder benchmarks.
- **Contributor Guide** (`CONTRIBUTING.md`): documented core design principles (`net/http` stdlib, No ORM by design, zero CGO, SemVer `v1.x`), repository layout, and verification checks.

### Changed
- **Complete Guide & Example Sync**: updated **Templates**, **Helpers & Security**, **File Upload**, **Middleware**, and **Agentic Migration** guides (EN & ID), `starter/` (SQLite/MySQL/PostgreSQL via `core.LoadConfig`), `examples/autoroute`, `examples/full-crud`, and `README.md` for `v1.0.0`.
- Replaced deprecated `strings.Title` in `system/helpers/template.go` with a UTF-8 title-casing helper.

### Security & Fixes
- Hardened CSRF middleware (`system/middleware/csrf.go`) with strict hex length validation on incoming `csrf_token` cookies, HTML attribute escaping in `CSRFFormField`/`CSRFMetaTag`, and `crypto/subtle.ConstantTimeCompare`.
- Protected `helpers.BaseURL()` / `helpers.Init()` with `sync.RWMutex` and added `helpers.Reset()`.
- Updated `app.Static(prefix, root)` to use `http.StripPrefix` without mutating `c.Request.URL.Path` and added `HEAD` support.

---

## v0.7.0 — 2026-12-30

### Added
- **Graceful Shutdown** (`system/core/shutdown.go`): `app.Shutdown(ctx)`, `app.RunGraceful(addr, timeout...)`, and `app.RunServerGraceful(...)` for draining in-flight HTTP requests on `SIGINT`/`SIGTERM` (enabled by default in `goigniter new` and `starter/`).
- **Centralized Error Handler & `HTTPError`** (`system/core/errors.go`, `context.go`): `core.NewHTTPError`, `core.WrapHTTPError`, `HTTPError.WithDetails`, `app.SetErrorHandler`, `c.StatusCode()`, `c.Written()`, `c.WantsJSON()`, automatic JSON/HTML/text content negotiation, automatic `422` formatting for `validation.Errors`, and `5xx` internal detail hiding in production.
- **Structured Logging** (`system/libraries/log`, `middleware.StructuredLogger`): `log/slog`-backed structured logger (`DEBUG`, `INFO`, `WARN`, `ERROR`, `text` and `json` output, `NewFromAppConfig`, `NewFile`, dynamic `SetLevel`, child `.With(...)`).
- **Email Library (SMTP & Memory)** (`system/libraries/email`): `Mailer` interface, pure-Go `SMTPMailer` (STARTTLS & port 465 implicit TLS, `NewSMTPFromConfig`, `CC`/`BCC`, `SetHTMLTemplate`, attachments, header-injection guard), and `MemoryMailer` for tests.
- **Cache Library (Memory & File)** (`system/libraries/cache`): `Store` interface (`Get`, `Set`, `Delete`, `Has`, `Flush`, `Remember`), `MemoryStore` with TTL janitor, `FileStore` with atomic writes and SHA-256 hashed filenames, and generic `cache.GetAs[T]` / `cache.RememberAs[T]`.
- **New Bilingual Guides**: added [Error Handling & Shutdown](/en/guide/error-handling), [Structured Logging](/en/guide/logging), [Caching](/en/guide/caching), and [Email (SMTP)](/en/guide/email).

---

## v0.6.0 — 2026-12-30

### Added
- **PostgreSQL Driver & Dialect Rebinding** (`system/libraries/database/drivers/postgres.go`, `rebind.go`): pure-Go PostgreSQL driver (`postgres` / `postgresql`, zero CGO), automatic `?` → `$1, $2, ...` parameter rebinding, `RETURNING id` in `InsertGetId`, `DB.Rebind(query)`, and automatic PostgreSQL DSN construction in `core.Config.DBDSN()`.
- **Database Migration System** (`system/libraries/migration`): tracked `migrations` table across SQLite, MySQL, and PostgreSQL with batch numbers and transactional execution (`Up`, `Rollback`, `RollbackSteps`, `Reset`, `Refresh`, `Status`), supporting single-file `-- +goigniter Up` / `Down` SQL, paired `.up.sql` / `.down.sql` files, `embed.FS`, and programmatic Go callbacks.
- **Expanded `goigniter` CLI** (`cmd/goigniter`):
  - `goigniter new <name> --db=sqlite|mysql|postgres`
  - `goigniter make:controller <name>` (including nested prefixes like `admin/orders`)
  - `goigniter make:model <name>`
  - `goigniter make:migration <name>`
  - `goigniter migrate`, `migrate:rollback` (`--steps=N`), `migrate:reset`, and `migrate:status`
- **New Bilingual Guides**: added [Configuration & `.env`](/en/guide/configuration), [CLI Tooling](/en/guide/cli), [Validation](/en/guide/validation), [Pagination](/en/guide/pagination), and [Migrations](/en/guide/migrations).

### Changed
- Projects generated by `goigniter new` now store schema definitions in `database/migrations/0001_create_initial_tables.sql` and run `migration.New(db).Up()` on startup.

---

## v0.5.0 — 2026-12-29

### Added
- **Central Config & `.env` Loader** (`system/core/config.go`): zero-dependency `.env` parser (`core.LoadConfig`, `core.LoadEnv`), typed accessors (`String`, `Int`, `Int64`, `Float64`, `Bool`, `Duration`, `Strings`), and standardized `APP_ENV` helpers (`development`, `production`, `test`).
- **Form & Request Validation** (`system/libraries/validation`): CodeIgniter 3-inspired validator for forms, maps, and `validate:"..."` struct tags, supporting both colon (`min_length:6`) and CI3 bracket (`min_length[6]`) rule syntax, custom callbacks, and `Context.BindAndValidate` / `Context.ValidateForm`.
- **Pagination Library** (`system/libraries/pagination` & `Builder.Paginate`): pagination metadata for JSON APIs, XSS-safe HTML/HTMX link rendering (`Result.Links()`), and `database.PaginateAll[T]`.
- **Query Builder CI3 Parity**:
  - `Like`, `OrLike`, `NotLike`, `OrNotLike` (`both`, `before`, `after`, `none`)
  - `WhereBetween`, `OrWhereBetween`, `WhereNotBetween`, `OrWhereNotBetween`
  - `WhereGroup`, `OrWhereGroup` (parenthesized condition groups like CI3 `group_start()` / `group_end()`)
  - `OrWhereIn`, `OrWhereNotIn`
  - `InsertBatch` and `UpdateBatch`
  - `Increment` and `Decrement`
  - `Distinct()` and `Exists()`
  - Generic helpers `database.GetAll[T]` and `database.FirstOf[T]`
- **GitHub Actions CI**: automated Linux & Windows test matrix (`go vet`, `go test -race`, examples, and starter verification).

### Changed
- **No ORM by Design**: `goigniter new` templates now use GoIgniter's built-in Query Builder (`system/libraries/database`), `core.LoadConfig()`, `validation`, and `pagination` — removing external dependencies on GORM and `godotenv`.

### Fixed
- Thread-safe `DB.Error()` and `database.Default()` across concurrent requests.
- Fixed `Builder.First()` SQL ordering when combined with `Offset()`, and `Offset()`-only `SELECT` queries.
- Fixed `Builder.Count()` when `GroupBy()` or `Distinct()` is used.
- Fixed empty-slice `WhereIn` / `WhereNotIn` queries and embedded struct / `omitempty` handling in `InsertStruct` & `UpdateStruct`.

---

## v0.4.0 — 2026-10-25

### Added
- **Go CLI (`goigniter new`)**: cross-platform project generator (`cmd/goigniter`) with embedded templates, `--db=sqlite|mysql` flags, random first-run admin password, and end-to-end tests.
- **Bilingual Documentation**: English & Bahasa Indonesia documentation site (`guide/`).

### Security
- Query Builder identifier, operator, and sort-direction validation (`ErrInvalidIdentifier`, `ErrInvalidOperator`, `ErrInvalidDirection`) plus `ErrNoWhere` protection against accidental full-table `UPDATE`/`DELETE`.
- POST-only defaults on mutating `AutoRoute` actions (`Store`, `Save`, `Insert`, `Update`, `Delete`, `Destroy`, `Remove`).
- Trusted proxy checks in `Context.IP()`, request body size limits, upload hardening, and production error hiding.

---

## v0.3.1 — 2026-10-08

### Added
- **`ci3-to-goigniter` Migration Skill**: AI agent skill with deterministic helper scripts (`inspect`, `sql2struct`, `view2gotpl`) and API mapping cheatsheet.
- `AutoRoute` enhancements (`index` aliases, `snake_case` paths, `*core.Context` action handlers).
- Global template parsing and cross-file partial includes in `TemplateEngine`.
- CSRF protection, Security Headers middleware, and HMAC-SHA256 + AES-256-GCM encrypted cookie sessions.

---

## v0.2.0 — 2026-03-26

### Added
- Secure file upload and pure-Go image processing (`resize`, `crop`, `fit`, `fill`, `rotate`, `thumbnail`).
- Startup ASCII banner, `core.Version`, and debug helpers.

---

## v0.1.0 & v0.1.1 — 2026-01-15

### Added
- Initial release built on Go `net/http` stdlib: radix-tree router, reflection `AutoRoute`, `Context` pool, `TemplateEngine` with hot reload, middleware pipeline, cookie sessions with flash messages, and Query Builder with SQLite & MySQL drivers.
