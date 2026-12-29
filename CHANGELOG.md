# Changelog

All notable changes to **GoIgniter** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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

[0.5.0]: https://github.com/semutdev/goigniter/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/semutdev/goigniter/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/semutdev/goigniter/compare/v0.2.0...v0.3.1
[0.2.0]: https://github.com/semutdev/goigniter/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/semutdev/goigniter/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/semutdev/goigniter/releases/tag/v0.1.0
