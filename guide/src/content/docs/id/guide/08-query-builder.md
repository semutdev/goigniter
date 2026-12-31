---
title: Query Builder
description: Membangun SQL query yang eksplisit dan type-safe dengan fluent method chaining di Goigniter.
sidebar:
  order: 8
---

Goigniter menyediakan Fluent SQL Query Builder tanpa ORM (`system/libraries/database`) lengkap dengan generic helper yang type-safe serta dukungan otomatis lintas SQLite, MySQL, dan PostgreSQL. Halaman ini mencakup pola query yang paling sering dipakai.

## Query Dasar

```go
import "myapp/application/config"

var products []models.Product
var product models.Product

// Ambil semua baris ke slice of struct
err := config.DB.Table("products").Get(&products)

// Atau gunakan generic helper yang type-safe:
products, err := database.GetAll[models.Product](config.DB.Table("products"))
first, err := database.FirstOf[models.Product](config.DB.Table("products").Where("id", 1))

// Cek keberadaan baris tanpa load semua kolom
exists, err := config.DB.Table("products").Where("id", 1).Exists()

// Ambil baris pertama ke struct (mengembalikan sql.ErrNoRows jika kosong)
err := config.DB.Table("products").First(&product)

// Ambil hasil sebagai []map[string]any atau map[string]any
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

// Helper LIKE dengan pengaturan posisi wildcard ("both" default, "before", "after", "none")
config.DB.Table("products").Like("name", "coffee").Get(&products)
config.DB.Table("products").Like("sku", "COF-", "after").OrLike("name", "espresso").Get(&products)
config.DB.Table("products").NotLike("name", "decaf").Get(&products)

// BETWEEN / NOT BETWEEN
config.DB.Table("products").WhereBetween("price", 10, 50).Get(&products)
config.DB.Table("products").WhereNotBetween("stock", 0, 5).Get(&products)

// Grouping kondisi bersarang: WHERE status = 'active' AND (category_id = 1 OR featured = true)
config.DB.Table("products").
	Where("status", "active").
	WhereGroup(func(q *database.Builder) {
		q.Where("category_id", 1).OrWhere("featured", true)
	}).
	Get(&products)

// Raw WHERE dengan parameter binding
config.DB.Table("products").WhereRaw("price > ? AND stock > ?", 50, 0).Get(&products)
```

## Select, Distinct & Pagination

```go
config.DB.Table("products").Select("id", "name", "price").Get(&products)
config.DB.Table("products").Select("category_id").Distinct().Get(&categories)

// Paginate (hitung total baris, ambil data halaman, dan buat link HTML/HTMX)
pager, err := config.DB.Table("products").OrderBy("id", "DESC").Paginate(page, 10, &products)
pager.WithBaseURL("/products")
// Di template HTML Go: {{.Pager.Links}}

// Raw expression (jangan pernah susun dari input user)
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

Join yang didukung: `Join`, `LeftJoin`, `RightJoin`.

## Agregasi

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
// Insert dengan map
err := config.DB.Table("products").Insert(map[string]any{
	"name":  "Coffee",
	"price": 2.50,
})

// Insert dan ambil last insert ID
id, err := config.DB.Table("products").InsertGetId(map[string]any{
	"name":  "Tea",
	"price": 2.00,
})

// Insert atau Update dari struct
err := config.DB.Table("products").InsertStruct(&product)
err := config.DB.Table("products").Where("id", id).UpdateStruct(&product)

// Update & Delete wajib memiliki klausa WHERE (mengembalikan ErrNoWhere jika kosong)
err := config.DB.Table("products").Where("id", id).Update(map[string]any{"price": 3.00})
err := config.DB.Table("products").Where("id", id).Delete()

// Batch Insert & Batch Update dalam satu statement SQL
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

## Transaksi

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

// Lihat SQL SELECT yang dihasilkan
sql := config.DB.Table("products").Where("price", ">", 100).OrderBy("id", "DESC").ToSQL()
```

---

Lanjut ke [Pagination](/id/guide/pagination) untuk membagi hasil query per halaman di HTML, HTMX, maupun JSON API.
