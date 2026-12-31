---
title: Template Engine
description: Rendering HTML templates, layouts, and partials in Goigniter.
sidebar:
  order: 6
---

Goigniter uses Go's `html/template` with global cross-file parsing, hot reload in development, and built-in template functions (`helpers.AllTemplateFuncs()`).

## Loading & Rendering Views

Load your views folder in `main.go`:

```go
if err := app.LoadTemplatesWithFuncs("./application/views", cfg.Debug(), helpers.AllTemplateFuncs()); err != nil {
	log.Fatalf("Failed to load templates: %v", err)
}
```

Render a view from any controller or route handler:

```go
func (w *Welcome) Index() error {
	return w.Ctx.View("welcome", core.Map{
		"Title": "Welcome to GoIgniter",
	})
}
```

This renders `application/views/welcome.html` (with HTTP 200). Use `c.ViewWithCode(code, name, data)` for custom status codes (e.g. `404` or `422`), or `c.Render(name, data)` to render a partial to a `string`.

## Partials & Layouts

Because Goigniter parses all templates into a shared namespace, any view can include partials across subdirectories:

```html
<!-- application/views/admin/partials/_header.html -->
{{define "_header"}}
<head>
    <meta charset="utf-8">
    <title>{{.Title}} - {{.AppName}}</title>
    <link rel="stylesheet" href='{{ base_url "/static/css/style.css" }}'>
</head>
{{end}}
```

```html
<!-- application/views/admin/dashboard.html -->
<!DOCTYPE html>
<html lang="en">
{{template "_header" .}}
<body>
    <h1>{{.Title}}</h1>
    <p>Welcome back, {{ default "Guest" .User.FullName }}!</p>
</body>
</html>
```

## Built-in Template Functions

When initialized with `helpers.AllTemplateFuncs()`, the following functions are available directly inside `{{ ... }}`:

| Function | Example | Output / Description |
|---|---|---|
| `base_url` | `{{ base_url "/static/app.js" }}` | `http://localhost:8080/static/app.js` |
| `site_url` | `{{ site_url "/users/edit/5" }}` | `http://localhost:8080/users/edit/5` |
| `asset_url` | `{{ asset_url "img/logo.png" }}` | `http://localhost:8080/public/img/logo.png` |
| `upper` / `lower` | `{{ upper .Code }}` | Uppercase / lowercase string |
| `title` | `{{ title .Role }}` | Title-cased words (`admin` → `Admin`) |
| `trim` | `{{ trim .Input }}` | Trims leading/trailing whitespace |
| `contains` | `{{ if contains .Email "@company.com" }}` | Substring check |
| `replace` | `{{ replace .Slug "-" " " }}` | Replaces all occurrences |
| `default` | `{{ default "N/A" .Phone }}` | Fallback when value is empty/`nil`/`0` |
| `safe` | `{{ safe .TrustedHTML }}` | Marks string as `template.HTML` (never pass untrusted user input!) |
| `eq` / `ne` | `{{ if eq .Role "admin" }}` | Equality / inequality comparison |

---

Next: [Database](/en/guide/07-database) for connecting to SQLite, MySQL, and PostgreSQL.
