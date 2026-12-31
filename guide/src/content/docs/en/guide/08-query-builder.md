---
title: Query Builder
description: Build explicit, type-safe SQL queries using fluent method chaining in Goigniter.
sidebar:
  order: 8
---

Goigniter includes a fluent, zero-ORM SQL Query Builder (`system/libraries/database`) with type-safe Go generic helpers and automatic dialect handling across SQLite, MySQL, and PostgreSQL. This page covers common query patterns.

## Basic Queries

```go
import "myapp/application/config"

var products []models.Product
var product models.Product

// Get all rows into slice of structs
err := config.DB.Table("products").Get(&products)

// Or use type-safe generic helpers:
products, err := database.GetAll[models.Product](config.DB.Table("products"))
first, err := database.FirstOf[models.Product](config.DB.Table("products").Where("id", 1))

// Check existence without loading rows
exists, err := config.DB.Table("products").Where("id", 1).Exists()

// Get first row into struct (returns sql.ErrNoRows if not found)
err := config.DB.Table("products").First(&product)

// Get results as []map[string]any or map[string]any
rows, err := config.DB.Table("products").GetMap()
row, err := config.DB.Table("products").Where("id", 1).FirstMap()
```

## Conditions

```go
// WHERE name = 'Coffee'
config.DB.Table("products").Where("name", "Coffee").First(&product)

// WHERE price > 100
config.DB.Table("products").Where("price", ">", 100).Get(&products)

// WHERE name LIKE '%coffee%'
config.DB.Table("products").Where("name", "LIKE", "%coffee%").Get(&products)

// OR WHERE
config.DB.Table("products").
	Where("category_id", 1).
	OrWhere("category_id", 2).
	Get(&products)

// WHERE category_id IN (1, 2, 3)
config.DB.Table("products").WhereIn("category_id", []int{1, 2, 3}).Get(&products)
config.DB.Table("products").WhereNotIn("category_id", []int{4, 5}).Get(&products)

// IS NULL / IS NOT NULL
config.DB.Table("products").WhereNull("deleted_at").Get(&products)
config.DB.Table("products").WhereNotNull("published_at").Get(&products)

// LIKE helpers with wildcard placement ("both" default, "before", "after", "none")
config.DB.Table("products").Like("name", "coffee").Get(&products)
config.DB.Table("products").Like("sku", "COF-", "after").OrLike("name", "espresso").Get(&products)
config.DB.Table("products").NotLike("name", "decaf").Get(&products)

// BETWEEN / NOT BETWEEN
config.DB.Table("products").WhereBetween("price", 10, 50).Get(&products)
config.DB.Table("products").WhereNotBetween("stock", 0, 5).Get(&products)

// Parenthesized condition groups: WHERE status = 'active' AND (category_id = 1 OR featured = true)
config.DB.Table("products").
	Where("status", "active").
	WhereGroup(func(q *database.Builder) {
		q.Where("category_id", 1).OrWhere("featured", true)
	}).
	Get(&products)

// Raw WHERE with bound parameters
config.DB.Table("products").WhereRaw("price > ? AND stock > ?", 50, 0).Get(&products)
```

## Select, Distinct & Pagination

```go
config.DB.Table("products").Select("id", "name", "price").Get(&products)
config.DB.Table("products").Select("category_id").Distinct().Get(&categories)

// Paginate (counts total rows, fetches page slice, and builds HTML/HTMX links)
pager, err := config.DB.Table("products").OrderBy("id", "DESC").Paginate(page, 10, &products)
pager.WithBaseURL("/products")
// In Go HTML template: {{.Pager.Links}}

// Raw expression (never build from user input)
config.DB.Table("products").SelectRaw("COUNT(*) AS total").GetMap()
```

## Joins

```go
type Result struct {
	Name         string  `db:"name"`
	Price        float64 `db:"price"`
	CategoryName string  `db:"category_name"`
}

var results []Result
err := config.DB.Table("products").
	Select("products.name", "products.price", "categories.name AS category_name").
	LeftJoin("categories", "categories.id", "=", "products.category_id").
	Get(&results)
```

Supported joins: `Join`, `LeftJoin`, `RightJoin`.

## Aggregations

```go
total, err := config.DB.Table("products").Count()
sumPrice, err := config.DB.Table("products").Sum("price")
avgPrice, err := config.DB.Table("products").Avg("price")
minPrice, err := config.DB.Table("products").Min("price")
maxPrice, err := config.DB.Table("products").Max("price")
```

## Group & Having

```go
rows, err := config.DB.Table("products").
	SelectRaw("category_id, COUNT(*) AS count").
	GroupBy("category_id").
	Having("COUNT(*) > ?", 5).
	GetMap()
```

## Insert, Update & Delete

```go
// Insert with map
err := config.DB.Table("products").Insert(map[string]any{
	"name":  "Coffee",
	"price": 2.50,
})

// Insert and return last insert ID
id, err := config.DB.Table("products").InsertGetId(map[string]any{
	"name":  "Tea",
	"price": 2.00,
})

// Insert or Update from struct
err := config.DB.Table("products").InsertStruct(&product)
err := config.DB.Table("products").Where("id", id).UpdateStruct(&product)

// Update & Delete require at least one WHERE clause (returns ErrNoWhere otherwise)
err := config.DB.Table("products").Where("id", id).Update(map[string]any{"price": 3.00})
err := config.DB.Table("products").Where("id", id).Delete()

// Single-statement Batch Insert & Batch Update
err := config.DB.Table("products").InsertBatch([]map[string]any{
	{"name": "Latte", "price": 3.50},
	{"name": "Mocha", "price": 4.00},
})
err := config.DB.Table("products").UpdateBatch([]map[string]any{
	{"id": 1, "price": 3.75},
	{"id": 2, "price": 4.25},
}, "id")

// Atomic Increment / Decrement
err := config.DB.Table("products").Where("id", id).Increment("views")
err := config.DB.Table("products").Where("id", id).Decrement("stock", 2)
```

## Transactions

```go
import "github.com/semutdev/goigniter/system/libraries/database"

err := config.DB.Transaction(func(tx *database.DB) error {
	if err := tx.Table("orders").Insert(orderData); err != nil {
		return err
	}
	if err := tx.Table("payments").Insert(paymentData); err != nil {
		return err
	}
	return nil
})
```

## Raw SQL & Debugging

```go
// Raw SELECT
var products []models.Product
err := config.DB.Query("SELECT * FROM products WHERE price > ?", 100).Get(&products)

// Raw EXEC (INSERT / UPDATE / DELETE / DDL)
res, err := config.DB.Exec("UPDATE products SET stock = stock - 1 WHERE id = ?", 1)

// Inspect generated SELECT SQL
sql := config.DB.Table("products").Where("price", ">", 100).OrderBy("id", "DESC").ToSQL()
```

---

Next: [Pagination](/en/guide/pagination) for paginating query results in HTML, HTMX, and JSON APIs.
