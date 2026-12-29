---
title: Pagination
description: Membagi hasil Query Builder per halaman dan merender link HTML, HTMX, maupun metadata JSON di Goigniter.
sidebar:
  badge:
    text: Baru
    variant: tip
---

Goigniter menyediakan library pagination bawaan (`system/libraries/pagination`) yang terintegrasi langsung dengan Query Builder (`Builder.Paginate` dan `database.PaginateAll[T]`).

## Pagination dengan Query Builder

Panggil `.Paginate(page, perPage, &dest)` pada chain Query Builder, atau gunakan helper generic `database.PaginateAll[T]`:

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
		12, // jumlah baris per halaman
	)
	if err != nil {
		return err
	}

	// Set base URL link halaman (query filter lain seperti ?q=... tetap dipertahankan!)
	pager.WithBaseURL(p.Ctx.Request.URL.RequestURI())

	return p.Ctx.View("products/index", core.Map{
		"Products": products,
		"Pager":    pager,
	})
}
```

`Paginate` otomatis menghitung total baris dengan `COUNT(*)` (termasuk saat memakai `Where`, `Join`, `GroupBy`, atau `Distinct`), menghitung batas halaman, lalu mengambil potongan data halaman yang diminta.

## Merender Link di Template HTML

Gunakan `{{.Pager.Links}}` di dalam `html/template`. Method ini mengembalikan `template.HTML` dengan URL dan atribut yang sudah di-escape aman dari XSS, serta otomatis kosong apabila total data tidak lebih dari 1 halaman (`LastPage <= 1`):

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

Struktur HTML yang dihasilkan:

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

### Integrasi dengan HTMX

Tambahkan `.WithHTMX("#selector-target")` agar setiap link halaman otomatis dilengkapi atribut `hx-get`, `hx-target`, dan `hx-push-url="true"`:

```go
pager.WithBaseURL("/admin/users").WithHTMX("#users-container")
```

## Metadata Pagination untuk JSON API

`*pagination.Result` sudah memiliki tag `json` rapi sehingga bisa langsung dikirim pada response API:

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

Hasil JSON:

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

## Pemakaian Mandiri (Tanpa Query Builder)

Kamu juga bisa membuat `*pagination.Result` langsung untuk slice di memori atau data dari API eksternal:

```go
import "github.com/semutdev/goigniter/system/libraries/pagination"

pager := pagination.New(pagination.Config{
	Page:       page,
	PerPage:    20,
	TotalRows:  totalCount,
	BaseURL:    "/search?q=kopi",
	PageParam:  "page", // opsional, default "page"
	Window:     2,      // jumlah nomor halaman di kiri/kanan halaman aktif
	HTMXTarget: "#results",
})
```

---

Lanjut ke [Helpers](/id/guide/09-helpers) untuk fungsi utilitas di template dan kode Go.
