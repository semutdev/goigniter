# GoIgniter Post-1.0 Roadmap (`v1.1` – `v1.4`)

> Dokumen arah strategis & rencana rilis GoIgniter setelah pencapaian [Milestone `v1.0.0`](./roadmap-v1.md).
> Seluruh rilis pada seri `v1.x` bersifat **100% backward-compatible** terhadap kontrak public API `v1.0.0` (Semantic Versioning).

---

## Positioning Utama: *AI-Friendly, Human-Readable, Single-Binary Go MVC*

Di era pengembangan modern, aplikasi web sering dimulai atau dipercepat bersama AI coding agent (Cursor, Claude Code, Antigravity, Codex), lalu dirawat dan dikembangkan lebih lanjut secara manual oleh programmer.

GoIgniter mengambil posisi unik di tengah ekosistem Go:

1. **AI-Friendly by Structure (Minim Halusinasi & Hemat Token)**
   Struktur folder MVC yang baku (`application/controllers`, `models`, `views`, `database/migrations`) dikombinasikan dengan tipe statis compiler Go memberi batas yang jelas bagi AI. AI tidak perlu menebak arsitektur, dan kesalahan tipe langsung tertangkap saat kompilasi.
2. **Human-Readable by Design (Tanpa *Magic* ORM)**
   Kode GoIgniter menggunakan struct Go biasa dan **Fluent SQL Query Builder** yang eksplisit. Programmer yang terbiasa dengan pola MVC klasik dapat langsung membaca, men-debug, dan melanjutkan kode hasil AI secara manual tanpa tersesat di abstraksi berlapis.
3. **Single-Binary Performance (`net/http` Stdlib & Zero CGO)**
   Dibangun murni di atas `net/http` stdlib Go dengan dukungan SQLite, MySQL, dan PostgreSQL pure-Go (`CGO_ENABLED=0`) — menghasilkan satu binary ringan dengan konsumsi RAM rendah dan performa tinggi.

---

## Ringkasan Milestone Seri `v1.x`

| Milestone | Fokus Utama | Deliverables Kunci |
|---|---|---|
| **`v1.1.0`** | **AI-Native DX & Agentic Tooling** | Auto-generated `AGENTS.md` di `goigniter new`, CLI `routes` & `schema` (`--json`), `make:crud`, `goigniter mcp`, `system/libraries/testkit` |
| **`v1.2.0`** | **True Single-Binary & Developer Ergonomics** | `embed.FS` untuk Views & Static (`LoadTemplatesFS`, `StaticFS`), Lokalisasi/i18n (`id` & `en`), Dev Profiler Toolbar |
| **`v1.3.0`** | **Realtime Streaming & Background Workers** | Native SSE/Streaming helper (`c.SSE` / `c.Stream` untuk HTMX & AI), In-process Job Queue & Cron Scheduler |
| **`v1.4.0`** | **Project Presets & Ecosystem Expansion** | `goigniter new --preset=fullstack\|api` (+ OpenAPI JSON), integrasi `goigniter migrate:ci3` ke CLI utama |

---

## Milestone `v1.1.0` — AI-Native DX & Agentic Tooling

### Issue 1.1: Context Blueprint Otomatis (`AGENTS.md` / `CLAUDE.md`) pada `goigniter new`
- **Labels:** `type:feat`, `area:cli`, `area:ai-dx`, `milestone:v1.1.0`
- **Goal:** Memastikan setiap project baru langsung siap dikerjakan bersama AI coding agent maupun tim developer sejak menit pertama tanpa halusinasi API.
- **Tasks:**
  - [ ] Tambahkan template `AGENTS.md` ringkas (~150 baris) ke `cmd/goigniter/templates/` berisi aturan *golden path* GoIgniter (routing/AutoRoute, Query Builder, validation, migration, CSRF, session)
  - [ ] Sediakan flag `--no-ai-context` bagi user yang ingin menonaktifkan pembuatan file tersebut
  - [ ] Tambah subcommand `goigniter init:ai` untuk menambahkan/memperbarui konteks AI pada project GoIgniter yang sudah berjalan

### Issue 1.2: CLI Introspection (`goigniter routes` & `goigniter schema`)
- **Labels:** `type:feat`, `area:cli`, `area:ai-dx`, `milestone:v1.1.0`
- **Goal:** Memberikan visibilitas instan atas seluruh endpoint dan skema database aktif baik bagi manusia (tabel terminal) maupun AI agent (`--json`).
- **Tasks:**
  - [ ] Ekspos API inspeksi route pada `core.Application` (`app.Routes() []RouteInfo`) mencakup route eksplisit, route group, dan hasil refleksi `AutoRoute`
  - [ ] Tambah command `goigniter routes` (`--json`, `--filter`)
  - [ ] Tambah command `goigniter schema` (`--json`, `--table=<name>`) untuk membaca daftar tabel, kolom, tipe data, dan indeks dari SQLite, MySQL, serta PostgreSQL

### Issue 1.3: Full-Stack CRUD Generator (`goigniter make:crud`)
- **Labels:** `type:feat`, `area:cli`, `milestone:v1.1.0`
- **Goal:** Mempercepat pembuatan modul CRUD standar yang bersih dan siap dikustomisasi manual.
- **Tasks:**
  - [ ] Implementasi `goigniter make:crud <Name> --fields="title:string,price:float,stock:int"`
  - [ ] Generate SQL migration, plain struct model + Query Builder/Pagination, controller dengan validasi & proteksi CSRF, serta view HTML/HTMX

