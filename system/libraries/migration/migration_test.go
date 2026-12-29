package migration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/semutdev/goigniter/system/libraries/database"
	_ "github.com/semutdev/goigniter/system/libraries/database/drivers"
)

func openTestSQLite(t *testing.T) *database.DB {
	t.Helper()
	// Use a temp file so multiple connections / transactions share state cleanly
	dbPath := filepath.Join(t.TempDir(), "mig_test.db")
	db, err := database.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestMigratorSQLFilesLifecycleAndBatches(t *testing.T) {
	db := openTestSQLite(t)
	migDir := filepath.Join(t.TempDir(), "migrations")
	if err := os.MkdirAll(migDir, 0o755); err != nil {
		t.Fatal(err)
	}

	m1 := `-- +goigniter Up
CREATE TABLE users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email TEXT NOT NULL UNIQUE,
	note TEXT DEFAULT 'semi;colon'
);
INSERT INTO users (email) VALUES ('admin@test.com');

-- +goigniter Down
DROP TABLE users;
`
	m2Up := `CREATE TABLE posts (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL);`
	m2Down := `DROP TABLE posts;`

	if err := os.WriteFile(filepath.Join(migDir, "0001_create_users.sql"), []byte(m1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(migDir, "0002_create_posts.up.sql"), []byte(m2Up), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(migDir, "0002_create_posts.down.sql"), []byte(m2Down), 0o644); err != nil {
		t.Fatal(err)
	}

	migrator := New(db)
	if err := migrator.LoadDir(migDir); err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}

	// Batch 1: applies 0001 and 0002
	ran, err := migrator.Up()
	if err != nil {
		t.Fatalf("Up batch 1 failed: %v", err)
	}
	if len(ran) != 2 || ran[0] != "0001_create_users" || ran[1] != "0002_create_posts" {
		t.Fatalf("unexpected ran list: %v", ran)
	}

	// Idempotency: second Up() should apply 0 migrations
	ranAgain, err := migrator.Up()
	if err != nil || len(ranAgain) != 0 {
		t.Fatalf("expected idempotent Up(), got %v err=%v", ranAgain, err)
	}

	count, err := db.Table("users").Count()
	if err != nil || count != 1 {
		t.Fatalf("users count = %d err=%v", count, err)
	}

	// Add 0003 as Batch 2
	m3 := "-- +goigniter Up\nCREATE TABLE tags (id INTEGER PRIMARY KEY, label TEXT);\n-- +goigniter Down\nDROP TABLE tags;\n"
	if err := os.WriteFile(filepath.Join(migDir, "0003_create_tags.sql"), []byte(m3), 0o644); err != nil {
		t.Fatal(err)
	}

	migrator2 := New(db)
	if err := migrator2.LoadDir(migDir); err != nil {
		t.Fatal(err)
	}
	ranBatch2, err := migrator2.Up()
	if err != nil || len(ranBatch2) != 1 || ranBatch2[0] != "0003_create_tags" {
		t.Fatalf("Up batch 2 = %v err=%v", ranBatch2, err)
	}

	statuses, err := migrator2.Status()
	if err != nil || len(statuses) != 3 {
		t.Fatalf("Status = %+v err=%v", statuses, err)
	}
	if statuses[0].Batch != 1 || statuses[1].Batch != 1 || statuses[2].Batch != 2 {
		t.Errorf("unexpected batches: %+v", statuses)
	}

	// Rollback latest batch (batch 2 -> only 0003)
	rolled, err := migrator2.Rollback()
	if err != nil || len(rolled) != 1 || rolled[0] != "0003_create_tags" {
		t.Fatalf("Rollback batch 2 = %v err=%v", rolled, err)
	}

	// Verify 0003 is now pending while 0001 and 0002 remain applied
	statusesAfter, _ := migrator2.Status()
	if !statusesAfter[0].Applied || !statusesAfter[1].Applied || statusesAfter[2].Applied {
		t.Errorf("unexpected applied flags after rollback: %+v", statusesAfter)
	}

	// Reset all remaining migrations
	resetList, err := migrator2.Reset()
	if err != nil || len(resetList) != 2 || resetList[0] != "0002_create_posts" || resetList[1] != "0001_create_users" {
		t.Fatalf("Reset = %v err=%v", resetList, err)
	}

	// Refresh brings all 3 back up cleanly
	refreshed, err := migrator2.Refresh()
	if err != nil || len(refreshed) != 3 {
		t.Fatalf("Refresh = %v err=%v", refreshed, err)
	}
}

func TestMigratorTransactionalRollbackOnFailure(t *testing.T) {
	db := openTestSQLite(t)
	m := New(db)
	err := m.Register(Migration{
		Version: "0001",
		Name:    "broken_step",
		Up: func(tx *database.DB) error {
			if _, err := tx.Exec(`CREATE TABLE partial_table (id INTEGER PRIMARY KEY)`); err != nil {
				return err
			}
			_, err := tx.Exec(`INVALID SQL SYNTAX HERE`)
			return err
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := m.Up(); err == nil {
		t.Fatal("expected broken migration to fail")
	}

	statuses, err := m.Status()
	if err != nil {
		t.Fatal(err)
	}
	if statuses[0].Applied {
		t.Error("failed migration should not be marked applied")
	}
}
