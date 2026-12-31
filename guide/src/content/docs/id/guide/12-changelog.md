---
title: Changelog & Rilis
description: Riwayat versi dan catatan rilis Goigniter.
sidebar:
  order: 12
  badge:
    text: v1.0.0
    variant: tip
---

Versi saat ini: **`v1.0.0`** · [GitHub Releases](https://github.com/semutdev/goigniter/releases) · [Roadmap v1.0.0](https://github.com/semutdev/goigniter/blob/main/docs/roadmap-v1.md)

---

## v1.0.0 — 2026-12-31

### Ditambahkan
- **Pembekuan Public API Stabil `v1.0.0`**: mengunci dan mengaudit seluruh package publik di `system/core`, `system/middleware`, `system/libraries/*` (`database`, `migration`, `validation`, `pagination`, `session`, `upload`, `cache`, `email`, `log`), `system/helpers`, serta `cmd/goigniter` dengan jaminan Semantic Versioning.
- **Cakupan Unit Test & Benchmark Penuh di `system/`**: menambahkan unit test untuk `system/helpers`, `system/libraries/database/drivers`, dan penguatan CSRF di `system/middleware`, serta benchmark untuk radix router/context pool dan Query Builder.
- **Panduan Kontributor** (`CONTRIBUTING.md`): mendokumentasikan prinsip desain utama (`net/http` stdlib, Tanpa ORM secara desain, tanpa CGO, SemVer `v1.x`), struktur repositori, dan alur verifikasi.

### Diubah
- **Sinkronisasi Penuh Dokumentasi & Contoh**: memperbarui panduan **Templates**, **Helpers & Security**, **File Upload**, **Middleware**, dan **Agentic Migration** (EN & ID), `starter/` (dukungan SQLite/MySQL/PostgreSQL lewat `core.LoadConfig`), `examples/autoroute`, `examples/full-crud`, serta `README.md` untuk rilis `v1.0.0`.
- Mengganti `strings.Title` yang deprecated di `system/helpers/template.go` dengan implementasi title-case UTF-8.

### Keamanan & Perbaikan
- Penguatan middleware CSRF (`system/middleware/csrf.go`): validasi format hex ketat pada cookie `csrf_token`, HTML escaping di `CSRFFormField`/`CSRFMetaTag`, dan perbandingan token via `crypto/subtle.ConstantTimeCompare`.
- Proteksi konkurensi `sync.RWMutex` pada `helpers.BaseURL()` / `helpers.Init()` serta penambahan `helpers.Reset()`.
- Perbaikan `app.Static(prefix, root)` memakai `http.StripPrefix` tanpa memodifikasi `c.Request.URL.Path` dan menambahkan dukungan `HEAD`.

---

## v0.7.0 — 2026-12-30

### Ditambahkan
- **Graceful Shutdown** (`system/core/shutdown.go`): `app.Shutdown(ctx)`, `app.RunGraceful(addr, timeout...)`, dan `app.RunServerGraceful(...)` untuk menuntaskan request aktif saat `SIGINT`/`SIGTERM` (aktif secara default di `goigniter new` dan `starter/`).
- **Centralized Error Handler & `HTTPError`** (`system/core/errors.go`, `context.go`): `core.NewHTTPError`, `core.WrapHTTPError`, `HTTPError.WithDetails`, `app.SetErrorHandler`, `c.StatusCode()`, `c.Written()`, `c.WantsJSON()`, negosiasi konten otomatis (JSON/HTML/teks), format `422` otomatis untuk `validation.Errors`, dan penyembunyian detail `5xx` di production.
- **Structured Logging** (`system/libraries/log`, `middleware.StructuredLogger`): logger terstruktur berbasis `log/slog` (`DEBUG`, `INFO`, `WARN`, `ERROR`, output `text` & `json`, `NewFromAppConfig`, `NewFile`, `SetLevel` dinamis, child `.With(...)`).
- **Email Library (SMTP & Memory)** (`system/libraries/email`): interface `Mailer`, driver pure-Go `SMTPMailer` (STARTTLS & port 465 implicit TLS, `NewSMTPFromConfig`, `CC`/`BCC`, `SetHTMLTemplate`, lampiran file, proteksi header injection), dan `MemoryMailer` untuk unit testing.
- **Cache Library (Memory & File)** (`system/libraries/cache`): interface `Store` (`Get`, `Set`, `Delete`, `Has`, `Flush`, `Remember`), `MemoryStore` dengan TTL janitor, `FileStore` dengan penulisan atomik & hash SHA-256, serta helper generic `cache.GetAs[T]` / `cache.RememberAs[T]`.
- **Panduan Bilingual Baru**: menambahkan [Error Handling & Shutdown](/id/guide/error-handling), [Structured Logging](/id/guide/logging), [Caching](/id/guide/caching), dan [Email (SMTP)](/id/guide/email).

---

## v0.6.0 — 2026-12-30

### Ditambahkan
- **PostgreSQL Driver & Dialect Rebinding** (`system/libraries/database/drivers/postgres.go`, `rebind.go`): driver PostgreSQL pure-Go (`postgres` / `postgresql`, tanpa CGO), rebinding parameter otomatis `?` → `$1, $2, ...`, dukungan `RETURNING id` pada `InsertGetId`, helper `DB.Rebind(query)`, serta perakitan DSN PostgreSQL otomatis di `core.Config.DBDSN()`.
- **Database Migration System** (`system/libraries/migration`): tracking tabel `migrations` lintas SQLite, MySQL, dan PostgreSQL lengkap dengan nomor batch dan eksekusi transaksional (`Up`, `Rollback`, `RollbackSteps`, `Reset`, `Refresh`, `Status`), mendukung SQL `-- +goigniter Up` / `Down`, pasangan `.up.sql` / `.down.sql`, `embed.FS`, serta callback Go programatik.
- **Perluasan CLI `goigniter`** (`cmd/goigniter`):
  - `goigniter new <name> --db=sqlite|mysql|postgres`
  - `goigniter make:controller <name>` (mendukung nested prefix seperti `admin/orders`)
  - `goigniter make:model <name>`
  - `goigniter make:migration <name>`
  - `goigniter migrate`, `migrate:rollback` (`--steps=N`), `migrate:reset`, dan `migrate:status`
- **Panduan Bilingual Baru**: menambahkan halaman [Konfigurasi & `.env`](/id/guide/configuration), [CLI Tooling](/id/guide/cli), [Validasi](/id/guide/validation), [Pagination](/id/guide/pagination), dan [Migrations](/id/guide/migrations).

### Diubah
- Project hasil `goigniter new` kini mengelola skema awal melalui `database/migrations/0001_create_initial_tables.sql` dan menjalankan `migration.New(db).Up()` saat startup.

---

## v0.5.0 — 2026-12-29

### Ditambahkan
- **Central Config & `.env` Loader** (`system/core/config.go`): parser `.env` bawaan tanpa dependency eksternal (`core.LoadConfig`, `core.LoadEnv`), typed accessor (`String`, `Int`, `Int64`, `Float64`, `Bool`, `Duration`, `Strings`), dan standarisasi `APP_ENV` (`development`, `production`, `test`).
- **Form & Request Validation** (`system/libraries/validation`): validator bergaya CodeIgniter 3 untuk form, map, maupun struct tag `validate:"..."`, mendukung sintaks titik dua (`min_length:6`) dan kurung siku CI3 (`min_length[6]`), custom rule, serta `Context.BindAndValidate` / `Context.ValidateForm`.
- **Pagination Library** (`system/libraries/pagination` & `Builder.Paginate`): metadata pagination untuk JSON API, render link HTML/HTMX aman dari XSS (`Result.Links()`), serta helper generic `database.PaginateAll[T]`.
- **Fitur Query Builder Setara CI3**:
  - `Like`, `OrLike`, `NotLike`, `OrNotLike` (`both`, `before`, `after`, `none`)
  - `WhereBetween`, `OrWhereBetween`, `WhereNotBetween`, `OrWhereNotBetween`
  - `WhereGroup`, `OrWhereGroup` (grouping kondisi bersarang setara `group_start()` / `group_end()` di CI3)
  - `OrWhereIn`, `OrWhereNotIn`
  - `InsertBatch` dan `UpdateBatch`
  - `Increment` dan `Decrement`
  - `Distinct()` dan `Exists()`
  - Helper generic type-safe `database.GetAll[T]` dan `database.FirstOf[T]`
- **GitHub Actions CI**: pengujian otomatis di Linux & Windows (`go vet`, `go test -race`, kompilasi `examples/*`, dan verifikasi `starter/`).

### Diubah
- **Tanpa ORM secara Desain**: generator `goigniter new` kini sepenuhnya menggunakan Query Builder bawaan (`system/libraries/database`), `core.LoadConfig()`, `validation`, dan `pagination` — menghapus ketergantungan eksternal pada GORM dan `godotenv`.

### Diperbaiki
- Keamanan konkurensi (`mutex`) pada `DB.Error()` dan `database.Default()`.
- Perbaikan urutan SQL `Builder.First()` saat dikombinasikan dengan `Offset()`, serta query `SELECT` dengan `Offset()` saja.
- Perbaikan `Builder.Count()` saat memakai `GroupBy()` atau `Distinct()`.
- Perbaikan `WhereIn` / `WhereNotIn` pada slice kosong serta dukungan embedded struct & `omitempty` pada `InsertStruct` / `UpdateStruct`.

---

## v0.4.0 — 2026-10-25

### Ditambahkan
- **CLI Go (`goigniter new`)**: generator project lintas platform (`cmd/goigniter`) dengan template embedded, opsi `--db=sqlite|mysql`, password admin acak saat first-run, dan pengujian end-to-end.
- **Dokumentasi Bilingual**: situs dokumentasi Bahasa Inggris & Bahasa Indonesia (`guide/`).

### Keamanan
- Validasi identifier, operator, dan arah `ORDER BY` di Query Builder (`ErrInvalidIdentifier`, `ErrInvalidOperator`, `ErrInvalidDirection`) serta proteksi `ErrNoWhere` untuk mencegah `UPDATE`/`DELETE` tanpa `WHERE`.
- Method mutasi di `AutoRoute` (`Store`, `Save`, `Insert`, `Update`, `Delete`, `Destroy`, `Remove`) otomatis dibatasi ke `POST`.
- Pengecekan trusted proxy pada `Context.IP()`, batas ukuran body request, penguatan validasi file upload, dan penyembunyian detail error internal di mode non-debug.

---

## v0.3.1 — 2026-10-08

### Ditambahkan
- **Skill Migrasi `ci3-to-goigniter`**: skill AI agent lengkap dengan script bantu deterministik (`inspect`, `sql2struct`, `view2gotpl`) dan cheatsheet pemetaan API CI3 ke GoIgniter.
- Peningkatan `AutoRoute` (alias `index`, path `snake_case`, dukungan handler `*core.Context`).
- Parsing template global dan partial lintas file di `TemplateEngine`.
- Proteksi CSRF, middleware Security Headers, dan session cookie terenkripsi (`HMAC-SHA256` + `AES-256-GCM`).

---

## v0.2.0 — 2026-03-26

### Ditambahkan
- Library file upload aman dan pemrosesan gambar pure-Go (`resize`, `crop`, `fit`, `fill`, `rotate`, `thumbnail`).
- ASCII banner startup, konstanta `core.Version`, dan debug helpers.

---

## v0.1.0 & v0.1.1 — 2026-01-15

### Ditambahkan
- Rilis perdana di atas `net/http` stdlib Go: radix-tree router, `AutoRoute` berbasis reflection, `Context` pool, `TemplateEngine` dengan hot reload, pipeline middleware, session cookie + flash message, serta Query Builder dengan driver SQLite & MySQL.
