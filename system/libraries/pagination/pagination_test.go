package pagination

import (
	"strings"
	"testing"
)

func TestNewMetadataCalculations(t *testing.T) {
	r := New(Config{
		Page:      2,
		PerPage:   10,
		TotalRows: 35,
		BaseURL:   "/admin/users?role=admin",
	})

	if r.LastPage != 4 {
		t.Errorf("LastPage = %d, want 4", r.LastPage)
	}
	if r.Offset != 10 || r.From != 11 || r.To != 20 {
		t.Errorf("Offset/From/To = %d/%d/%d, want 10/11/20", r.Offset, r.From, r.To)
	}
	if !r.HasPrev || !r.HasNext || r.PrevPage != 1 || r.NextPage != 3 {
		t.Errorf("Prev/Next mismatch: %+v", r)
	}

	gotURL := r.PageURL(3)
	if gotURL != "/admin/users?page=3&role=admin" {
		t.Errorf("PageURL(3) = %q, want /admin/users?page=3&role=admin", gotURL)
	}

	// Empty dataset
	empty := New(Config{Page: 0, PerPage: 0, TotalRows: 0})
	if empty.CurrentPage != 1 || empty.PerPage != DefaultPerPage || empty.LastPage != 1 {
		t.Errorf("empty defaults wrong: %+v", empty)
	}
	if empty.From != 0 || empty.To != 0 || empty.HasPrev || empty.HasNext {
		t.Errorf("empty bounds wrong: %+v", empty)
	}
	if empty.CreateLinks() != "" {
		t.Errorf("single page should return empty links, got %q", empty.CreateLinks())
	}
}

func TestPagesWindowAndEllipsis(t *testing.T) {
	r := New(Config{Page: 10, PerPage: 10, TotalRows: 200, Window: 1})
	want := []int{1, 0, 9, 10, 11, 0, 20}
	got := r.Pages()
	if len(got) != len(want) {
		t.Fatalf("Pages() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Pages()[%d] = %d, want %d (full: %v)", i, got[i], want[i], got)
		}
	}
}

func TestCreateLinksAndHTMXEscaping(t *testing.T) {
	r := New(Config{
		Page:      2,
		PerPage:   5,
		TotalRows: 12,
		BaseURL:   `/items?q=a"b`,
	}).WithHTMX(`#list"<script>`)

	htmlOut := string(r.Links())
	if !strings.Contains(htmlOut, `<nav class="pagination"`) {
		t.Errorf("missing nav wrapper: %s", htmlOut)
	}
	if !strings.Contains(htmlOut, `aria-current="page">2</span>`) {
		t.Errorf("missing active page 2: %s", htmlOut)
	}
	if !strings.Contains(htmlOut, `hx-get=`) || !strings.Contains(htmlOut, `hx-target="#list&#34;&lt;script&gt;"`) {
		t.Errorf("HTMX target not properly escaped: %s", htmlOut)
	}
	if strings.Contains(htmlOut, `<script>`) {
		t.Errorf("unescaped script tag in pagination HTML: %s", htmlOut)
	}
}
