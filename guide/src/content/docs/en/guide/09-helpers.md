---
title: Helpers, Sessions & CSRF
description: URL helpers, encrypted cookie sessions, flash messages, CSRF tokens, and debug utilities in Goigniter.
sidebar:
  order: 9
---

This page covers Goigniter's everyday utility packages: `system/helpers`, `system/libraries/session`, and `system/middleware` CSRF helpers.

## URL & Template Helpers (`system/helpers`)

Initialize the base URL during application startup:

```go
import "github.com/semutdev/goigniter/system/helpers"

helpers.Init(cfg.AppURL())

home := helpers.BaseURL()                     // "http://localhost:8080"
edit := helpers.SiteURL("/users/edit/5")      // "http://localhost:8080/users/edit/5"
logo := helpers.AssetURL("images/logo.png")   // "http://localhost:8080/public/images/logo.png"
```

Inside HTML templates loaded with `helpers.AllTemplateFuncs()`:

```html
<link rel="stylesheet" href='{{ base_url "/static/css/style.css" }}'>
<a href='{{ site_url "/products/5" }}'>{{ title .Product.Name }}</a>
```

### Debug Helper (`PrintDebug`)

Inspect structs, maps, or slices formatted cleanly in stdout during development:

```go
helpers.PrintDebug(core.Map{"User": user, "Filters": filters})
```

## Encrypted Cookie Sessions & Flashdata (`system/libraries/session`)

Sessions are signed with **HMAC-SHA256** and encrypted with **AES-256-GCM** so clients cannot read or tamper with session values.

### Initialization

```go
import "github.com/semutdev/goigniter/system/libraries/session"

session.Init(session.Config{
	Secret:   cfg.AppKey(), // must be >= 32 characters (e.g. openssl rand -hex 32)
	MaxAge:   86400,
	HttpOnly: true,
	Secure:   cfg.IsProduction(),
})
```

### Reading & Writing Session Data

```go
sess := session.Get(c)

// Write values and persist cookie
sess.Set("user_id", 42)
sess.Set("role", "admin")
if err := sess.Save(c); err != nil {
	return err
}

// Read values
userID := sess.GetInt("user_id")
role := sess.GetString("role")

// Remove a key or destroy the entire session on logout
sess.Delete("role")
_ = sess.Save(c)

sess.Destroy(c)
```

### Flash Messages

Flash messages survive for a single redirect and are automatically cleared once read:

```go
// Before redirect
session.SetFlash(c, "success", "Profile updated successfully!")
return c.Redirect(302, "/profile")

// On the next request
msg := session.GetFlash(c, "success")
```

## CSRF Protection (`system/middleware`)

Enable double-submit CSRF protection with constant-time token comparison:

```go
import "github.com/semutdev/goigniter/system/middleware"

app.Use(middleware.CSRFWithConfig(middleware.CSRFConfig{
	Secure:  cfg.IsProduction(),
	Skipper: middleware.CSRFAPISkipper("/api/"),
}))
```

Pass the token or ready-to-render HTML field to your views:

```go
return c.View("users/form", core.Map{
	"CSRFToken": middleware.CSRFToken(c),
	"CSRFField": middleware.CSRFFormField(c), // <input type="hidden" name="csrf_token" value="...">
	"CSRFMeta":  middleware.CSRFMetaTag(c),   // <meta name="csrf-token" content="...">
})
```

In your HTML template (using `safe` for the framework-generated, HTML-escaped field):

```html
<form method="POST" action="/users/store">
    {{ safe .CSRFField }}
    <!-- form inputs -->
</form>
```

---

Next: [Upload Library](/en/guide/10-upload) for secure file uploads and image processing.
