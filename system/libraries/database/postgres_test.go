package database

import (
	"os"
	"testing"

	"github.com/semutdev/goigniter/system/libraries/database/drivers"
)

func newMockPostgresDB(t *testing.T) *DB {
	t.Helper()
	drv, ok := drivers.Get("postgres")
	if !ok {
		t.Fatal("postgres driver not registered")
	}
	if _, aliasOk := drivers.Get("postgresql"); !aliasOk {
		t.Fatal("postgresql driver alias not registered")
	}
	return &DB{driver: drv}
}

func TestPostgresPlaceholderRebindingAndInsertGetId(t *testing.T) {
	pgDB := newMockPostgresDB(t)

	// 1. Complex SELECT with Where, WhereGroup, WhereBetween, WhereIn, WhereRaw (containing '?' inside string literal), Having
	sql := pgDB.Table("products").
		Select("category_id", "name").
		Where("status", "active").
		WhereRaw("note != 'what? ok?''?' AND price >= ?", 10).
		WhereGroup(func(q *Builder) {
			q.Like("name", "coffee").OrWhereBetween("stock", 5, 50)
		}).
		WhereIn("category_id", []int{1, 2}).
		GroupBy("category_id", "name").
		Having("COUNT(*) > ?", 1).
		OrderBy("name", "ASC").
		Limit(10).
		Offset(20).
		ToSQL()

	want := "SELECT category_id, name FROM products " +
		"WHERE status = $1 AND note != 'what? ok?''?' AND price >= $2 " +
		"AND (name LIKE $3 OR stock BETWEEN $4 AND $5) " +
		"AND category_id IN ($6, $7) " +
		"GROUP BY category_id, name HAVING COUNT(*) > $8 " +
		"ORDER BY name ASC LIMIT 10 OFFSET 20"

	if sql != want {
		t.Errorf("Postgres SELECT SQL:\n got: %s\nwant: %s", sql, want)
	}

	// 2. Insert & InsertGetId with RETURNING id
	insBuilder := pgDB.Table("users")
	insSQL, insArgs, returning, err := insBuilder.buildInsertGetId(map[string]any{
		"email": "pg@example.com",
		"name":  "Postgres User",
	})
	if err != nil {
		t.Fatalf("buildInsertGetId error: %v", err)
	}
	if !returning {
		t.Error("expected returning=true for postgres")
	}
	wantIns := "INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id"
	if insSQL != wantIns {
		t.Errorf("Postgres InsertGetId SQL:\n got: %s\nwant: %s", insSQL, wantIns)
	}
	if len(insArgs) != 2 || insArgs[0] != "pg@example.com" || insArgs[1] != "Postgres User" {
		t.Errorf("unexpected args: %v", insArgs)
	}

	// 3. Rebind helper preserves double-quoted identifiers containing '?'
	rawRebound := pgDB.Rebind(`UPDATE "weird?table" SET val = ?, tag = 'a?b' WHERE id = ?`)
	wantRebound := `UPDATE "weird?table" SET val = $1, tag = 'a?b' WHERE id = $2`
	if rawRebound != wantRebound {
		t.Errorf("Rebind:\n got: %s\nwant: %s", rawRebound, wantRebound)
	}
}

func TestPostgresLiveIntegrationOptional(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping live PostgreSQL test")
	}

	db, err := Open("postgres", dsn)
	if err != nil {
		t.Fatalf("Open postgres failed: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TEMP TABLE gi_pg_test (id BIGSERIAL PRIMARY KEY, name TEXT NOT NULL, score INT NOT NULL DEFAULT 0)`)
	if err != nil {
		t.Fatalf("create temp table: %v", err)
	}

	id, err := db.Table("gi_pg_test").InsertGetId(map[string]any{"name": "alpha", "score": 10})
	if err != nil || id <= 0 {
		t.Fatalf("InsertGetId: id=%d err=%v", id, err)
	}
	if err := db.Table("gi_pg_test").Where("id", id).Increment("score", 5); err != nil {
		t.Fatalf("Increment: %v", err)
	}
	row, err := db.Table("gi_pg_test").Where("id", id).FirstMap()
	if err != nil || row["score"] != int64(15) {
		t.Fatalf("FirstMap: %+v err=%v", row, err)
	}
}
