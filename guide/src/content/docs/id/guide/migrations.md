---
title: Migrations
description: Manajemen perubahan skema database terlacak untuk SQLite, MySQL, dan PostgreSQL di Goigniter.
sidebar:
  badge:
    text: Baru
    variant: tip
---

Goigniter menyediakan sistem migrasi database bawaan (`system/libraries/migration`) yang mencatat riwayat perubahan skema di tabel `migrations` lengkap dengan nomor batch dan eksekusi transaksional untuk **SQLite, MySQL, dan PostgreSQL**.

## Membuat & Menjalankan Migrasi lewat CLI

Generate file SQL migration ber-timestamp di `database/migrations/`:

```bash
goigniter make:migration create_products_table
```

Perintah di atas menghasilkan file SQL dengan penanda `-- +goigniter Up` dan `-- +goigniter Down`:

```sql
-- +goigniter Up
CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    price REAL NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0
);

-- +goigniter Down
DROP TABLE IF EXISTS products;
```

:::tip[Mendukung Format Pasangan `.up.sql` / `.down.sql`]
Lebih suka file terpisah? Penamaan `20261229120000_create_products.up.sql` dan `20261229120000_create_products.down.sql` juga langsung dikenali. Untuk trigger atau fungsi SQL yang mengandung titik koma internal, bungkus dengan `-- +goigniter StatementBegin` dan `-- +goigniter StatementEnd`.
:::

Jalankan, cek status, atau batalkan migrasi dari terminal:

```bash
goigniter migrate
goigniter migrate:status
goigniter migrate:rollback
goigniter migrate:rollback --steps=1
goigniter migrate:reset
```

## Menjalankan Migrasi dari Kode Go

Migrasi bisa dijalankan saat aplikasi start baik dari folder disk maupun `embed.FS` (sangat praktis untuk deploy single binary!):

```go
package database

import (
	"embed"

	"github.com/semutdev/goigniter/system/libraries/database"
	"github.com/semutdev/goigniter/system/libraries/migration"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

func Migrate(db *database.DB) error {
	m := migration.New(db)
	if err := m.LoadFS(migrationFS, "migrations"); err != nil {
		return err
	}
	_, err := m.Up()
	return err
}
```

Atau baca langsung dari folder `./database/migrations` (seperti bawaan `goigniter new`):

```go
m := migration.New(config.DB)
if err := m.LoadDir("./database/migrations"); err != nil {
	return err
}
applied, err := m.Up()
```

## Migrasi Programatik di Go

Jika migrasi membutuhkan logika kode Go, daftarkan struct `migration.Migration`. Setiap fungsi `Up` dan `Down` otomatis dijalankan di dalam transaksi database (`tx *database.DB`):

```go
m := migration.New(config.DB)
err := m.Register(migration.Migration{
	Version: "20261229153000",
	Name:    "normalize_user_emails",
	Up: func(tx *database.DB) error {
		_, err := tx.Exec(`UPDATE users SET email = LOWER(TRIM(email))`)
		return err
	},
	Down: func(tx *database.DB) error {
		return nil
	},
})
```

---

Lanjut ke [Helpers](/id/guide/09-helpers) untuk fungsi utilitas di template dan kode Go.
