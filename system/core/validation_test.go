package core

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/semutdev/goigniter/system/libraries/validation"
)

func TestContextBindAndValidateJSON(t *testing.T) {
	type CreateProductReq struct {
		Name  string  `json:"name" validate:"required|min_length:3"`
		Price float64 `json:"price" validate:"required|greater_than:0"`
	}

	app := New()
	app.POST("/products", func(c *Context) error {
		var req CreateProductReq
		errs, err := c.BindAndValidate(&req)
		if err != nil {
			return c.JSON(http.StatusBadRequest, Map{"error": "bad json"})
		}
		if errs.HasErrors() {
			return c.JSON(http.StatusUnprocessableEntity, Map{"errors": errs})
		}
		return c.JSON(http.StatusCreated, req)
	})

	// Invalid payload
	req1 := httptest.NewRequest("POST", "/products", strings.NewReader(`{"name":"ab","price":0}`))
	req1.Header.Set("Content-Type", "application/json; charset=utf-8")
	rec1 := httptest.NewRecorder()
	app.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422 (%s)", rec1.Code, rec1.Body.String())
	}
	if !strings.Contains(rec1.Body.String(), `"name"`) || !strings.Contains(rec1.Body.String(), `"price"`) {
		t.Errorf("expected name and price errors in %s", rec1.Body.String())
	}

	// Valid payload
	req2 := httptest.NewRequest("POST", "/products", strings.NewReader(`{"name":"Espresso","price":2.5}`))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	app.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (%s)", rec2.Code, rec2.Body.String())
	}
}

func TestContextBindAndValidateFormAndValidateForm(t *testing.T) {
	type LoginForm struct {
		Email    string `form:"email" validate:"required|email"`
		Password string `form:"password" validate:"required|min_length:6"`
		Remember bool   `form:"remember"`
	}

	app := New()
	app.POST("/login", func(c *Context) error {
		var f LoginForm
		errs, err := c.BindAndValidate(&f)
		if err != nil {
			return err
		}
		if errs.HasErrors() {
			return c.JSON(http.StatusUnprocessableEntity, errs)
		}
		return c.JSON(http.StatusOK, Map{"email": f.Email, "remember": f.Remember})
	})

	app.POST("/ci3-style", func(c *Context) error {
		errs := c.ValidateForm(func(v *validation.Validator) {
			v.SetRules("username", "Username", "required|alpha_dash|min_length[3]")
		})
		if errs.HasErrors() {
			return c.JSON(http.StatusUnprocessableEntity, errs)
		}
		return c.String(http.StatusOK, "ok")
	})

	vals := url.Values{"email": {"user@example.com"}, "password": {"secret123"}, "remember": {"on"}}
	req := httptest.NewRequest("POST", "/login", strings.NewReader(vals.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"remember":true`) {
		t.Errorf("valid form login failed: %d %s", rec.Code, rec.Body.String())
	}

	badCI3 := url.Values{"username": {"a!"}}
	req2 := httptest.NewRequest("POST", "/ci3-style", strings.NewReader(badCI3.Encode()))
	req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec2 := httptest.NewRecorder()
	app.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnprocessableEntity || !strings.Contains(rec2.Body.String(), `"username"`) {
		t.Errorf("ci3-style validation failed: %d %s", rec2.Code, rec2.Body.String())
	}
}
