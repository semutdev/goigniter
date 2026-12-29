package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMakeAndMigrateCLICommands(t *testing.T) {
	dir, err := Scaffold(Options{Name: "cli-demo", Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer

	// 1. migrate:status starts with 0001 Pending
	if err := run([]string{"migrate:status", "--cwd", dir}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("migrate:status failed: %v", err)
	}
	if !strings.Contains(out.String(), "Pending") || !strings.Contains(out.String(), "0001_create_initial_tables") {
		t.Errorf("unexpected initial migrate:status:\n%s", out.String())
	}

	// 2. make:migration create_products_table
	out.Reset()
	if err := run([]string{"make:migration", "create_products_table", "--cwd", dir}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("make:migration failed: %v", err)
	}
	if !strings.Contains(out.String(), "Created migration: database/migrations/") {
		t.Errorf("unexpected make:migration output: %s", out.String())
	}

	// 3. migrate applies both 0001 and create_products_table in batch 1
	out.Reset()
	if err := run([]string{"migrate", "--cwd", dir}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("migrate failed: %v", err)
	}
	if !strings.Contains(out.String(), "0001_create_initial_tables") || !strings.Contains(out.String(), "create_products_table") {
		t.Errorf("unexpected migrate output:\n%s", out.String())
	}

	// Idempotent second run
	out.Reset()
	if err := run([]string{"migrate", "--cwd", dir}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("second migrate failed: %v", err)
	}
	if !strings.Contains(out.String(), "Nothing to migrate") {
		t.Errorf("expected Nothing to migrate, got:\n%s", out.String())
	}

	// 4. migrate:rollback --steps=1 rolls back only create_products_table
	out.Reset()
	if err := run([]string{"migrate:rollback", "--steps=1", "--cwd", dir}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("migrate:rollback --steps=1 failed: %v", err)
	}
	if !strings.Contains(out.String(), "create_products_table") || strings.Contains(out.String(), "0001_create_initial_tables") {
		t.Errorf("unexpected partial rollback output:\n%s", out.String())
	}

	// 5. migrate:reset rolls back remaining 0001
	out.Reset()
	if err := run([]string{"migrate:reset", "--cwd", dir}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("migrate:reset failed: %v", err)
	}
	if !strings.Contains(out.String(), "0001_create_initial_tables") {
		t.Errorf("unexpected migrate:reset output:\n%s", out.String())
	}

	// 6. make:controller & make:model (+ duplicate rejection without --force)
	out.Reset()
	if err := run([]string{"make:controller", "Products", "--cwd", dir}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("make:controller Products failed: %v", err)
	}
	if err := run([]string{"make:controller", "Products", "--cwd", dir}, strings.NewReader(""), &out); err == nil {
		t.Error("duplicate make:controller without --force should fail")
	}
	if err := run([]string{"make:controller", "Products", "--force", "--cwd", dir}, strings.NewReader(""), &out); err != nil {
		t.Errorf("make:controller --force failed: %v", err)
	}
	if err := run([]string{"make:controller", "admin/reports", "--cwd", dir}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("make:controller admin/reports failed: %v", err)
	}
	if err := run([]string{"make:model", "Category", "--cwd", dir}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("make:model Category failed: %v", err)
	}

	modelRaw, err := os.ReadFile(filepath.Join(dir, "application", "models", "category.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(modelRaw), "func PaginateCategories(") || !strings.Contains(string(modelRaw), `"categories"`) {
		t.Errorf("expected pluralized PaginateCategories in model:\n%s", modelRaw)
	}
}
