---
title: Why Goigniter?
description: An AI-friendly, human-readable MVC web framework for Go built on net/http stdlib.
sidebar:
  order: 1
---

Go is an extraordinary language for web applications: it compiles to a single portable binary, handles thousands of concurrent requests with minimal memory, and ships a production-grade `net/http` standard library.

Yet in the Go ecosystem, teams often have to choose between two extremes:
- **Bare micro-routers**, where every project invents its own folder layout, validation, config loader, and session wiring from scratch.
- **Heavy ORM-centric stacks**, where implicit magic makes queries hard to debug when things go wrong.

Goigniter bridges that gap with a **batteries-included, human-readable, and AI-friendly MVC framework** built directly on `net/http`.

## Built for Humans and AI Alike

Modern software is often prototyped or accelerated with AI coding agents and then refined, debugged, and maintained by developers over years. Goigniter is designed for both sides of that workflow:

1. **Predictable MVC Guardrails for AI** — Because controllers, models, views, and SQL migrations live in one standard layout with explicit Go types, AI agents spend fewer tokens exploring your repo and Go's compiler catches type mistakes immediately.
2. **Zero-Magic Code for Humans** — Instead of an opaque ORM, Goigniter pairs plain Go structs with a **Fluent SQL Query Builder** (`db.Table("users").Where(...)`). Every query maps cleanly to real SQL, so any developer can jump in and continue coding manually with full confidence.
3. **Single-Binary Simplicity** — Zero external HTTP dependencies and pure-Go database drivers (`CGO_ENABLED=0`) mean your app compiles cleanly across Linux, macOS, and Windows without runtime bloat.

> Inspired by the pragmatic clarity of classic MVC frameworks such as CodeIgniter and Laravel, Goigniter is engineered from the ground up for Go's concurrency model, static type safety, and single-binary deployment.

## What Goigniter Includes

- **Radix Router & AutoRoute** — combine explicit REST routes with convention-based controller routing
- **Fluent SQL Query Builder** — explicit method-chaining SQL with type-safe Go generics (`GetAll[T]`, `FirstOf[T]`) and no ORM magic
- **Pure-Go Database Drivers** — **SQLite**, **MySQL**, and **PostgreSQL** (`$1, $2` rebinding & `RETURNING id`) out of the box with zero CGO
- **Database Migrations** — versioned SQL & Go schema migrations (`up`, `rollback`, `reset`, `status`)
- **Request & Struct Validation** — zero-dependency form, query, and JSON struct validation
- **Pagination** — Query Builder pagination with JSON metadata and XSS-safe HTML/HTMX links
- **Central Config & `.env`** — built-in `.env` loader and typed configuration accessors
- **Template Engine** — Go's `html/template` with hot reload, layouts, and URL/formatting helpers
- **Security & Sessions** — CSRF protection, Security Headers, and HMAC-SHA256 + AES-256-GCM encrypted cookie sessions
- **Production Runtime** — graceful `SIGINT`/`SIGTERM` shutdown, centralized `HTTPError` JSON/HTML negotiation, and structured `slog` logging
- **Email, Cache & Uploads** — pure-Go `SMTPMailer` + `MemoryMailer`, thread-safe Memory & File caches, and MIME-validated uploads with image processing
- **CLI & Legacy Migration Toolkit** — `goigniter new`, `make:*`, `migrate*`, plus an optional agentic toolkit for migrating legacy CodeIgniter 3 apps

## Who Is Goigniter For?

Goigniter is a great fit if:
- You want a productive MVC structure in Go that stays transparent when coding manually or pairing with AI
- You prefer explicit SQL / Query Builder control over heavy ORMs
- You are coming from MVC frameworks (CodeIgniter, Laravel, Rails, Express) or want a cohesive Go web toolkit out of the box
- You want fast, low-memory single-binary deployments on affordable VPS or containers

---

Ready to build? Head over to [Installation](/en/guide/02-installation).
