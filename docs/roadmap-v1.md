# GoIgniter v1.0.0 Roadmap & Issue Plan

> Dokumen target rilis menuju **GoIgniter `v1.0.0`** (production-ready MVP), dimulai dari baseline `v0.4.0` (posisi rilis saat ini: **`v1.0.0`** di `system/core/version.go` — **seluruh milestone selesai ✅**).
> Lihat juga [analysis-vs-codeigniter3.md](./analysis-vs-codeigniter3.md) untuk pemetaan fitur terhadap CodeIgniter 3.

---

## Ringkasan Target

| Milestone | Fokus | Target Utama |
|---|---|---|
| **`v0.5.0`** | Core App Essentials & CI Hygiene | Validation, Pagination, Central Config/Env, **Query Builder Hardening**, GitHub Actions CI, sinkronisasi `CLAUDE.md` |
| **`v0.6.0`** | Database Maturity & CLI Tooling | Migration system, PostgreSQL driver, CLI `migrate` & `make:*`, update template `goigniter new` |
| **`v0.7.0`** | Production Readiness | Graceful shutdown, centralized error handler, structured logger, Email (SMTP), Cache (Memory/File) |
| **`v1.0.0`** | API Freeze & Stable Release | Audit & freeze public API, test `-race` & benchmark, sinkronisasi `starter/` + `examples/` + `guide/`, `CHANGELOG.md` |

### Out of Scope (`v1.1+`)

Untuk menjaga fokus rilis `v1.0.0`, fitur berikut sengaja ditunda ke pasca-`1.0`:
- Profiler toolbar & benchmark library
- i18n / multi-language helper
- Captcha, Zip/Archive, FTP, Calendar library
- WebSocket / SSE & built-in task scheduler / cron
- ORM (GoIgniter tetap berpegang pada CI3-style Query Builder + `db.Query()` raw SQL)

### Prinsip Desain: No ORM by Design

GoIgniter sengaja **tidak menyediakan ORM**. Akses database memakai CI3-style Query Builder (`db.Table(...)`) dan raw SQL (`db.Query()` / `db.Exec()`). Bagi yang butuh tool lain, `db.Conn()` mengembalikan `*sql.DB` sehingga sqlx, sqlc, atau library lain tetap bisa dipakai berdampingan.

---

## Milestone 1: `v0.5.0` — Core App Essentials & CI Hygiene ✅

### Issue 1.1: Setup GitHub Actions CI & Test Gate
- **Labels:** `type:chore`, `area:ci`, `priority:high`, `milestone:v0.5.0`
- **Goal:** Memastikan setiap PR dan push ke `main` otomatis tervalidasi.
- **Tasks:**
  - [x] Tambah `.github/workflows/ci.yml` (matrix OS/Go version, `go test -race ./...`, `go vet ./...`)
  - [x] Pastikan test di `system/...` dan `cmd/goigniter/...` berjalan penuh di CI
  - [x] Tambah check build untuk `examples/*` dan `starter/`
- **Acceptance Criteria:**
  - Workflow CI hijau di GitHub Actions pada branch `main` dan PR.

### Issue 1.2: Sinkronisasi Dokumentasi Internal & Guide Database
- **Labels:** `type:docs`, `priority:medium`, `milestone:v0.5.0`
- **Goal:** Memastikan seluruh docs (`CLAUDE.md`, `guide/`) konsisten memakai `net/http` stdlib dan CI3-style Query Builder (`system/libraries/database`).
- **Tasks:**
  - [x] Update `CLAUDE.md` agar sesuai arsitektur aktual (`net/http` + Query Builder)
  - [x] Hapus GORM dari generator `cmd/goigniter/templates/` dan `guide/`
  - [x] Referensikan `docs/roadmap-v1.md` di `README.md` bila diperlukan
- **Acceptance Criteria:**
  - Tidak ada referensi ke Echo/GORM di generator maupun panduan aktif.

