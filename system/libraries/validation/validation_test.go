package validation

import (
	"errors"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestValidatorRulesAndCI3Syntax(t *testing.T) {
	v := New(map[string]string{
		"email":            "bad-email",
		"username":         "ab",
		"code":             "123",
		"role":             "guest",
		"age":              "15",
		"price":            "abc",
		"slug":             "bad slug!",
		"password":         "secret123",
		"password_confirm": "different",
		"website":          "ftp://invalid",
		"optional_bio":     "",
	})

	v.SetRules("email", "Email", "required|valid_email").
		SetRules("username", "Username", "required|min_length[3]|max_length[20]|alpha_numeric").
		Rule("code", "Code", "exact_length:4|integer").
		Rule("role", "Role", "in:admin,user").
		Rule("age", "Age", "integer|min:18|max:120").
		Rule("price", "Price", "numeric").
		Rule("slug", "Slug", "alpha_dash").
		Rule("password", "Password", "required|min_length:8").
		Rule("password_confirm", "Confirm Password", "required|matches[password]").
		Rule("website", "Website", "url").
		Rule("optional_bio", "Bio", "min_length:10") // empty optional -> should pass!

	if v.Run() {
		t.Fatal("expected validation to fail")
	}

	errs := v.Errors()
	expectInvalid := []string{
		"email", "username", "code", "role", "age", "price", "slug", "password_confirm", "website",
	}
	for _, f := range expectInvalid {
		if !errs.Has(f) {
			t.Errorf("expected error for field %q, got none", f)
		}
	}
	if errs.Has("password") {
		t.Errorf("password should be valid, got %q", errs.Get("password"))
	}
	if errs.Has("optional_bio") {
		t.Errorf("empty optional_bio should pass, got %q", errs.Get("optional_bio"))
	}
}

func TestCustomRulesAndCustomMessages(t *testing.T) {
	RegisterRule("even_number", func(field, label, value, param string, data map[string]string) error {
		if value == "3" {
			return errors.New("The {field} must be even.")
		}
		return nil
	})

	form := url.Values{
		"email": {""},
		"lucky": {"3"},
		"pin":   {"12a4"},
	}
	req := httptest.NewRequest("POST", "/submit", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	v := FromRequest(req)
	v.Rule("email", "Email", "required|email").
		Rule("lucky", "Lucky Number", "even_number").
		Rule("pin", "PIN", "regex:^[0-9]{4}$").
		Custom("pin", "PIN", func(val string) error {
			if val == "0000" {
				return errors.New("PIN is too weak")
			}
			return nil
		}).
		SetMessage("email.required", "{field} wajib diisi!")

	errs := v.Validate()
	if got := errs.Get("email"); got != "Email wajib diisi!" {
		t.Errorf("custom message = %q, want 'Email wajib diisi!'", got)
	}
	if got := errs.Get("lucky"); got != "The Lucky Number must be even." {
		t.Errorf("global custom rule = %q", got)
	}
	if !errs.Has("pin") {
		t.Errorf("expected regex error for pin")
	}
}

func TestValidateStruct(t *testing.T) {
	type RegisterDTO struct {
		Email           string `json:"email" label:"Email Address" validate:"required|email"`
		Password        string `json:"password" validate:"required|min_length:8"`
		PasswordConfirm string `json:"password_confirm" validate:"required|matches:password"`
		Age             int    `json:"age" validate:"min:18|max:99"`
		Role            string `json:"role" validate:"required|in:admin,user"`
		Terms           bool   `json:"terms" label:"Terms of Service" validate:"required"`
	}

	bad := RegisterDTO{
		Email:           "not-an-email",
		Password:        "short",
		PasswordConfirm: "mismatch",
		Age:             16,
		Role:            "superadmin",
		Terms:           false,
	}
	errs := ValidateStruct(&bad)
	for _, key := range []string{"email", "password", "password_confirm", "age", "role", "terms"} {
		if !errs.Has(key) {
			t.Errorf("expected error on %q, got %v", key, errs)
		}
	}

	good := RegisterDTO{
		Email:           "alice@example.com",
		Password:        "strongpass123",
		PasswordConfirm: "strongpass123",
		Age:             25,
		Role:            "user",
		Terms:           true,
	}
	if errs := ValidateStruct(&good); errs.HasErrors() {
		t.Errorf("expected valid struct, got %v", errs)
	}
}
