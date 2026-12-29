---
title: CLI Tooling
description: Scaffold projects, generate controllers/models/migrations, and manage database schemas with the goigniter CLI.
sidebar:
  badge:
    text: New
    variant: tip
---

The `goigniter` CLI helps you create new projects, generate MVC boilerplate, and run database migrations without leaving the terminal.

## Install or Upgrade the CLI

```bash
go install github.com/semutdev/goigniter/cmd/goigniter@latest
goigniter version
```

Or run any command directly without installing globally:

```bash
go run github.com/semutdev/goigniter/cmd/goigniter@latest help
```

## Create a New Project (`new`)

```bash
# Default: pure-Go SQLite (zero setup)
goigniter new myapp

# MySQL
goigniter new myapp --db=mysql --db-user=root --db-pass=secret --db-name=myapp

# PostgreSQL
goigniter new myapp --db=postgres --db-user=postgres --db-pass=secret --db-name=myapp
```

| Flag | Description | Default |
|---|---|---|
| `--module` | Go module path in `go.mod` | `<name>` |
| `--db` | Database driver (`sqlite`, `mysql`, or `postgres`) | `sqlite` |
| `--db-host` | Database host | `127.0.0.1` |
| `--db-port` | Database port | `3306` (`mysql`), `5432` (`postgres`) |
| `--db-user` | Database user | `root` (`mysql`), `postgres` (`postgres`) |
| `--db-pass` | Database password | *(empty)* |
| `--db-name` | Database name | `<name>` (hyphens converted to `_`) |
| `--skip-tidy` | Skip running `go mod tidy` automatically | `false` |

## Code Generators (`make:*`)

Run these inside your project root directory:

### `make:controller`

Generates a controller embedding `core.Controller` and registered with `core.Register(...)`:

```bash
# Creates application/controllers/products.go (routes under /products)
goigniter make:controller Products

# Nested prefix: creates application/controllers/admin/orders.go (routes under /admin/orders)
goigniter make:controller admin/orders
```

> If you create a new controller subpackage (for example `application/controllers/api`), add `_ "<your-module>/application/controllers/api"` to `main.go` so `init()` registers its routes.

### `make:model`

Generates a plain Go struct and CodeIgniter 3-style Query Builder + Pagination functions in `application/models/`:

```bash
# Creates application/models/product.go (FindProductByID, PaginateProducts, CreateProduct, UpdateProduct, DeleteProduct)
goigniter make:model Product
```

### `make:migration`

Generates a timestamped SQL migration file in `database/migrations/` tailored to the `DB_DRIVER` configured in `.env`:

```bash
# Pre-fills CREATE TABLE / DROP TABLE when named create_<table> or create_<table>_table
goigniter make:migration create_products_table

# Blank Up / Down template for custom schema changes
goigniter make:migration add_sku_to_products
```

Pass `--force` to `make:controller` or `make:model` if you intentionally want to overwrite an existing file.

## Database Migration Commands (`migrate*`)

```bash
# Apply all pending migrations
goigniter migrate

# Show applied & pending migrations with batch numbers
goigniter migrate:status

# Roll back the latest batch (or --steps=1 to roll back 1 migration)
goigniter migrate:rollback
goigniter migrate:rollback --steps=1

# Roll back all applied migrations
goigniter migrate:reset
```

Optional flags for all `migrate*` commands:
- `--dir` — custom migrations directory (default `./database/migrations`)
- `--env` — custom `.env` file path (default `./.env`)

---

Next: [Routing](/en/guide/03-routing) to learn how URLs map to handlers and controllers.
