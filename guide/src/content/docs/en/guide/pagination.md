---
title: Pagination
description: Paginate Query Builder results and render HTML, HTMX, or JSON pagination in Goigniter.
sidebar:
  badge:
    text: New
    variant: tip
---

Goigniter provides a built-in pagination library (`system/libraries/pagination`) tightly integrated with the Query Builder (`Builder.Paginate` and `database.PaginateAll[T]`).

## Paginating Database Queries

Call `.Paginate(page, perPage, &dest)` on any Query Builder chain, or use the generic `database.PaginateAll[T]`:

```go
package controllers

import (
	"myapp/application/config"
	"myapp/application/models"

	"github.com/semutdev/goigniter/system/core"
	"github.com/semutdev/goigniter/system/libraries/database"
)

func (p *Products) Index() error {
	page := p.Ctx.QueryIntDefault("page", 1)

	products, pager, err := database.PaginateAll[models.Product](
		config.DB.Table("products").
			Where("is_active", true).
			OrderBy("id", "DESC"),
		page,
		12, // items per page
	)
	if err != nil {
		return err
	}

	// Set base URL for generated links (existing query params are preserved!)
	pager.WithBaseURL(p.Ctx.Request.URL.RequestURI())

	return p.Ctx.View("products/index", core.Map{
		"Products": products,
		"Pager":    pager,
	})
}
```

`Paginate` automatically runs `COUNT(*)` (including `Where`, `Join`, `GroupBy`, and `Distinct` clauses), calculates page bounds, and fetches only the requested page slice.

## Rendering Links in HTML Templates

Call `{{.Pager.Links}}` inside your Go `html/template`. It returns a safe `template.HTML` navigation block (with all URLs and attributes properly HTML-escaped) and automatically renders nothing when all items fit on a single page (`LastPage <= 1`):

```html
<table class="table">
    {{range .Products}}
    <tr>
        <td>{{.ID}}</td>
        <td>{{.Name}}</td>
    </tr>
    {{end}}
</table>

{{.Pager.Links}}
```

Generated HTML structure:

```html
<nav class="pagination" aria-label="Pagination">
  <a href="/products?page=1" class="pagination-link pagination-prev">Previous</a>
  <a href="/products?page=1" class="pagination-link">1</a>
  <span class="pagination-link active" aria-current="page">2</span>
  <a href="/products?page=3" class="pagination-link">3</a>
  <span class="pagination-ellipsis">&hellip;</span>
  <a href="/products?page=10" class="pagination-link">10</a>
  <a href="/products?page=3" class="pagination-link pagination-next">Next</a>
</nav>
```

### Progressive Enhancement with HTMX

Chain `.WithHTMX("#target-selector")` to add `hx-get`, `hx-target`, and `hx-push-url="true"` to every generated link:

```go
pager.WithBaseURL("/admin/users").WithHTMX("#users-container")
```

## JSON API Pagination Metadata

`*pagination.Result` has clean `json` tags ready to serialize directly in API responses:

```go
app.GET("/api/products", func(c *core.Context) error {
	page := c.QueryIntDefault("page", 1)
	perPage := c.QueryIntDefault("per_page", 15)

	products, pager, err := database.PaginateAll[models.Product](
		config.DB.Table("products").OrderBy("id", "DESC"),
		page,
		perPage,
	)
	if err != nil {
		return err
	}

	return c.JSON(200, core.Map{
		"data": products,
		"meta": pager,
	})
})
```

JSON output:

```json
{
  "data": [ ... ],
  "meta": {
    "total": 42,
    "per_page": 15,
    "current_page": 2,
    "last_page": 3,
    "from": 16,
    "to": 30,
    "has_prev": true,
    "has_next": true,
    "prev_page": 1,
    "next_page": 3
  }
}
```

## Standalone Usage (Without Query Builder)

You can also construct a `*pagination.Result` directly for custom data sources or external APIs:

```go
import "github.com/semutdev/goigniter/system/libraries/pagination"

pager := pagination.New(pagination.Config{
	Page:       page,
	PerPage:    20,
	TotalRows:  totalCount,
	BaseURL:    "/search?q=coffee",
	PageParam:  "page", // optional, defaults to "page"
	Window:     2,      // pages shown around current page
	HTMXTarget: "#results",
})
```

---

Next: [Helpers](/en/guide/09-helpers) for template and code utility functions.
