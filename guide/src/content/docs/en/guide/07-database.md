---
title: Database
description: Database configuration, drivers (SQLite, MySQL, PostgreSQL), models, and connection tuning in Goigniter.
sidebar:
  order: 7
---

Goigniter uses a built-in CodeIgniter 3-style **Query Builder** (`system/libraries/database`) without an ORM. **SQLite**, **MySQL**, and **PostgreSQL** are supported out of the box — all pure Go (`CGO_ENABLED=0`).

## Supported Drivers & Configuration

Configure `DB_DRIVER` and `DB_DSN` (or individual `DB_*` variables) in `.env`:

### SQLite (Default)

```bash
DB_DRIVER=sqlite
DB_DSN=./app.db
```

### MySQL / MariaDB

```bash
DB_DRIVER=mysql
DB_DSN=root:password@tcp(127.0.0.1:3306)/myapp?charset=utf8mb4&parseTime=True&loc=Local

# Or let core.Config build DB_DSN automatically from:
# DB_HOST=127.0.0.1
# DB_PORT=3306
# DB_USER=root
# DB_PASSWORD=password
# DB_NAME=myapp
```

### PostgreSQL

```bash
DB_DRIVER=postgres
DB_DSN=postgres://postgres:password@127.0.0.1:5432/myapp?sslmode=disable

# Or configure via individual variables:
# DB_HOST=127.0.0.1
# DB_PORT=5432
# DB_USER=postgres
# DB_PASSWORD=password
# DB_NAME=myapp
# DB_SSLMODE=disable
```

> On PostgreSQL, the Query Builder automatically rebinds `?` parameter placeholders into `$1, $2, ...` (ignoring `?` inside quoted literals) and appends `RETURNING id` on `InsertGetId` / `InsertStructGetId`.

## Opening the Connection

Use `core.Config` (`cfg.DBDriver()` and `cfg.DBDSN()`) to open and register the default database handle (`application/config/database.go`):

```go
package config

import (
	"log"
	"time"

	"github.com/semutdev/goigniter/system/core"
	"github.com/semutdev/goigniter/system/libraries/database"
	_ "github.com/semutdev/goigniter/system/libraries/database/drivers"
)

var DB *database.DB

func ConnectDB(cfg *core.Config) {
	db, err := database.Open(cfg.DBDriver(), cfg.DBDSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Optional: tune the underlying *sql.DB connection pool
	sqlDB := db.Conn()
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	DB = db
	database.SetDefault(db)
}
```

:::tip[Using `sqlx`, `sqlc`, or Custom Tools]
`config.DB.Conn()` returns the standard library `*sql.DB`, so you can freely tune connection pools or pass it to `sqlc`, `sqlx`, or any Go library alongside Goigniter's Query Builder.
:::

## Schema Migrations

Manage table creation and schema evolution with tracked SQL migrations instead of hidden ORM auto-migration:

```bash
goigniter make:migration create_products_table
goigniter migrate
goigniter migrate:status
```

Projects created with `goigniter new` store migrations in `database/migrations/` and run pending migrations automatically on startup via `migration.New(config.DB)`. See [Migrations](/en/guide/migrations) for full details.

## Models (CodeIgniter 3 Style)

Models are plain Go structs mapped via `db` (or `json`) tags, paired with Query Builder functions. You can scaffold one with the CLI:

```bash
goigniter make:model Product
```

```go
// application/models/product.go
package models

import (
	"time"

	"github.com/semutdev/goigniter/system/libraries/database"
	"github.com/semutdev/goigniter/system/libraries/pagination"
)

type Product struct {
	ID          int64   `db:"id" json:"id"`
	Name        string  `db:"name" json:"name"`
	Price       float64 `db:"price" json:"price"`
	Description string  `db:"description,omitempty" json:"description"`
	CreatedAt   int64   `db:"created_at" json:"created_at"`
	UpdatedAt   int64   `db:"updated_at" json:"updated_at"`
}

func FindProductByID(db *database.DB, id int64) (*Product, error) {
	return database.FirstOf[Product](db.Table("products").Where("id", id))
}

func PaginateProducts(db *database.DB, page, perPage int) ([]Product, *pagination.Result, error) {
	return database.PaginateAll[Product](
		db.Table("products").OrderBy("id", "DESC"),
		page,
		perPage,
	)
}

func CreateProduct(db *database.DB, p *Product) error {
	now := time.Now().Unix()
	p.CreatedAt = now
	p.UpdatedAt = now
	id, err := db.Table("products").InsertStructGetId(p)
	if err != nil {
		return err
	}
	p.ID = id
	return nil
}
```

Struct tag rules:
- `db:"column_name"` — maps struct field to SQL column
- `db:"column_name,omitempty"` — omits zero-valued field on `InsertStruct` / `UpdateStruct` (useful for database defaults)
- `db:"-"` — ignores field when scanning or writing
- Primary key `id` fields are automatically omitted when zero on `InsertStruct` and skipped on `UpdateStruct`

## Basic CRUD Overview

```go
// Fetch multiple rows
products, err := database.GetAll[models.Product](
	config.DB.Table("products").Where("price", ">", 10),
)

// Fetch single row
product, err := database.FirstOf[models.Product](
	config.DB.Table("products").Where("id", id),
)

// Insert map and get generated ID (works on SQLite, MySQL, and PostgreSQL)
id, err := config.DB.Table("products").InsertGetId(map[string]any{
	"name":  "Coffee",
	"price": 2.50,
})

// Update & Delete (WHERE clause is required; returns ErrNoWhere otherwise)
err = config.DB.Table("products").Where("id", id).Update(map[string]any{"price": 3.00})
err = config.DB.Table("products").Where("id", id).Delete()

// Cross-dialect raw SQL rebinding ("?" -> "$1, $2" on PostgreSQL)
q := config.DB.Rebind("SELECT * FROM products WHERE price > ? AND stock > ?")
err = config.DB.Query(q, 10, 0).Get(&products)
```

---

Next: [Query Builder](/en/guide/08-query-builder) for the complete fluent SQL reference (`Like`, `WhereGroup`, `InsertBatch`, `UpdateBatch`, `Transactions`, and more).
