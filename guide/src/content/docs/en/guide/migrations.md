---
title: Migrations
description: Version-controlled database schema migrations for SQLite, MySQL, and PostgreSQL in Goigniter.
sidebar:
  badge:
    text: New
    variant: tip
---

Goigniter provides a built-in database migration system (`system/libraries/migration`) that tracks schema changes in a `migrations` table with batch numbers and transactional execution across **SQLite, MySQL, and PostgreSQL**.

## Creating & Running Migrations via CLI

Generate a timestamped SQL migration file in `database/migrations/`:

```bash
goigniter make:migration create_products_table
```

This creates a single-file migration with `-- +goigniter Up` and `-- +goigniter Down` sections:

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

:::tip[Paired `.up.sql` / `.down.sql` Files Also Supported]
Prefer separate files? Naming files `20261229120000_create_products.up.sql` and `20261229120000_create_products.down.sql` works automatically too. For multi-statement triggers or stored procedures containing semicolons, wrap the statement between `-- +goigniter StatementBegin` and `-- +goigniter StatementEnd`.
:::

Apply, inspect, or roll back migrations with the CLI:

```bash
goigniter migrate
goigniter migrate:status
goigniter migrate:rollback
goigniter migrate:rollback --steps=1
goigniter migrate:reset
```

## Running Migrations from Go Code

You can run migrations on application startup from a folder on disk or an embedded `embed.FS` (great for single-binary deployments!):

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

Or load from a directory on disk (`./database/migrations`, as used in `goigniter new`):

```go
m := migration.New(config.DB)
if err := m.LoadDir("./database/migrations"); err != nil {
	return err
}
applied, err := m.Up()
```

## Programmatic Go Migrations

When a migration needs Go logic alongside SQL queries, register `migration.Migration` structs directly. Every `Up` and `Down` callback runs inside a database transaction (`tx *database.DB`):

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

Next: [Helpers](/en/guide/09-helpers) for template and code utility functions.
