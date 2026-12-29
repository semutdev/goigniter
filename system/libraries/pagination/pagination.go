// Package pagination provides pagination metadata calculation and HTML/HTMX link rendering.
package pagination

import (
	"fmt"
	"html"
	"html/template"
	"net/url"
	"strconv"
	"strings"
)

// DefaultPerPage is used when PerPage <= 0.
const DefaultPerPage = 10

// Config holds settings for creating a pagination Result.
type Config struct {
	Page       int
	PerPage    int
	TotalRows  int64
	BaseURL    string
	PageParam  string // defaults to "page"
	Window     int    // pages shown on each side of CurrentPage; defaults to 2
	HTMXTarget string // optional CSS selector for hx-target
}

// Result contains pagination metadata (ready for JSON serialization) and HTML rendering helpers.
type Result struct {
	Total       int64 `json:"total"`
	PerPage     int   `json:"per_page"`
	CurrentPage int   `json:"current_page"`
	LastPage    int   `json:"last_page"`
	From        int64 `json:"from"`
	To          int64 `json:"to"`
	HasPrev     bool  `json:"has_prev"`
	HasNext     bool  `json:"has_next"`
	PrevPage    int   `json:"prev_page"`
	NextPage    int   `json:"next_page"`

	Offset     int    `json:"-"`
	BaseURL    string `json:"-"`
	PageParam  string `json:"-"`
	Window     int    `json:"-"`
	HTMXTarget string `json:"-"`
}

// New calculates pagination metadata from cfg.
func New(cfg Config) *Result {
	perPage := cfg.PerPage
	if perPage <= 0 {
		perPage = DefaultPerPage
	}

	page := cfg.Page
	if page < 1 {
		page = 1
	}

	total := cfg.TotalRows
	if total < 0 {
		total = 0
	}

	lastPage := 1
	if total > 0 {
		lastPage = int((total + int64(perPage) - 1) / int64(perPage))
	}

	offset := (page - 1) * perPage

	var from, to int64
	if total > 0 && int64(offset) < total {
		from = int64(offset) + 1
		to = int64(offset + perPage)
		if to > total {
			to = total
		}
	}

	hasPrev := page > 1
	hasNext := page < lastPage
	prevPage := 1
	if hasPrev {
		prevPage = page - 1
	}
	nextPage := lastPage
	if hasNext {
		nextPage = page + 1
	}

	pageParam := strings.TrimSpace(cfg.PageParam)
	if pageParam == "" {
		pageParam = "page"
	}
	window := cfg.Window
	if window <= 0 {
		window = 2
	}

	return &Result{
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
		HasPrev:     hasPrev,
		HasNext:     hasNext,
		PrevPage:    prevPage,
		NextPage:    nextPage,
		Offset:      offset,
		BaseURL:     cfg.BaseURL,
		PageParam:   pageParam,
		Window:      window,
		HTMXTarget:  cfg.HTMXTarget,
	}
}

// WithBaseURL sets BaseURL and returns r for fluent chaining.
func (r *Result) WithBaseURL(baseURL string) *Result {
	r.BaseURL = baseURL
	return r
}

// WithHTMX configures HTMX progressive enhancement attributes (hx-get, hx-target, hx-push-url).
func (r *Result) WithHTMX(target string) *Result {
	r.HTMXTarget = target
	return r
}

// PageURL builds the URL for the given page number, preserving existing query parameters on BaseURL.
func (r *Result) PageURL(page int) string {
	if page < 1 {
		page = 1
	}
	param := r.PageParam
	if param == "" {
		param = "page"
	}

	if r.BaseURL == "" {
		q := url.Values{}
		q.Set(param, strconv.Itoa(page))
		return "?" + q.Encode()
	}

	parsed, err := url.Parse(r.BaseURL)
	if err != nil {
		sep := "?"
		if strings.Contains(r.BaseURL, "?") {
			sep = "&"
		}
		return fmt.Sprintf("%s%s%s=%d", r.BaseURL, sep, url.QueryEscape(param), page)
	}

	q := parsed.Query()
	q.Set(param, strconv.Itoa(page))
	parsed.RawQuery = q.Encode()
	return parsed.String()
}

// Pages returns page numbers to display, using 0 to represent an ellipsis ("...").
func (r *Result) Pages() []int {
	if r.LastPage <= 1 {
		if r.LastPage == 1 {
			return []int{1}
		}
		return nil
	}

	win := r.Window
	if win <= 0 {
		win = 2
	}

	var pages []int
	prevAdded := 0
	for p := 1; p <= r.LastPage; p++ {
		if p == 1 || p == r.LastPage || (p >= r.CurrentPage-win && p <= r.CurrentPage+win) {
			if prevAdded > 0 && p-prevAdded > 1 {
				if p-prevAdded == 2 {
					pages = append(pages, prevAdded+1)
				} else {
					pages = append(pages, 0)
				}
			}
			pages = append(pages, p)
			prevAdded = p
		}
	}
	return pages
}

// CreateLinks returns the rendered HTML pagination navigation bar as a string
// (CodeIgniter 3 naming). Returns an empty string when LastPage <= 1.
func (r *Result) CreateLinks() string {
	if r == nil || r.LastPage <= 1 {
		return ""
	}

	var b strings.Builder
	b.WriteString(`<nav class="pagination" aria-label="Pagination">`)

	if r.HasPrev {
		b.WriteString(r.renderAnchor(r.PrevPage, "Previous", "pagination-link pagination-prev", false))
	} else {
		b.WriteString(`<span class="pagination-link pagination-prev disabled" aria-disabled="true">Previous</span>`)
	}

	for _, p := range r.Pages() {
		if p == 0 {
			b.WriteString(`<span class="pagination-ellipsis">&hellip;</span>`)
			continue
		}
		label := strconv.Itoa(p)
		if p == r.CurrentPage {
			b.WriteString(fmt.Sprintf(`<span class="pagination-link active" aria-current="page">%s</span>`, label))
		} else {
			b.WriteString(r.renderAnchor(p, label, "pagination-link", false))
		}
	}

	if r.HasNext {
		b.WriteString(r.renderAnchor(r.NextPage, "Next", "pagination-link pagination-next", false))
	} else {
		b.WriteString(`<span class="pagination-link pagination-next disabled" aria-disabled="true">Next</span>`)
	}

	b.WriteString(`</nav>`)
	return b.String()
}

// Links returns CreateLinks() as template.HTML so Go templates can render `{{.Pager.Links}}` safely.
func (r *Result) Links() template.HTML {
	return template.HTML(r.CreateLinks())
}

func (r *Result) renderAnchor(page int, label, class string, current bool) string {
	href := html.EscapeString(r.PageURL(page))
	escapedLabel := html.EscapeString(label)
	escapedClass := html.EscapeString(class)

	var extra strings.Builder
	if current {
		extra.WriteString(` aria-current="page"`)
	}
	if r.HTMXTarget != "" {
		extra.WriteString(fmt.Sprintf(` hx-get="%s" hx-target="%s" hx-push-url="true"`,
			href, html.EscapeString(r.HTMXTarget)))
	}

	return fmt.Sprintf(`<a href="%s" class="%s"%s>%s</a>`, href, escapedClass, extra.String(), escapedLabel)
}
