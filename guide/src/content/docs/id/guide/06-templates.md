---
title: Template Engine
description: Rendering template HTML, layout, dan partial di Goigniter.
sidebar:
  order: 6
---

Goigniter menggunakan `html/template` bawaan Go dengan fitur global cross-file parsing, hot reload saat development, serta fungsi helper template siap pakai (`helpers.AllTemplateFuncs()`).

## Memuat & Merender View

Muat direktori view di `main.go`:

```go
if err := app.LoadTemplatesWithFuncs("./application/views", cfg.Debug(), helpers.AllTemplateFuncs()); err != nil {
	log.Fatalf("Gagal memuat template: %v", err)
}
```

Render view dari controller atau route handler:

```go
func (w *Welcome) Index() error {
	return w.Ctx.View("welcome", core.Map{
		"Title": "Selamat Datang di GoIgniter",
	})
}
```

Kode di atas merender `application/views/welcome.html` (status HTTP 200). Gunakan `c.ViewWithCode(code, name, data)` untuk status HTTP tertentu (mis. `404` atau `422`), atau `c.Render(name, data)` untuk merender partial menjadi `string`.

## Partials & Layouts

Seluruh file di `application/views/` diparsing secara global sehingga partial lintas folder dapat langsung dipanggil dengan `{{template "..." .}}`:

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
<html lang="id">
{{template "_header" .}}
<body>
    <h1>{{.Title}}</h1>
    <p>Halo, {{ default "Tamu" .User.FullName }}!</p>
</body>
</html>
```

## Fungsi Helper Bawaan di Template

Saat memakai `helpers.AllTemplateFuncs()`, fungsi berikut bisa langsung dipanggil di dalam `{{ ... }}`:

| Fungsi | Contoh | Keterangan |
|---|---|---|
| `base_url` | `{{ base_url "/static/app.js" }}` | `http://localhost:8080/static/app.js` |
| `site_url` | `{{ site_url "/users/edit/5" }}` | `http://localhost:8080/users/edit/5` |
| `asset_url` | `{{ asset_url "img/logo.png" }}` | `http://localhost:8080/public/img/logo.png` |
| `upper` / `lower` | `{{ upper .Code }}` | Mengubah huruf menjadi kapital / kecil |
| `title` | `{{ title .Role }}` | Kapitalisasi awal kata (`admin` → `Admin`) |
| `trim` | `{{ trim .Input }}` | Menghapus spasi di awal & akhir teks |
| `contains` | `{{ if contains .Email "@company.com" }}` | Mengecek kemunculan substring |
| `replace` | `{{ replace .Slug "-" " " }}` | Mengganti seluruh kemunculan teks |
| `default` | `{{ default "-" .Phone }}` | Nilai cadangan jika kosong/`nil`/`0` |
| `safe` | `{{ safe .TrustedHTML }}` | Menandai string sebagai `template.HTML` (jangan dipakai untuk input user mentah!) |
| `eq` / `ne` | `{{ if eq .Role "admin" }}` | Perbandingan sama dengan / tidak sama dengan |

---

Lanjut ke [Database](/id/guide/07-database) untuk koneksi SQLite, MySQL, dan PostgreSQL.