### Issue 1.3: Form & Request Validation Library
- **Labels:** `type:feat`, `area:validation`, `priority:high`, `milestone:v0.5.0`
- **Goal:** Menyediakan library validasi input untuk HTML form maupun JSON API.
- **Tasks:**
  - [x] Buat package `system/libraries/validation/`
  - [x] Dukung rule dasar: `required`, `min_length`, `max_length`, `exact_length`, `email`, `numeric`, `integer`, `alpha`, `alpha_num`, `in`, `regex`, `matches`, dan custom rule callback
  - [x] Dukung validasi map/form input dan struct tag (untuk JSON body)
  - [x] Kembalikan error map per-field yang mudah dirender di JSON response dan HTML template
  - [x] Tambah helper `Context.BindAndValidate(...)` di `system/core/validation.go`
  - [x] Tulis unit test lengkap untuk seluruh rule dan edge cases
- **Acceptance Criteria:**
  - Handler dapat memvalidasi form dan JSON request dalam 1–2 baris kode dengan pesan error per-field yang terprediksi.

### Issue 1.4: Pagination Library & Query Builder Integration
- **Labels:** `type:feat`, `area:pagination`, `priority:high`, `milestone:v0.5.0`
- **Goal:** Menyediakan pagination siap pakai untuk list/tabel CRUD dan API.
- **Tasks:**
  - [x] Buat package `system/libraries/pagination/` (config `Page`, `PerPage`, `TotalRows`, `BaseURL`)
  - [x] Tambah method `Paginate(page, perPage int, dest any)` pada `Builder` di `system/libraries/database/paginate.go`
  - [x] Sediakan metadata pagination (`Total`, `PerPage`, `CurrentPage`, `LastPage`, `HasPrev`, `HasNext`) untuk API JSON
  - [x] Sediakan helper/partial untuk render link HTML/HTMX di template (`Result.Links()`)
  - [x] Tulis unit test dengan SQLite `:memory:`
- **Acceptance Criteria:**
  - Query list data + total rows + link halaman dapat dijalankan konsisten di HTML maupun JSON API.

### Issue 1.5: Central Config & Env Loader
- **Labels:** `type:feat`, `area:core`, `priority:high`, `milestone:v0.5.0`
- **Goal:** Standarisasi pembacaan `.env` dan konfigurasi aplikasi (`development` vs `production`).
- **Tasks:**
  - [x] Buat `system/core/config.go` untuk parsing `.env` (tanpa dependency eksternal) dan accessor typed (`String`, `Int`, `Bool`, `Duration`)
  - [x] Definisikan `APP_ENV` (`development` / `production` / `test`) sebagai standar di `Application`
  - [x] Integrasikan konfigurasi standar untuk port, database, dan session key
  - [x] Tulis unit test parsing `.env`, fallback default, dan override environment variable OS
- **Acceptance Criteria:**
  - Aplikasi yang digenerate dan contoh utama tidak lagi perlu menulis parser `.env` manual masing-masing.

### Issue 1.6: Query Builder Hardening & CI3 Parity
- **Labels:** `type:fix`, `type:feat`, `area:database`, `priority:high`, `milestone:v0.5.0`
- **Goal:** Karena GoIgniter tidak memakai ORM, Query Builder adalah satu-satunya lapisan data utama dan harus aman, benar, dan lengkap setara CI3.
- **Tasks (Bug Fix):**
  - [x] Hapus atau amankan field `lastError` di `DB` (`system/libraries/database/database.go`) yang ditulis bersamaan oleh banyak request pada `defaultDB` (potensi data race)
  - [x] Perbaiki `First()` agar tidak menghasilkan `... OFFSET n LIMIT 1` (SQL tidak valid) saat `Offset()` dipakai tanpa `Limit()`
  - [x] Perbaiki `Count()` saat ada `GroupBy()` agar menghitung jumlah grup (mis. via subquery `SELECT COUNT(*) FROM (...)`)
  - [x] Pastikan `InsertStruct`/`UpdateStruct` mendukung embedded struct dan bisa melewati kolom `id` / zero-value sesuai opsi
