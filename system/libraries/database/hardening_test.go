package database

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestFirstWithOffsetOnly(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	db.Table("users").InsertBatch([]map[string]any{
		{"name": "First", "email": "first@test.com"},
		{"name": "Second", "email": "second@test.com"},
		{"name": "Third", "email": "third@test.com"},
	})

	var user User
	if err := db.Table("users").OrderBy("id", "ASC").Offset(1).First(&user); err != nil {
		t.Fatalf("First with Offset failed: %v", err)
	}
	if user.Name != "Second" {
		t.Errorf("got user %q, want Second", user.Name)
	}

	var rest []User
	if err := db.Table("users").OrderBy("id", "ASC").Offset(1).Get(&rest); err != nil {
		t.Fatalf("Get with Offset-only failed: %v", err)
	}
	if len(rest) != 2 {
		t.Errorf("len(rest) = %d, want 2", len(rest))
	}
}

func TestCountWithGroupByAndDistinct(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	db.Table("users").InsertBatch([]map[string]any{
		{"name": "U1", "email": "u1@test.com", "status": "active"},
		{"name": "U2", "email": "u2@test.com", "status": "active"},
		{"name": "U3", "email": "u3@test.com", "status": "inactive"},
		{"name": "U4", "email": "u4@test.com", "status": "pending"},
	})

	groupedCount, err := db.Table("users").Select("status").GroupBy("status").Count()
	if err != nil {
		t.Fatalf("Count with GroupBy failed: %v", err)
	}
	if groupedCount != 3 {
		t.Errorf("GroupBy Count = %d, want 3", groupedCount)
	}

	distinctCount, err := db.Table("users").Select("status").Distinct().Count()
	if err != nil {
		t.Fatalf("Count with Distinct failed: %v", err)
	}
	if distinctCount != 3 {
		t.Errorf("Distinct Count = %d, want 3", distinctCount)
	}
}

func TestInsertStructSkipsZeroIDAndSupportsEmbedded(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	type BaseModel struct {
		ID int64 `db:"id"`
	}
	type EmbeddedUser struct {
		BaseModel
		Name   string `db:"name"`
		Email  string `db:"email"`
		Status string `db:"status,omitempty"`
	}

	u1 := EmbeddedUser{Name: "Alice", Email: "alice@test.com"}
	u2 := EmbeddedUser{Name: "Bob", Email: "bob@test.com", Status: "pending"}

	id1, err := db.Table("users").InsertStructGetId(&u1)
	if err != nil {
		t.Fatalf("InsertStructGetId u1 failed: %v", err)
	}
	id2, err := db.Table("users").InsertStructGetId(&u2)
	if err != nil {
		t.Fatalf("InsertStructGetId u2 failed: %v", err)
	}
	if id1 != 1 || id2 != 2 {
		t.Errorf("got IDs (%d, %d), want (1, 2)", id1, id2)
	}

	got1, err := FirstOf[EmbeddedUser](db.Table("users").Where("id", id1))
	if err != nil {
		t.Fatalf("FirstOf failed: %v", err)
	}
	// Because Status had omitempty and was "", SQLite's DEFAULT 'active' should apply!
	if got1.Status != "active" {
		t.Errorf("u1 status = %q, want default 'active'", got1.Status)
	}

	got1.Name = "Alice Updated"
	if err := db.Table("users").Where("id", id1).UpdateStruct(got1); err != nil {
		t.Fatalf("UpdateStruct failed: %v", err)
	}
	after, _ := FirstOf[EmbeddedUser](db.Table("users").Where("id", id1))
	if after.Name != "Alice Updated" {
		t.Errorf("after UpdateStruct name = %q, want 'Alice Updated'", after.Name)
	}
}

