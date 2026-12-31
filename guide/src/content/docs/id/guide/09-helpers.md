---
title: Helpers, Sessions & CSRF
description: URL helper, session cookie terenkripsi, flash message, token CSRF, dan utilitas debug di Goigniter.
sidebar:
  order: 9
---

Halaman ini membahas paket utilitas harian di Goigniter: `system/helpers`, `system/libraries/session`, dan helper CSRF di `system/middleware`.

## URL & Template Helpers (`system/helpers`)

Inisialisasi base URL saat aplikasi start:

```go
import "github.com/semutdev/goigniter/system/helpers"

helpers.Init(cfg.AppURL())

home := helpers.BaseURL()                     // "http://localhost:8080"
edit := helpers.SiteURL("/users/edit/5")      // "http://localhost:8080/users/edit/5"
logo := helpers.AssetURL("images/logo.png")   // "http://localhost:8080/public/images/logo.png"
```

Di dalam template HTML yang dimuat dengan `helpers.AllTemplateFuncs()`:

```html
<link rel="stylesheet" href='{{ base_url "/static/css/style.css" }}'>
<a href='{{ site_url "/products/5" }}'>{{ title .Product.Name }}</a>
```

### Debug Helper (`PrintDebug`)

Cetak isi struct, map, atau slice secara rapi ke console saat development:

```go
helpers.PrintDebug(core.Map{"User": user, "Filters": filters})
```

## Session Cookie Terenkripsi & Flashdata (`system/libraries/session`)

Session di-sign menggunakan **HMAC-SHA256** dan dienkripsi menggunakan **AES-256-GCM** sehingga isi session tidak bisa dibaca maupun dimodifikasi dari sisi browser.

### Inisialisasi

```go
import "github.com/semutdev/goigniter/system/libraries/session"

session.Init(session.Config{
	Secret:   cfg.AppKey(), // wajib >= 32 karakter (mis. openssl rand -hex 32)
	MaxAge:   86400,
	HttpOnly: true,
	Secure:   cfg.IsProduction(),
})
```

### Membaca & Menyimpan Session

```go
sess := session.Get(c)

// Simpan data dan tulis cookie
sess.Set("user_id", 42)
sess.Set("role", "admin")
if err := sess.Save(c); err != nil {
	return err
}

// Baca data
userID := sess.GetInt("user_id")
role := sess.GetString("role")

// Hapus 1 key atau hancurkan seluruh session saat logout
sess.Delete("role")
_ = sess.Save(c)

sess.Destroy(c)
```

### Flash Messages

Flash message hanya bertahan untuk satu request berikutnya dan otomatis terhapus setelah dibaca:

```go
// Sebelum redirect
session.SetFlash(c, "success", "Profil berhasil diperbarui!")
return c.Redirect(302, "/profile")

// Pada request berikutnya
msg := session.GetFlash(c, "success")
```

## Proteksi CSRF (`system/middleware`)

Aktifkan proteksi CSRF double-submit dengan perbandingan constant-time:

```go
import "github.com/semutdev/goigniter/system/middleware"

app.Use(middleware.CSRFWithConfig(middleware.CSRFConfig{
	Secure:  cfg.IsProduction(),
	Skipper: middleware.CSRFAPISkipper("/api/"),
}))
```

Kirim token atau elemen input HTML yang sudah di-escape ke view:

```go
return c.View("users/form", core.Map{
	"CSRFToken": middleware.CSRFToken(c),
	"CSRFField": middleware.CSRFFormField(c), // <input type="hidden" name="csrf_token" value="...">
	"CSRFMeta":  middleware.CSRFMetaTag(c),   // <meta name="csrf-token" content="...">
})
```

Di dalam template HTML:

```html
<form method="POST" action="/users/store">
    {{ safe .CSRFField }}
    <!-- input form lainnya -->
</form>
```

---

Lanjut ke [Upload Library](/id/guide/10-upload) untuk upload file aman dan pemrosesan gambar.
