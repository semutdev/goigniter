---
title: CLI Tooling
description: Membuat project baru, generate controller/model/migration, dan menjalankan migrasi database lewat CLI goigniter.
sidebar:
  badge:
    text: Baru
    variant: tip
---

CLI `goigniter` memudahkan pembuatan project baru, generator file MVC harian, hingga eksekusi migrasi skema database langsung dari terminal.

## Install atau Upgrade CLI

```bash
go install github.com/semutdev/goigniter/cmd/goigniter@latest
goigniter version
```

Atau jalankan tanpa install global:

```bash
go run github.com/semutdev/goigniter/cmd/goigniter@latest help
```

## Membuat Project Baru (`new`)

```bash
# Default: pure-Go SQLite (tanpa setup server DB)
goigniter new myapp

# MySQL
goigniter new myapp --db=mysql --db-user=root --db-pass=rahasia --db-name=myapp

# PostgreSQL
goigniter new myapp --db=postgres --db-user=postgres --db-pass=rahasia --db-name=myapp
```

| Flag | Keterangan | Default |
|---|---|---|
| `--module` | Nama module Go di `go.mod` | `<name>` |
| `--db` | Driver database (`sqlite`, `mysql`, atau `postgres`) | `sqlite` |
| `--db-host` | Host database | `127.0.0.1` |
| `--db-port` | Port database | `3306` (`mysql`), `5432` (`postgres`) |
| `--db-user` | User database | `root` (`mysql`), `postgres` (`postgres`) |
| `--db-pass` | Password database | *(kosong)* |
| `--db-name` | Nama database | `<name>` (`-` otomatis diubah ke `_`) |
| `--skip-tidy` | Lewati eksekusi otomatis `go mod tidy` | `false` |

## Generator Kode (`make:*`)

Jalankan perintah berikut dari root folder project kamu:

### `make:controller`

Membuat file controller yang meng-embed `core.Controller` dan terdaftar otomatis lewat `core.Register(...)`:

```bash
# Menghasilkan application/controllers/products.go (route /products)
goigniter make:controller Products

# Nested prefix: menghasilkan application/controllers/admin/orders.go (route /admin/orders)
goigniter make:controller admin/orders
```

> Jika kamu membuat sub-folder controller baru (misalnya `application/controllers/api`), tambahkan `_ "<nama-module>/application/controllers/api"` di `main.go` agar `init()` mendaftarkan route-nya.

### `make:model`

Membuat struct Go biasa beserta fungsi Query Builder + Pagination bergaya CodeIgniter 3 di `application/models/`:

```bash
# Menghasilkan application/models/product.go (FindProductByID, PaginateProducts, CreateProduct, UpdateProduct, DeleteProduct)
goigniter make:model Product
```

### `make:migration`

Membuat file SQL migration ber-timestamp di `database/migrations/` sesuai `DB_DRIVER` di `.env`:

```bash
# Otomatis mengisi template CREATE TABLE / DROP TABLE jika diawali create_<tabel>
goigniter make:migration create_products_table

# Template Up / Down kosong untuk perubahan skema kustom
goigniter make:migration add_sku_to_products
```

Tambahkan `--force` pada `make:controller` atau `make:model` jika ingin menimpa file yang sudah ada.

## Perintah Migrasi Database (`migrate*`)

```bash
# Jalankan semua migrasi yang belum diterapkan
goigniter migrate

# Lihat daftar status migrasi beserta nomor batch
goigniter migrate:status

# Batalkan batch terakhir (atau --steps=1 untuk 1 file terakhir)
goigniter migrate:rollback
goigniter migrate:rollback --steps=1

# Batalkan seluruh migrasi
goigniter migrate:reset
```

Opsi tambahan untuk seluruh perintah `migrate*`:
- `--dir` — direktori file migrasi (default `./database/migrations`)
- `--env` — lokasi file `.env` (default `./.env`)

---

Lanjut ke [Routing](/id/guide/03-routing) untuk mempelajari cara mendefinisikan route.