### Issue 1.4: Built-in MCP Server (`goigniter mcp`)
- **Labels:** `type:feat`, `area:cli`, `area:ai-dx`, `milestone:v1.1.0`
- **Goal:** Memungkinkan AI editor memanggil operasi project GoIgniter secara deterministik lewat Model Context Protocol (stdio JSON-RPC, zero external deps).
- **Tasks:**
  - [ ] Implementasi `goigniter mcp` dengan tool read-only & generator terkontrol: `list_routes`, `inspect_schema`, `migration_status`, `make_controller`, `make_model`, `make_migration`

### Issue 1.5: Fluent HTTP Testing Kit (`system/libraries/testkit`)
- **Labels:** `type:feat`, `area:testing`, `milestone:v1.1.0`
- **Goal:** Memudahkan penulisan integration test aplikasi hanya dalam beberapa baris kode.
- **Tasks:**
  - [ ] Buat package `system/libraries/testkit` di atas `net/http/httptest` (`New(app)`, `.Get(...)`, `.PostForm(...)`, `.PostJSON(...)`, `.WithSession(...)`, `.WithCSRF()`)
  - [ ] Sediakan assertion helper (`AssertStatus`, `AssertJSONPath`, `AssertRedirect`, `AssertContains`)

---

## Milestone `v1.2.0` — True Single-Binary Deploy & Developer Ergonomics

### Issue 2.1: Embedded Views & Static Assets (`embed.FS`)
- **Labels:** `type:feat`, `area:core`, `milestone:v1.2.0`
- **Goal:** Mendukung pengemasan seluruh aplikasi (kode Go + HTML templates + CSS/JS + SQL migrations) ke dalam **1 file binary produksi**.
- **Tasks:**
  - [ ] Tambah `app.LoadTemplatesFS(fsys fs.FS, root string, funcs ...template.FuncMap)` di `system/core/`
  - [ ] Tambah `app.StaticFS(prefix string, fsys fs.FS)` di `system/core/`
  - [ ] Sediakan opsi/panduan build single-binary (`embed.go`) pada project hasil `goigniter new`

### Issue 2.2: Built-in Localization (`id` & `en`)
- **Labels:** `type:feat`, `area:i18n`, `area:validation`, `milestone:v1.2.0`
- **Goal:** Menyediakan pesan validasi dan teks antarmuka multi-bahasa (khususnya Bahasa Indonesia & Inggris) secara bawaan.
- **Tasks:**
  - [ ] Buat package ringan `system/libraries/i18n` berbasis JSON/map (`APP_LOCALE=id|en`)
  - [ ] Sediakan bundle pesan bawaan Bahasa Indonesia (`id`) dan Bahasa Inggris (`en`) pada `system/libraries/validation`
  - [ ] Tambah fungsi template `{{ lang "key" }}` di `system/helpers`

### Issue 2.3: Development Profiler & SQL Query Inspector
- **Labels:** `type:feat`, `area:profiler`, `milestone:v1.2.0`
- **Goal:** Mempermudah debugging performa dan inspeksi SQL query saat pengembangan lokal.
- **Tasks:**
  - [ ] Tambah hook pencatatan durasi & SQL query opsional di `system/libraries/database`
  - [ ] Buat middleware `middleware.Profiler()` (aktif hanya saat `app.IsDebug() == true`) yang menyisipkan toolbar ringkas berisi daftar query SQL, durasi handler, route aktif, dan pemakaian memori

---

## Milestone `v1.3.0` — Realtime Streaming & Background Workers

### Issue 3.1: Native Server-Sent Events (SSE) & Streaming Helper
- **Labels:** `type:feat`, `area:core`, `milestone:v1.3.0`
- **Goal:** Mendukung live UI update (HTMX SSE) dan streaming output AI/LLM langsung di atas `net/http` stdlib tanpa dependency WebSocket eksternal.
- **Tasks:**
  - [ ] Tambah `c.SSE(func(stream *core.SSEStream) error)` dan `c.Stream(contentType string, fn func(w io.Writer) error)` dengan `http.Flusher` & deteksi `c.Request.Context().Done()`

### Issue 3.2: In-Process Background Queue & Cron Scheduler
- **Labels:** `type:feat`, `area:queue`, `milestone:v1.3.0`
- **Goal:** Menjalankan pekerjaan latar belakang (pengiriman email, pemrosesan gambar, laporan) secara andal tanpa wajib memasang broker eksternal.
- **Tasks:**
  - [ ] Buat `system/libraries/queue` dengan driver `Memory` (worker pool goroutine) dan driver `Database` (tabel antrean persisten di SQLite/MySQL/PostgreSQL dengan retry & backoff)
  - [ ] Buat `system/libraries/scheduler` untuk tugas terjadwal periodik yang terintegrasi dengan siklus `app.Shutdown(ctx)`

---

## Milestone `v1.4.0` — Project Presets & Ecosystem Expansion

### Issue 4.1: Starter Presets (`--preset=fullstack|api`) & OpenAPI Schema
- **Labels:** `type:feat`, `area:cli`, `milestone:v1.4.0`
- **Goal:** Mendukung kebutuhan backend JSON API murni maupun aplikasi web full-stack MVC dari satu CLI yang sama.
- **Tasks:**
  - [ ] Tambah flag `--preset=fullstack` (default) dan `--preset=api` (JSON API + Bearer auth + CORS + structured JSON logging) pada `goigniter new`
  - [ ] Sediakan generator spesifikasi OpenAPI 3.1 ringan dari route metadata & struct `validate:"..."`

### Issue 4.2: Integrasi CLI Legacy Migrator (`goigniter migrate:ci3`)
- **Labels:** `type:feat`, `area:cli`, `milestone:v1.4.0`
- **Goal:** Mengintegrasikan engine deterministik `skills/ci3-to-goigniter` (`inspect`, `sql2struct`, `view2gotpl`) langsung sebagai subcommand opsional pada binary `goigniter`.
