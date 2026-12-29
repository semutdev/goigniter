---
title: Database
description: Database configuration and connection in Goigniter.
sidebar:
  order: 7
---

Goigniter uses a built-in CodeIgniter 3-style **Query Builder** (`system/libraries/database`) without an ORM. SQLite, MySQL, and PostgreSQL (all pure Go, no CGO) are supported out of the box.

## Configuration

Set `DB_DRIVER` and `DB_DSN` in `.env`:

```bash
# SQLite (default)
DB_DRIVER=sqlite
DB_DSN=./app.db
APP_PORT=:8080
```

For MySQL:

```bash
DB_DRIVER=mysql
DB_DSN=root:password@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local
```

For PostgreSQL (the Query Builder automatically rebinds `?` placeholders to `$1, $2, ...` and uses `RETURNING id` on `InsertGetId`):

```bash
DB_DRIVER=postgres
DB_DSN=postgres://postgres:password@127.0.0.1:5432/dbname?sslmode=disable
```

Open and register the default database connection on startup (`application/config/database.go`):

```go
package config

import (
	"log"
	"os"

	"github.com/semutdev/goigniter/system/libraries/database"
	_ "github.com/semutdev/goigniter/system/libraries/database/drivers"
)

var DB *database.DB

func ConnectDB() {
	driver := os.Getenv("DB_DRIVER")
	if driver == "" {
		driver = "sqlite"
	}
	dsn := os.Getenv("DB_DSN")
	if dsn == "" && driver == "sqlite" {
		dsn = "./app.db"
	}

	db, err := database.Open(driver, dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	DB = db
	database.SetDefault(db)
}
```

## Models

Models are plain Go structs mapped via `db` (or `json`) tags, paired with model query functions just like CodeIgniter 3:

```go
// application/models/product.go
package models

import "github.com/semutdev/goigniter/system/libraries/database"

type Product struct {
	ID          int64   `db:"id" json:"id"`
	Name        string  `db:"name" json:"name"`
	Price       float64 `db:"price" json:"price"`
	Description string  `db:"description" json:"description"`
	CreatedAt   int64   `db:"created_at" json:"created_at"`
}

func GetAllProducts(db *database.DB) ([]Product, error) {
	var products []Product
	err := db.Table("products").OrderBy("id", "DESC").Get(&products)
	return products, err
}

func GetProductByID(db *database.DB, id int64) (*Product, error) {
	var product Product
	if err := db.Table("products").Where("id", id).First(&product); err != nil {
		return nil, err
	}
	return &product, nil
}
```

## Table Setup

Create tables explicitly with SQL via `db.Exec(...)` (no hidden ORM auto-migration magic):

```go
_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price REAL NOT NULL,
		description TEXT DEFAULT '',
		created_at INTEGER NOT NULL DEFAULT 0
	)
`)
```

## Basic Queries

```go
import "myapp/application/config"

// Get all products
var products []models.Product
err := config.DB.Table("products").Get(&products)

// Get by ID
var product models.Product
err := config.DB.Table("products").Where("id", id).First(&product)

// Get with condition
err := config.DB.Table("products").Where("price", ">", 100).Get(&products)

// Insert (map or struct)
id, err := config.DB.Table("products").InsertGetId(map[string]any{
	"name":  "Coffee",
	"price": 2.50,
})

// Update (WHERE is required)
err := config.DB.Table("products").Where("id", id).Update(map[string]any{
	"price": 3.00,
})

// Delete (WHERE is required)
err := config.DB.Table("products").Where("id", id).Delete()
```

## Common Patterns

### Pagination

```go
func getProducts(page, pageSize int) ([]models.Product, error) {
	var products []models.Product
	offset := (page - 1) * pageSize
	err := config.DB.Table("products").
		OrderBy("id", "DESC").
		Limit(pageSize).
		Offset(offset).
		Get(&products)
	return products, err
}
```

### Ordering

```go
config.DB.Table("products").OrderBy("created_at", "DESC").Get(&products)
config.DB.Table("products").OrderBy("price", "ASC").Get(&products)
```

### Count

```go
count, err := config.DB.Table("products").Where("price", ">", 100).Count()
```

---

Next: [Query Builder](/en/guide/08-query-builder) for building SQL queries with method chaining.