- **Tasks (Fitur Setara CI3):**
  - [x] `Like` / `OrLike` / `NotLike` (posisi wildcard `before` / `after` / `both`, setara `$this->db->like()`)
  - [x] `WhereBetween` / `WhereNotBetween`
  - [x] Where bersarang / grouping kondisi (setara `group_start()` / `group_end()`), mis. `WhereGroup(func(q *Builder) { ... })`
  - [x] `InsertBatch` / `UpdateBatch` (setara `insert_batch()` / `update_batch()`)
  - [x] `Increment` / `Decrement` kolom secara atomik
  - [x] `Distinct()` dan `Exists()`
  - [x] Helper generic type-safe opsional, mis. `database.GetAll[T](b)` dan `database.FirstOf[T](b)`
- **Tasks (Test & Docs):**
  - [x] Unit test untuk setiap bug fix dan fitur baru (SQLite `:memory:`), termasuk test konkurensi dengan `go test -race`
  - [x] Update `guide/` (EN & ID) halaman Query Builder dan `skills/ci3-to-goigniter/references/mapping-cheatsheet.md`
- **Acceptance Criteria:**
  - `go test -race ./system/libraries/database/...` hijau, dan seluruh method Query Builder CI3 yang umum dipakai punya padanan di GoIgniter.
- **Catatan:** Dukungan placeholder per-dialect (`$1, $2` untuk PostgreSQL) dan `RETURNING id` dikerjakan di Issue 2.2.

---

## Milestone 2: `v0.6.0` — Database Maturity & CLI Tooling ✅

### Issue 2.1: Database Migration System
- **Labels:** `type:feat`, `area:database`, `priority:high`, `milestone:v0.6.0`
- **Goal:** Menyediakan manajemen perubahan skema database yang aman dan terlacak.
- **Tasks:**
  - [x] Buat package `system/libraries/migration/`
  - [x] Buat tabel tracking `migrations` (versi/nama, batch, timestamp)
  - [x] Implementasi `Up()`, `Down()` / `Rollback()`, `Status()`, dan `Reset()`
  - [x] Jalankan setiap migration dalam transaksi bila driver mendukung
  - [x] Tulis unit test untuk urutan eksekusi, rollback batch, dan idempotensi
- **Acceptance Criteria:**
  - Perubahan skema dapat dijalankan maju (`Up`) dan dibatalkan (`Rollback`) secara deterministik.

### Issue 2.2: PostgreSQL Driver Support
- **Labels:** `type:feat`, `area:database`, `priority:high`, `milestone:v0.6.0`
- **Goal:** Menambah dukungan PostgreSQL di samping MySQL dan SQLite.
- **Tasks:**
  - [x] Tambah `system/libraries/database/drivers/postgres.go` dan daftarkan di driver registry (`system/libraries/database/drivers/driver.go`)
  - [x] Tangani perbedaan placeholder parameter (`?` vs `$1, $2, ...`) dan `InsertGetID` (`RETURNING id`) di query builder (`system/libraries/database/builder.go`, `rebind.go`)
  - [x] Tulis test query compilation untuk dialect PostgreSQL (dan integration test opsional via env DSN)
- **Acceptance Criteria:**
  - Query builder (`Select`, `Where`, `Join`, `Insert`, `InsertGetID`, `Update`, `Delete`, `Paginate`) menghasilkan SQL valid untuk SQLite, MySQL, dan PostgreSQL.

