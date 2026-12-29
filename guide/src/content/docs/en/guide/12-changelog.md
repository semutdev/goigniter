---
title: Changelog & Releases
description: Version history and release notes for Goigniter.
sidebar:
  order: 12
  badge:
    text: v0.5.0
    variant: tip
---

Current version: **`v0.5.0`** · [GitHub Releases](https://github.com/semutdev/goigniter/releases) · [v1.0.0 Roadmap](https://github.com/semutdev/goigniter/blob/main/docs/roadmap-v1.md)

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
