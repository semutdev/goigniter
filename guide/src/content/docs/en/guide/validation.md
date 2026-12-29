---
title: Validation
description: Validate HTML forms, query parameters, and JSON requests in Goigniter.
sidebar:
  badge:
    text: New
    variant: tip
---

Goigniter provides a CodeIgniter 3-inspired validation library (`system/libraries/validation`) integrated directly with `core.Context`. It supports HTML forms, query strings, maps, and JSON structs without external dependencies.

## Form Validation (CI3 `SetRules` Style)

Use `c.ValidateForm` in your controller or route handler to validate submitted form or query fields:

```go
package controllers

import (
	"net/http"

	"github.com/semutdev/goigniter/system/core"
	"github.com/semutdev/goigniter/system/libraries/validation"
)

func (u *Users) Store() error {
	errs := u.Ctx.ValidateForm(func(v *validation.Validator) {
		v.Rule("email", "Email Address", "required|email|max_length:255")
		v.Rule("password", "Password", "required|min_length:8")
		v.Rule("password_confirm", "Confirm Password", "required|matches:password")
		v.Rule("role", "Role", "required|in:user,admin")
	})

	if errs.HasErrors() {
		return u.Ctx.ViewWithCode(http.StatusUnprocessableEntity, "users/form", core.Map{
			"Errors": errs,
		})
	}

	// Input is valid — save to database
	return u.Ctx.Redirect(http.StatusFound, "/users")
}
```

:::tip[CodeIgniter 3 Bracket Syntax]
Migrating from CI3? Both colon syntax (`min_length:8|matches:password`) and CI3 bracket syntax (`min_length[8]|matches[password]`) work interchangeably, and `v.SetRules(...)` is available as an alias for `v.Rule(...)`.
:::

### Displaying Errors in Templates

`validation.Errors` is a `map[string]string` holding the first error message per field, so you can access fields directly in Go `html/template`:

```html
<div class="form-group">
    <label for="email">Email</label>
    <input type="email" id="email" name="email" value="{{.Form.Email}}">
    {{if .Errors.email}}
        <small class="text-danger">{{.Errors.email}}</small>
    {{end}}
</div>
```

## Struct & JSON API Validation (`BindAndValidate`)

For JSON APIs or typed form DTOs, annotate a struct with `validate:"..."` tags and call `c.BindAndValidate(&req)`. It automatically decodes JSON bodies, `application/x-www-form-urlencoded`, `multipart/form-data`, or `GET` query parameters:

```go
type CreateProductRequest struct {
	Name     string  `json:"name" form:"name" label:"Product Name" validate:"required|min_length:3|max_length:120"`
	SKU      string  `json:"sku" form:"sku" label:"SKU" validate:"required|alpha_dash"`
	Price    float64 `json:"price" form:"price" validate:"required|greater_than:0"`
	Stock    int     `json:"stock" form:"stock" validate:"min:0"`
	Category string  `json:"category" form:"category" validate:"required|in:drink,food,merch"`
}

app.POST("/api/products", func(c *core.Context) error {
	var req CreateProductRequest
	errs, err := c.BindAndValidate(&req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, core.Map{"error": "Invalid request payload"})
	}
	if errs.HasErrors() {
		return c.JSON(http.StatusUnprocessableEntity, core.Map{"errors": errs})
	}

	// req is populated and valid
	return c.JSON(http.StatusCreated, req)
})
```

Example `422 Unprocessable Entity` JSON response:

```json
{
  "errors": {
    "name": "The Product Name field must be at least 3 characters in length.",
    "price": "The Price field is required."
  }
}
```

## Built-in Rules Reference

Optional fields (fields without `required`) skip remaining rules when empty.

| Rule | Alias / CI3 Equivalent | Description |
|---|---|---|
| `required` | `required` | Must not be empty (for `bool` must be `true`; for non-pointer numbers must be non-zero) |
| `email` | `valid_email` | Valid email address (`user@example.com`) |
| `url` | `valid_url` | Valid `http://` or `https://` URL |
| `min_length:n` | `min_length[n]` | Minimum character count (UTF-8 rune aware) |
| `max_length:n` | `max_length[n]` | Maximum character count |
| `exact_length:n` | `exact_length[n]` | Exact character count |
| `min:n` | `greater_than_equal_to[n]` | Numeric value `>= n` |
| `max:n` | `less_than_equal_to[n]` | Numeric value `<= n` |
| `greater_than:n` | `greater_than[n]` | Numeric value `> n` |
| `less_than:n` | `less_than[n]` | Numeric value `< n` |
| `numeric` | `numeric` | Integer or decimal number |
| `integer` | `integer` | Whole integer (`-42`, `0`, `100`) |
| `decimal` | `decimal` | Number containing a decimal point (`12.50`) |
| `alpha` | `alpha` | Unicode letters only |
| `alpha_num` | `alpha_numeric` | Letters and digits only |
| `alpha_dash` | `alpha_dash` | Letters, digits, underscores (`_`), and dashes (`-`) |
| `alpha_numeric_spaces` | `alpha_numeric_spaces` | Letters, digits, and spaces |
| `in:a,b,c` | `in_list[a,b,c]` | Value must match one of the comma-separated items |
| `not_in:a,b,c` | — | Value must not match any listed item |
| `regex:pattern` | `regex_match[pattern]` | Matches regular expression `pattern` |
| `matches:other` | `matches[other]` | Equals another field's value (e.g. password confirmation) |
| `differs:other` | `differs[other]` | Must differ from another field's value |

## Custom Messages & Custom Rules

Override messages globally per rule or for a specific `field.rule` using `{field}` and `{param}` placeholders, and attach custom callbacks:

```go
errs := c.ValidateForm(func(v *validation.Validator) {
	v.Rule("username", "Username", "required|alpha_dash|min_length:3")
	v.SetMessage("username.required", "{field} wajib diisi.")

	// Inline callback (e.g. database uniqueness check)
	v.Custom("username", "Username", func(val string) error {
		exists, err := config.DB.Table("users").Where("username", val).Exists()
		if err != nil {
			return err
		}
		if exists {
			return errors.New("Username is already taken.")
		}
		return nil
	})
})
```

To register a rule once across the entire application, call `validation.RegisterRule("strong_pin", fn)` during startup.

---

Next: [Templates](/en/guide/06-templates) for rendering views and layouts.
