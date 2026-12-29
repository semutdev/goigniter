package core

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/semutdev/goigniter/system/libraries/validation"
)

// BindForm populates dest (a pointer to a struct) from form or query values
// using `form`, `json`, or snake_case field names.
func (c *Context) BindForm(dest any) error {
	ct := strings.ToLower(c.Request.Header.Get("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		limit := DefaultBodyLimit
		if c.app != nil && c.app.bodyLimit > 0 {
			limit = c.app.bodyLimit
		}
		if err := c.Request.ParseMultipartForm(limit); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				return ErrBodyTooLarge
			}
			return err
		}
	} else {
		if err := c.Request.ParseForm(); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				return ErrBodyTooLarge
			}
			return err
		}
	}

	vals := c.Request.Form
	if len(vals) == 0 {
		vals = c.Request.URL.Query()
	}
	return bindValuesToStruct(dest, vals)
}

// BindAndValidate decodes the incoming JSON, form, or query payload into dest
// and validates its `validate:"..."` struct tags.
// A non-nil error indicates a malformed request body (e.g. invalid JSON or body too large),
// whereas field validation failures are returned in validation.Errors.
func (c *Context) BindAndValidate(dest any) (validation.Errors, error) {
	if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
		if err := bindValuesToStruct(dest, c.Request.URL.Query()); err != nil {
			return nil, err
		}
		return validation.ValidateStruct(dest), nil
	}

	if err := c.Bind(dest); err != nil {
		return nil, err
	}
	return validation.ValidateStruct(dest), nil
}

// ValidateForm creates a Validator populated from the request's form/query values,
// invokes fn so the handler can declare rules (e.g. v.Rule("email", "Email", "required|email")),
// and returns the validation Errors map.
func (c *Context) ValidateForm(fn func(v *validation.Validator)) validation.Errors {
	v := validation.FromRequest(c.Request)
	if fn != nil {
		fn(v)
	}
	return v.Validate()
}

func bindValuesToStruct(dest any, vals url.Values) error {
	if dest == nil {
		return errors.New("bind: destination cannot be nil")
	}
	rv := reflect.ValueOf(dest)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return errors.New("bind: destination must be a non-nil pointer to struct")
	}
	elem := rv.Elem()
	if elem.Kind() != reflect.Struct {
		return errors.New("bind: destination must point to a struct")
	}

	return assignStructFields(elem, vals)
}

func assignStructFields(elem reflect.Value, vals url.Values) error {
	typ := elem.Type()
	for i := 0; i < elem.NumField(); i++ {
		sf := typ.Field(i)
		fv := elem.Field(i)

		if sf.Anonymous && sf.Type.Kind() == reflect.Struct {
			if err := assignStructFields(fv, vals); err != nil {
				return err
			}
			continue
		}
		if !fv.CanSet() {
			continue
		}

		key := formFieldKey(sf)
		if key == "-" {
			continue
		}

		rawVals, exists := vals[key]
		if !exists || len(rawVals) == 0 {
			continue
		}
		if err := setFieldFromStrings(fv, rawVals); err != nil {
			return fmt.Errorf("bind field %q: %w", key, err)
		}
	}
	return nil
}

func formFieldKey(sf reflect.StructField) string {
	if tag := sf.Tag.Get("form"); tag != "" {
		name := strings.Split(tag, ",")[0]
		if name != "" {
			return name
		}
	}
	if tag := sf.Tag.Get("json"); tag != "" {
		name := strings.Split(tag, ",")[0]
		if name != "" {
			return name
		}
	}
	return toSnakeCase(sf.Name)
}

func setFieldFromStrings(fv reflect.Value, rawVals []string) error {
	raw := rawVals[0]

	if fv.Kind() == reflect.Ptr {
		if strings.TrimSpace(raw) == "" {
			return nil
		}
		ptr := reflect.New(fv.Type().Elem())
		if err := setFieldFromStrings(ptr.Elem(), rawVals); err != nil {
			return err
		}
		fv.Set(ptr)
		return nil
	}

	switch fv.Kind() {
	case reflect.String:
		fv.SetString(raw)
	case reflect.Bool:
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "1", "true", "on", "yes":
			fv.SetBool(true)
		default:
			fv.SetBool(false)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if strings.TrimSpace(raw) == "" {
			return nil
		}
		n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, fv.Type().Bits())
		if err != nil {
			return err
		}
		fv.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if strings.TrimSpace(raw) == "" {
			return nil
		}
		n, err := strconv.ParseUint(strings.TrimSpace(raw), 10, fv.Type().Bits())
		if err != nil {
			return err
		}
		fv.SetUint(n)
	case reflect.Float32, reflect.Float64:
		if strings.TrimSpace(raw) == "" {
			return nil
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(raw), fv.Type().Bits())
		if err != nil {
			return err
		}
		fv.SetFloat(f)
	case reflect.Slice:
		if fv.Type().Elem().Kind() == reflect.String {
			cp := make([]string, len(rawVals))
			copy(cp, rawVals)
			fv.Set(reflect.ValueOf(cp))
		}
	}
	return nil
}
