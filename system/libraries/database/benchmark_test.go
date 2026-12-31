package database

import (
	"testing"

	"github.com/semutdev/goigniter/system/libraries/database/drivers"
)

func BenchmarkBuilderSelectToSQL(b *testing.B) {
	sqliteDrv, _ := drivers.Get("sqlite")
	db := &DB{driver: sqliteDrv}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = db.Table("products").
			Select("id", "name", "price").
			Where("status", "active").
			WhereGroup(func(q *Builder) {
				q.Like("name", "coffee").OrWhereBetween("price", 10, 50)
			}).
			OrderBy("id", "DESC").
			Limit(20).
			ToSQL()
	}
}

func BenchmarkBuilderPostgresRebind(b *testing.B) {
	pgDrv, _ := drivers.Get("postgres")
	db := &DB{driver: pgDrv}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = db.Table("products").
			Where("status", "active").
			WhereIn("category_id", []int{1, 2, 3, 4}).
			WhereBetween("price", 10, 100).
			ToSQL()
	}
}

func BenchmarkBuilderSQLiteSelect(b *testing.B) {
	db, err := Open("sqlite", ":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()

	_, _ = db.Exec(`CREATE TABLE bench_users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, email TEXT, status TEXT)`)
	_ = db.Table("bench_users").InsertBatch([]map[string]any{
		{"name": "Alice", "email": "alice@test.com", "status": "active"},
		{"name": "Bob", "email": "bob@test.com", "status": "active"},
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var rows []User
		if err := db.Table("bench_users").Where("status", "active").Get(&rows); err != nil {
			b.Fatal(err)
		}
	}
}
