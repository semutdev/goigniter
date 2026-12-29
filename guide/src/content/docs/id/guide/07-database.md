---
title: Database
description: Konfigurasi dan koneksi database di Goigniter.
sidebar:
  order: 7
---

Goigniter menggunakan **Query Builder** bawaan bergaya CodeIgniter 3 (`system/libraries/database`) tanpa ORM. SQLite, MySQL, dan PostgreSQL (seluruhnya pure Go, tanpa CGO) didukung langsung.

## Konfigurasi

Set `DB_DRIVER` dan `DB_DSN` di `.env`:

```bash
# SQLite (default)
DB_DRIVER=sqlite
DB_DSN=./app.db
APP_PORT=:8080
```

Untuk MySQL:

```bash
DB_DRIVER=mysql
DB_DSN=root:password@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local
```

Untuk PostgreSQL (Query Builder otomatis mengubah placeholder `?` menjadi `$1, $2, ...` dan memakai `RETURNING id` pada `InsertGetId`):

```bash
DB_DRIVER=postgres
DB_DSN=postgres://postgres:password@127.0.0.1:5432/dbname?sslmode=disable
```

Buka koneksi database saat startup (`application/config/database.go`):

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

Model adalah struct Go biasa yang dipetakan melalui tag `db` (atau `json`), dipasangkan dengan fungsi query bergaya CodeIgniter 3:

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

## Setup Tabel

Buat tabel secara eksplisit menggunakan SQL lewat `db.Exec(...)` (tanpa auto-migration tersembunyi dari ORM):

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

## Query Dasar

```go
import "myapp/application/config"

// Ambil semua produk
var products []models.Product
err := config.DB.Table("products").Get(&products)

// Ambil by ID
var product models.Product
err := config.DB.Table("products").Where("id", id).First(&product)

// Ambil dengan kondisi
err := config.DB.Table("products").Where("price", ">", 100).Get(&products)

// Insert (map atau struct)
id, err := config.DB.Table("products").InsertGetId(map[string]any{
	"name":  "Coffee",
	"price": 2.50,
})

// Update (wajib ada WHERE)
err := config.DB.Table("products").Where("id", id).Update(map[string]any{
	"price": 3.00,
})

// Hapus (wajib ada WHERE)
err := config.DB.Table("products").Where("id", id).Delete()
```

## Pattern Umum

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
```

### Count

```go
count, err := config.DB.Table("products").Where("price", ">", 100).Count()
```

---

Lanjut ke [Query Builder](/id/guide/08-query-builder) untuk SQL query dengan method chaining.
