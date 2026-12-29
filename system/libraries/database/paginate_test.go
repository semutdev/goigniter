package database

import (
	"fmt"
	"strings"
	"testing"
)

func TestBuilderPaginate(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	rows := make([]map[string]any, 0, 23)
	for i := 1; i <= 23; i++ {
		status := "active"
		if i%5 == 0 {
			status = "inactive"
		}
		rows = append(rows, map[string]any{
			"name":   fmt.Sprintf("User %02d", i),
			"email":  fmt.Sprintf("user%02d@test.com", i),
			"status": status,
		})
	}
	if err := db.Table("users").InsertBatch(rows); err != nil {
		t.Fatalf("InsertBatch failed: %v", err)
	}

	// 19 active users across pages of 5 -> 4 pages (5, 5, 5, 4)
	users, meta, err := PaginateAll[User](
		db.Table("users").Where("status", "active").OrderBy("id", "ASC"),
		4,
		5,
	)
	if err != nil {
		t.Fatalf("PaginateAll failed: %v", err)
	}

	if meta.Total != 19 || meta.LastPage != 4 || meta.CurrentPage != 4 {
		t.Errorf("unexpected meta: %+v", meta)
	}
	if meta.From != 16 || meta.To != 19 || !meta.HasPrev || meta.HasNext {
		t.Errorf("unexpected bounds/flags: %+v", meta)
	}
	if len(users) != 4 {
		t.Errorf("len(users) on page 4 = %d, want 4", len(users))
	}

	links := string(meta.WithBaseURL("/admin/users?status=active").Links())
	if !strings.Contains(links, "/admin/users?page=3&amp;status=active") {
		t.Errorf("expected escaped prev link in %s", links)
	}
}