func TestLikeBetweenWhereGroupAndEmptyWhereIn(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	db.Table("users").InsertBatch([]map[string]any{
		{"name": "Alpha", "email": "alpha@example.com", "status": "active"},
		{"name": "Beta", "email": "beta@company.org", "status": "inactive"},
		{"name": "Gamma", "email": "gamma@example.com", "status": "pending"},
		{"name": "Delta", "email": "delta@company.org", "status": "active"},
	})

	// Like sides
	afterList, err := GetAll[User](db.Table("users").Like("name", "Al", "after"))
	if err != nil || len(afterList) != 1 || afterList[0].Name != "Alpha" {
		t.Errorf("Like after = %+v, err=%v", afterList, err)
	}

	beforeList, err := GetAll[User](db.Table("users").Like("email", ".org", "before").OrLike("name", "Gam", "after"))
	if err != nil || len(beforeList) != 3 {
		t.Errorf("Like before + OrLike = %d rows, want 3 (err=%v)", len(beforeList), err)
	}

	notLikeList, err := GetAll[User](db.Table("users").NotLike("email", "company"))
	if err != nil || len(notLikeList) != 2 {
		t.Errorf("NotLike = %d rows, want 2 (err=%v)", len(notLikeList), err)
	}

	// Between
	betweenList, err := GetAll[User](db.Table("users").WhereBetween("id", 2, 3))
	if err != nil || len(betweenList) != 2 {
		t.Errorf("WhereBetween = %d rows, want 2 (err=%v)", len(betweenList), err)
	}
	notBetweenList, err := GetAll[User](db.Table("users").WhereNotBetween("id", 2, 3))
	if err != nil || len(notBetweenList) != 2 {
		t.Errorf("WhereNotBetween = %d rows, want 2 (err=%v)", len(notBetweenList), err)
	}

	// WhereGroup: status = 'active' AND (email LIKE '%.org' OR name = 'Alpha')
	grouped, err := GetAll[User](
		db.Table("users").
			Where("status", "active").
			WhereGroup(func(q *Builder) {
				q.Like("email", ".org", "before").OrWhere("name", "Alpha")
			}),
	)
	if err != nil || len(grouped) != 2 {
		t.Errorf("WhereGroup = %d rows, want 2 (err=%v)", len(grouped), err)
	}

	// Empty WhereIn / WhereNotIn
	emptyIn, err := GetAll[User](db.Table("users").WhereIn("id", []int{}))
	if err != nil || len(emptyIn) != 0 {
		t.Errorf("empty WhereIn = %d rows, err=%v", len(emptyIn), err)
	}
	emptyNotIn, err := GetAll[User](db.Table("users").WhereNotIn("id", []uint{}))
	if err != nil || len(emptyNotIn) != 4 {
		t.Errorf("empty WhereNotIn = %d rows, want 4 (err=%v)", len(emptyNotIn), err)
	}
}

func TestUpdateBatchIncrementDecrementExists(t *testing.T) {
	db, err := Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE products (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			stock INTEGER NOT NULL DEFAULT 0
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	if err := db.Table("products").InsertBatch([]map[string]any{
		{"name": "Coffee", "stock": 10},
		{"name": "Tea", "stock": 20},
		{"name": "Milk", "stock": 5},
	}); err != nil {
		t.Fatalf("InsertBatch failed: %v", err)
	}

	// UpdateBatch
	err = db.Table("products").UpdateBatch([]map[string]any{
		{"id": 1, "stock": 15, "name": "Arabica Coffee"},
		{"id": 2, "stock": 25},
	}, "id")
	if err != nil {
		t.Fatalf("UpdateBatch failed: %v", err)
	}

	// Increment & Decrement
	if err := db.Table("products").Increment("stock"); !errors.Is(err, ErrNoWhere) {
		t.Errorf("Increment without WHERE should return ErrNoWhere, got %v", err)
	}
	if err := db.Table("products").Where("id", 1).Increment("stock", 5); err != nil {
		t.Fatalf("Increment failed: %v", err)
	}
	if err := db.Table("products").Where("id", 2).Decrement("stock", 3); err != nil {
		t.Fatalf("Decrement failed: %v", err)
	}

	p1, err := db.Table("products").Where("id", 1).FirstMap()
	if err != nil {
		t.Fatal(err)
	}
	if p1["name"] != "Arabica Coffee" || p1["stock"] != int64(20) {
		t.Errorf("p1 = %+v, want name='Arabica Coffee' stock=20", p1)
	}

	p2, _ := db.Table("products").Where("id", 2).FirstMap()
	if p2["stock"] != int64(22) {
		t.Errorf("p2 stock = %v, want 22", p2["stock"])
	}

	exists, err := db.Table("products").Where("name", "Milk").Exists()
	if err != nil || !exists {
		t.Errorf("Exists(Milk) = %v, err=%v", exists, err)
	}
	notExists, err := db.Table("products").Where("name", "Unknown").Exists()
	if err != nil || notExists {
		t.Errorf("Exists(Unknown) = %v, err=%v", notExists, err)
	}

	_, err = FirstOf[User](db.Table("products").Where("name", "Unknown"))
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("FirstOf missing row = %v, want sql.ErrNoRows", err)
	}
}

func TestConcurrentDBErrorAndQueries(t *testing.T) {
	dir := t.TempDir()
	db, err := Open("sqlite", dir+"/concurrent.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE items (id INTEGER PRIMARY KEY AUTOINCREMENT, code TEXT UNIQUE)`)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Table("items").Insert(map[string]any{"code": "dup"})

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				// Trigger unique constraint failure -> writes lastError
				_ = db.Table("items").Insert(map[string]any{"code": "dup"})
			} else {
				_, _ = db.Table("items").Count()
				_ = db.Error()
			}
			_ = fmt.Sprintf("%v", db.Error())
		}(i)
	}
	wg.Wait()
}