### Issue 2.3: Perluasan CLI (`migrate` & `make:*`)
- **Labels:** `type:feat`, `area:cli`, `priority:high`, `milestone:v0.6.0`
- **Goal:** Melengkapi `cmd/goigniter/` agar mendukung alur kerja pengembangan harian.
- **Tasks:**
  - [x] Tambah subcommand `goigniter migrate`, `goigniter migrate:rollback`, `goigniter migrate:reset`, `goigniter migrate:status`
  - [x] Tambah subcommand generator: `goigniter make:controller`, `goigniter make:model`, `goigniter make:migration`
  - [x] Update template di `cmd/goigniter/templates/` agar project hasil `goigniter new` menggunakan validation, pagination, config loader, dan migration (serta mendukung `--db=postgres`)
  - [x] Tambah test CLI di `cmd/goigniter/` untuk command baru
- **Acceptance Criteria:**
  - Developer dapat membuat project baru, generate file controller/model/migration, dan menjalankan migrasi langsung lewat `goigniter`.

---

## Milestone 3: `v0.7.0` — Production Readiness & App Services ✅

### Issue 3.1: Graceful Shutdown & Centralized Error Handler
- **Labels:** `type:feat`, `area:core`, `priority:high`, `milestone:v0.7.0`
- **Goal:** Memastikan perilaku server aman saat restart/deploy dan konsisten saat menangani error.
- **Tasks:**
  - [x] Tambah `Shutdown(ctx context.Context) error` dan signal handling (`SIGINT`/`SIGTERM` via `RunGraceful`) di `system/core/shutdown.go`
  - [x] Tambah centralized `ErrorHandler` dan tipe `HTTPError` (404, 405, 500, validation error) di `system/core/errors.go`
  - [x] Otomatis bedakan response JSON vs HTML berdasarkan header `Accept` / tipe request
  - [x] Sembunyikan detail error internal saat `APP_ENV=production`
  - [x] Tulis test untuk shutdown dan error handler
- **Acceptance Criteria:**
  - Server berhenti bersih tanpa memutus request aktif, dan error 4xx/5xx terformat rapi tanpa membocorkan detail internal di production.

### Issue 3.2: Structured Logging Library
- **Labels:** `type:feat`, `area:log`, `priority:medium`, `milestone:v0.7.0`
- **Goal:** Menyediakan logger aplikasi terstruktur untuk kebutuhan observabilitas production.
- **Tasks:**
  - [x] Buat package `system/libraries/log/` (dibangun di atas `log/slog` stdlib)
  - [x] Dukung level (`DEBUG`, `INFO`, `WARN`, `ERROR`), structured fields, serta format `text` dan `json`
  - [x] Integrasikan opsi penggunaan logger ini ke middleware `system/middleware/logger.go` (`StructuredLogger`)
  - [x] Tulis unit test formatting dan filtering level
- **Acceptance Criteria:**
  - Aplikasi dan middleware dapat mencatat log dalam format JSON/text dengan level yang bisa dikonfigurasi lewat config/env.

### Issue 3.3: Email Library (SMTP)
- **Labels:** `type:feat`, `area:email`, `priority:medium`, `milestone:v0.7.0`
- **Goal:** Menyediakan pengiriman email standar untuk autentikasi, notifikasi, dan transaksi web app.
- **Tasks:**
  - [x] Buat package `system/libraries/email/` dengan interface `Mailer` dan driver SMTP
  - [x] Dukung plain text, HTML body, template rendering, CC/BCC, dan attachment dasar
  - [x] Sediakan mock/in-memory mailer (`MemoryMailer`) untuk memudahkan unit testing aplikasi pengguna
  - [x] Tulis unit test message builder & mock mailer
- **Acceptance Criteria:**
  - Pengiriman email berbasis template dapat dikonfigurasi via `Config` dan diuji tanpa SMTP server nyata saat test.

