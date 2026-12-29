---
title: Validasi (Validation)
description: Validasi HTML form, query parameter, dan JSON request di Goigniter.
sidebar:
  badge:
    text: Baru
    variant: tip
---

Goigniter menyediakan library validasi bergaya CodeIgniter 3 (`system/libraries/validation`) yang terintegrasi langsung dengan `core.Context`. Mendukung form HTML, query string, map, maupun struct JSON tanpa dependency eksternal.

## Validasi Form (Gaya `SetRules` CI3)

Gunakan `c.ValidateForm` di controller atau route handler untuk memvalidasi input form atau query:

```go
package controllers

import (
	"net/http"

	"github.com/semutdev/goigniter/system/core"
	"github.com/semutdev/goigniter/system/libraries/validation"
)

func (u *Users) Store() error {
	errs := u.Ctx.ValidateForm(func(v *validation.Validator) {
		v.Rule("email", "Alamat Email", "required|email|max_length:255")
		v.Rule("password", "Password", "required|min_length:8")
		v.Rule("password_confirm", "Konfirmasi Password", "required|matches:password")
		v.Rule("role", "Role", "required|in:user,admin")
	})

	if errs.HasErrors() {
		return u.Ctx.ViewWithCode(http.StatusUnprocessableEntity, "users/form", core.Map{
			"Errors": errs,
		})
	}

	// Input valid — simpan ke database
	return u.Ctx.Redirect(http.StatusFound, "/users")
}
```

:::tip[Mendukung Sintaks Kurung Siku CodeIgniter 3]
Terbiasa dengan CI3? Baik sintaks titik dua (`min_length:8|matches:password`) maupun kurung siku ala CI3 (`min_length[8]|matches[password]`) bisa dipakai langsung, dan `v.SetRules(...)` tersedia sebagai alias `v.Rule(...)`.
:::

### Menampilkan Pesan Error di Template HTML

`validation.Errors` bertipe `map[string]string` (menyimpan pesan error pertama per field), sehingga bisa langsung dipanggil di `html/template` Go:

```html
<div class="form-group">
    <label for="email">Email</label>
    <input type="email" id="email" name="email" value="{{.Form.Email}}">
    {{if .Errors.email}}
        <small class="text-danger">{{.Errors.email}}</small>
    {{end}}
</div>
```

## Validasi Struct & JSON API (`BindAndValidate`)

Untuk JSON API atau form berbasis struct DTO, tambahkan tag `validate:"..."` lalu panggil `c.BindAndValidate(&req)`. Helper ini otomatis mem-binding body JSON, `application/x-www-form-urlencoded`, `multipart/form-data`, maupun query parameter `GET`:

```go
type CreateProductRequest struct {
	Name     string  `json:"name" form:"name" label:"Nama Produk" validate:"required|min_length:3|max_length:120"`
	SKU      string  `json:"sku" form:"sku" label:"SKU" validate:"required|alpha_dash"`
	Price    float64 `json:"price" form:"price" validate:"required|greater_than:0"`
	Stock    int     `json:"stock" form:"stock" validate:"min:0"`
	Category string  `json:"category" form:"category" validate:"required|in:drink,food,merch"`
}

app.POST("/api/products", func(c *core.Context) error {
	var req CreateProductRequest
	errs, err := c.BindAndValidate(&req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, core.Map{"error": "Payload request tidak valid"})
	}
	if errs.HasErrors() {
		return c.JSON(http.StatusUnprocessableEntity, core.Map{"errors": errs})
	}

	// req sudah terisi dan lolos validasi
	return c.JSON(http.StatusCreated, req)
})
```

Contoh response JSON saat gagal validasi (`422 Unprocessable Entity`):

```json
{
  "errors": {
    "name": "The Nama Produk field must be at least 3 characters in length.",
    "price": "The Price field is required."
  }
}
```

## Daftar Rule Bawaan

Field opsional (tanpa `required`) otomatis melewati pengecekan rule lain saat nilainya kosong.

| Rule | Alias / Padanan CI3 | Keterangan |
|---|---|---|
| `required` | `required` | Wajib diisi (untuk `bool` harus `true`; untuk angka non-pointer tidak boleh `0`) |
| `email` | `valid_email` | Format alamat email valid (`user@example.com`) |
| `url` | `valid_url` | URL `http://` atau `https://` yang valid |
| `min_length:n` | `min_length[n]` | Panjang karakter minimal (mendukung UTF-8) |
| `max_length:n` | `max_length[n]` | Panjang karakter maksimal |
| `exact_length:n` | `exact_length[n]` | Panjang karakter harus persis `n` |
| `min:n` | `greater_than_equal_to[n]` | Nilai angka `>= n` |
| `max:n` | `less_than_equal_to[n]` | Nilai angka `<= n` |
| `greater_than:n` | `greater_than[n]` | Nilai angka `> n` |
| `less_than:n` | `less_than[n]` | Nilai angka `< n` |
| `numeric` | `numeric` | Angka bulat maupun desimal |
| `integer` | `integer` | Bilangan bulat (`-42`, `0`, `100`) |
| `decimal` | `decimal` | Angka dengan titik desimal (`12.50`) |
| `alpha` | `alpha` | Hanya huruf alfabet |
| `alpha_num` | `alpha_numeric` | Hanya huruf dan angka |
| `alpha_dash` | `alpha_dash` | Huruf, angka, garis bawah (`_`), dan strip (`-`) |
| `alpha_numeric_spaces` | `alpha_numeric_spaces` | Huruf, angka, dan spasi |
| `in:a,b,c` | `in_list[a,b,c]` | Nilai harus salah satu dari daftar |
| `not_in:a,b,c` | — | Nilai tidak boleh ada di dalam daftar |
| `regex:pattern` | `regex_match[pattern]` | Cocok dengan ekspresi reguler `pattern` |
| `matches:other` | `matches[other]` | Sama dengan nilai field lain (mis. konfirmasi password) |
| `differs:other` | `differs[other]` | Harus berbeda dari nilai field lain |

## Custom Pesan Error & Custom Rule

Kamu bisa mengubah template pesan error per rule (`"required"`) atau spesifik per `field.rule` (`"email.required"`) menggunakan placeholder `{field}` dan `{param}`, serta menambahkan callback validasi kustom:

```go
errs := c.ValidateForm(func(v *validation.Validator) {
	v.Rule("username", "Username", "required|alpha_dash|min_length:3")
	v.SetMessage("username.required", "{field} wajib diisi!")
	v.SetMessage("min_length", "{field} minimal {param} karakter.")

	// Callback inline (mis. cek unik ke database)
	v.Custom("username", "Username", func(val string) error {
		exists, err := config.DB.Table("users").Where("username", val).Exists()
		if err != nil {
			return err
		}
		if exists {
			return errors.New("Username sudah digunakan.")
		}
		return nil
	})
})
```

Untuk mendaftarkan custom rule global yang bisa dipakai ulang di seluruh aplikasi, gunakan `validation.RegisterRule("strong_pin", fn)` saat aplikasi start.

---

Lanjut ke [Templates](/id/guide/06-templates) untuk merender view dan layout HTML.
