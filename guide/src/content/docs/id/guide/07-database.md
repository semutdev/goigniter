---
title: Database
description: Konfigurasi database, driver (SQLite, MySQL, PostgreSQL), model, dan pengaturan koneksi di Goigniter.
sidebar:
  order: 7
---

Goigniter menggunakan **Query Builder** bawaan bergaya CodeIgniter 3 (`system/libraries/database`) tanpa ORM. **SQLite**, **MySQL**, dan **PostgreSQL** didukung langsung — seluruhnya pure Go (`CGO_ENABLED=0`).

## Driver yang Didukung & Konfigurasi

Atur `DB_DRIVER` dan `DB_DSN` (atau variabel `DB_*` terpisah) di `.env`:

### SQLite (Default)

```bash
DB_DRIVER=sqlite
DB_DSN=./app.db
```

### MySQL / MariaDB

```bash
DB_DRIVER=mysql
DB_DSN=root:password@tcp(127.0.0.1:3306)/myapp?charset=utf8mb4&parseTime=True&loc=Local

# Atau biarkan core.Config merakit DB_DSN otomatis dari:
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

# Atau gunakan variabel terpisah:
# DB_HOST=127.0.0.1
# DB_PORT=5432
# DB_USER=postgres
# DB_PASSWORD=password
# DB_NAME=myapp
# DB_SSLMODE=disable
```

> Pada PostgreSQL, Query Builder otomatis mengubah placeholder `?` menjadi `$1, $2, ...` (tanpa mengubah `?` di dalam literal tanda kutip) dan menambahkan `RETURNING id` pada `InsertGetId` / `InsertStructGetId`.

## Membuka Koneksi Database

Gunakan `core.Config` (`cfg.DBDriver()` dan `cfg.DBDSN()`) untuk membuka serta mendaftarkan koneksi default (`application/config/database.go`):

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
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}

	// Opsional: atur connection pool *sql.DB bawaan Go
	sqlDB := db.Conn()
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	DB = db
	database.SetDefault(db)
}
```

:::tip[Kompatibel dengan `sqlx`, `sqlc`, atau Library Lain]
`config.DB.Conn()` mengembalikan `*sql.DB` standar Go, sehingga kamu bebas mengatur connection pool atau memakainya berdampingan dengan `sqlc`, `sqlx`, maupun library Go lainnya.
:::

## Migrasi Skema Database

Kelola pembuatan dan perubahan tabel dengan sistem migrasi SQL yang terlacak (tanpa auto-migration tersembunyi dari ORM):

```bash
goigniter make:migration create_products_table
goigniter migrate
goigniter migrate:status
```

Project hasil `goigniter new` menyimpan file migrasi di `database/migrations/` dan otomatis menjalankan migrasi yang belum diterapkan saat startup lewat `migration.New(config.DB)`. Lihat panduan lengkap di [Migrations](/id/guide/migrations).

## Models (Gaya CodeIgniter 3)

Model adalah struct Go biasa yang dipetakan lewat tag `db` (atau `json`) beserta fungsi Query Builder. Kamu bisa men-generate model langsung dari CLI:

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

Aturan tag struct:
- `db:"nama_kolom"` — memetakan field struct ke kolom SQL
- `db:"nama_kolom,omitempty"` — melewati field bernilai zero pada `InsertStruct` / `UpdateStruct` (berguna agar nilai `DEFAULT` database tetap berlaku)
- `db:"-"` — mengabaikan field saat scan maupun insert/update
- Field primary key `id` bernilai `0` otomatis dilewati pada `InsertStruct` dan tidak ditimpa pada `UpdateStruct`

## Ringkasan Operasi CRUD Dasar

```go
// Ambil banyak baris
products, err := database.GetAll[models.Product](
	config.DB.Table("products").Where("price", ">", 10),
)

// Ambil satu baris
product, err := database.FirstOf[models.Product](
	config.DB.Table("products").Where("id", id),
)

// Insert map dan ambil ID baru (jalan di SQLite, MySQL, maupun PostgreSQL)
id, err := config.DB.Table("products").InsertGetId(map[string]any{
	"name":  "Coffee",
	"price": 2.50,
})

// Update & Delete (wajib memiliki WHERE; mengembalikan ErrNoWhere jika kosong)
err = config.DB.Table("products").Where("id", id).Update(map[string]any{"price": 3.00})
err = config.DB.Table("products").Where("id", id).Delete()

// Rebind raw SQL lintas database ("?" -> "$1, $2" di PostgreSQL)
q := config.DB.Rebind("SELECT * FROM products WHERE price > ? AND stock > ?")
err = config.DB.Query(q, 10, 0).Get(&products)
```

---

Lanjut ke [Query Builder](/id/guide/08-query-builder) untuk referensi lengkap method chaining SQL (`Like`, `WhereGroup`, `InsertBatch`, `UpdateBatch`, `Transactions`, dan lainnya).