### Issue 3.4: Cache Library (Memory & File)
- **Labels:** `type:feat`, `area:cache`, `priority:medium`, `milestone:v0.7.0`
- **Goal:** Menyediakan interface caching seragam dengan driver bawaan tanpa dependency eksternal.
- **Tasks:**
  - [x] Buat package `system/libraries/cache/` dengan interface `Store` (`Get`, `Set`, `Delete`, `Has`, `Flush`, `Remember`)
  - [x] Implementasi driver `Memory` (thread-safe dengan TTL & cleanup) dan driver `File`
  - [x] Tulis unit test concurrency (`-race`), TTL expiration, dan `Remember`
- **Acceptance Criteria:**
  - Cache memory dan file lolos uji `-race` dan siap dipakai untuk cache query/session/rate-limit di aplikasi single-instance.

---

## Milestone 4: `v1.0.0-rc1` → `v1.0.0` — API Freeze, Audit & Release ✅

### Issue 4.1: Public API Audit & Freeze
- **Labels:** `type:refactor`, `area:core`, `priority:high`, `milestone:v1.0.0`
- **Goal:** Mengunci seluruh public API sebelum komitmen Semantic Versioning `1.0.0`.
- **Tasks:**
  - [x] Audit naming, parameter order, return error, dan doc comment di `system/core`, `system/middleware`, `system/libraries/*`, dan `system/helpers`
  - [x] Bersihkan fungsi deprecated atau duplikat
  - [x] Pastikan godoc lengkap untuk seluruh exported symbol utama
- **Acceptance Criteria:**
  - Seluruh public API siap dikunci tanpa planned breaking changes untuk seri `v1.x`.

### Issue 4.2: Security, Race & Benchmark Verification
- **Labels:** `type:test`, `area:security`, `priority:high`, `milestone:v1.0.0`
- **Goal:** Memverifikasi stabilitas, keamanan, dan performa sebelum rilis final.
- **Tasks:**
  - [x] Jalankan full suite `go test -race ./...` dengan cakupan test kritis di seluruh package `system/` dan `cmd/goigniter/`
  - [x] Tambah benchmark untuk radix router, context pool, dan query builder
  - [x] Audit ulang CSRF, session encryption, upload validation, security headers, dan SQL identifier guard
- **Acceptance Criteria:**
  - Zero race condition, seluruh test & contoh (`examples/*`, `starter/`) compile dan lulus uji.

### Issue 4.3: Sinkronisasi Starter, Examples, Docs & Release `v1.0.0`
- **Labels:** `type:docs`, `area:release`, `priority:high`, `milestone:v1.0.0`
- **Goal:** Menyelesaikan kesiapan publikasi framework `v1.0.0`.
- **Tasks:**
  - [x] Sinkronkan `starter/`, `examples/*`, dan `guide/` dengan API final `v1.0.0`
  - [x] Update `README.md` (hapus banner *"Under Development / Not recommended for production"*, perbarui fitur & quick start)
  - [x] Tambah `CHANGELOG.md` (Keep a Changelog format) dan `CONTRIBUTING.md`
  - [x] Update `system/core/version.go` → `1.0.0`, uji coba menyeluruh, lalu rilis tag `v1.0.0`
- **Acceptance Criteria:**
  - Tag `v1.0.0` terbit di GitHub dengan dokumentasi lengkap, `CHANGELOG.md`, dan CI hijau.

---

## Definition of Done untuk `v1.0.0`

GoIgniter dinyatakan layak menyandang versi `v1.0.0` apabila seluruh poin berikut terpenuhi:
1. Seluruh issue pada Milestone `v0.5.0`, `v0.6.0`, `v0.7.0`, dan `v1.0.0` berstatus selesai.
2. `go test -race ./...` dan `go vet ./...` hijau di CI untuk seluruh package, CLI, dan starter template.
3. Project baru dari `goigniter new` langsung berjalan lengkap dengan config, validation, pagination, migration, error handling, dan graceful shutdown.
4. Public API sudah diaudit dan dokumentasi (`README.md`, `CLAUDE.md`, `guide/`, `CHANGELOG.md`) selaras dengan kode aktual.
