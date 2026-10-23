package database

import (
	"errors"
	"testing"
)

func TestBuilderRejectsInjection(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tests := []struct {
		name  string
		build func() *Builder
		want  error
	}{
		{"order direction", func() *Builder { return db.Table("users").OrderBy("id", "asc, (SELECT 1)") }, ErrInvalidDirection},
		{"order column", func() *Builder { return db.Table("users").OrderBy("id; DROP TABLE users", "asc") }, ErrInvalidIdentifier},
		{"where operator", func() *Builder { return db.Table("users").Where("id", "= 1 OR 1=1 --", 0) }, ErrInvalidOperator},
		{"where column", func() *Builder { return db.Table("users").Where("1=1 OR id", 1) }, ErrInvalidIdentifier},
		{"where non-string column", func() *Builder { return db.Table("users").Where(1, 1) }, ErrInvalidIdentifier},
		{"where in column", func() *Builder { return db.Table("users").WhereIn("id) OR (1", []int{1}) }, ErrInvalidIdentifier},
		{"select expression", func() *Builder { return db.Table("users").Select("(SELECT password FROM admins)") }, ErrInvalidIdentifier},
		{"group by", func() *Builder { return db.Table("users").GroupBy("status, (SELECT 1)") }, ErrInvalidIdentifier},
		{"join operator", func() *Builder { return db.Table("users").Join("roles", "roles.id", "= 1 OR 1", "users.id") }, ErrInvalidOperator},
		{"table", func() *Builder { return db.Table("users WHERE 1=1 --") }, ErrInvalidIdentifier},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var users []User
			err := tt.build().Get(&users)
			if !errors.Is(err, tt.want) {
				t.Errorf("got error %v, want %v", err, tt.want)
			}
		})
	}
}

func TestBuilderRejectsUnsafeWriteColumns(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	bad := map[string]any{"name = 'x', status": "y"}
	if err := db.Table("users").Insert(bad); !errors.Is(err, ErrInvalidIdentifier) {
		t.Errorf("Insert: got %v, want ErrInvalidIdentifier", err)
	}
	if err := db.Table("users").Where("id", 1).Update(bad); !errors.Is(err, ErrInvalidIdentifier) {
		t.Errorf("Update: got %v, want ErrInvalidIdentifier", err)
	}
	if _, err := db.Table("users").Sum("id) FROM users; --"); !errors.Is(err, ErrInvalidIdentifier) {
		t.Errorf("Sum: got %v, want ErrInvalidIdentifier", err)
	}
}

func TestBuilderRefusesWriteWithoutWhere(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	db.Table("users").Insert(map[string]any{"name": "a", "email": "a@x"})

	if err := db.Table("users").Delete(); !errors.Is(err, ErrNoWhere) {
		t.Errorf("Delete: got %v, want ErrNoWhere", err)
	}
	if err := db.Table("users").Update(map[string]any{"name": "b"}); !errors.Is(err, ErrNoWhere) {
		t.Errorf("Update: got %v, want ErrNoWhere", err)
	}
	if n, _ := db.Table("users").Count(); n != 1 {
		t.Errorf("row count = %d, want 1", n)
	}
	if err := db.Table("users").WhereRaw("1 = 1").Delete(); err != nil {
		t.Errorf("explicit WhereRaw delete-all failed: %v", err)
	}
}

func TestBuilderAcceptsLegitimateInput(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	b := db.Table("users").
		Select("users.*", "users.name AS user_name", "email as e").
		Where("name", "like", "%a%").
		Where("id", "NOT  LIKE", "x").
		OrderBy("users.name", "desc").
		OrderBy("id", "")
	if b.Err() != nil {
		t.Fatalf("unexpected error: %v", b.Err())
	}
	want := "SELECT users.*, users.name AS user_name, email as e FROM users WHERE name LIKE ? AND id NOT LIKE ? ORDER BY users.name DESC, id ASC"
	if got := b.ToSQL(); got != want {
		t.Errorf("SQL:\n got %s\nwant %s", got, want)
	}

	if got := db.Table("users").SelectRaw("COUNT(*) AS total").ToSQL(); got != "SELECT COUNT(*) AS total FROM users" {
		t.Errorf("SelectRaw SQL: %s", got)
	}
}
