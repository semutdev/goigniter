package validation

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// ValidateStruct validates a struct (or pointer to struct) using `validate:"..."` tags.
// Field names in the returned Errors map use the `form` or `json` tag name if present,
// or snake_case of the Go field name otherwise. Optional `label:"..."` overrides the display label.
func ValidateStruct(src any) Errors {
	if src == nil {
		return Errors{"_struct": "cannot validate nil value"}
	}
	rv := reflect.ValueOf(src)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return Errors{"_struct": "cannot validate nil pointer"}
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return Errors{"_struct": "ValidateStruct expects a struct"}
	}

	data := make(map[string]string)
	type entry struct {
		key         string
		label       string
		rules       string
		zeroNonPtr  bool
	}
	var entries []entry

	var collect func(v reflect.Value)
	collect = func(v reflect.Value) {
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			sf := t.Field(i)
			fv := v.Field(i)

			if sf.Anonymous && sf.Type.Kind() == reflect.Struct {
				collect(fv)
				continue
			}
			if sf.PkgPath != "" {
				continue
			}

			key := resolveStructFieldName(sf)
			if key == "-" {
				continue
			}

			data[key] = stringifyFieldValue(fv)

			rules := strings.TrimSpace(sf.Tag.Get("validate"))
			if rules == "" || rules == "-" {
				continue
			}

			label := strings.TrimSpace(sf.Tag.Get("label"))
			if label == "" {
				label = humanizeField(key)
			}
			entries = append(entries, entry{
				key:        key,
				label:      label,
				rules:      rules,
				zeroNonPtr: fv.Kind() != reflect.Ptr && fv.IsZero(),
			})
		}
	}

	collect(rv)

	validator := New(data)
	for _, e := range entries {
		e := e
		validator.Rule(e.key, e.label, e.rules)
		if e.zeroNonPtr && hasRequiredRule(e.rules) && data[e.key] != "" {
			// Non-pointer numeric field with value 0 fails "required"
			msg := validator.formatMessage(e.key, e.label, "required", "", "The {field} field is required.")
			validator.Custom(e.key, e.label, func(string) error {
				return errors.New(msg)
			})
		}
	}
	return validator.Validate()
}

func hasRequiredRule(raw string) bool {
	for _, r := range parseRules(raw) {
		if r.name == "required" {
			return true
		}
	}
	return false
}

func resolveStructFieldName(sf reflect.StructField) string {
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

func stringifyFieldValue(fv reflect.Value) string {
	for fv.Kind() == reflect.Ptr {
		if fv.IsNil() {
			return ""
		}
		fv = fv.Elem()
	}

	switch fv.Kind() {
	case reflect.String:
		return fv.String()
	case reflect.Bool:
		if fv.Bool() {
			return "true"
		}
		return ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(fv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(fv.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(fv.Float(), 'f', -1, 64)
	case reflect.Slice, reflect.Array, reflect.Map:
		if fv.Len() == 0 {
			return ""
		}
		return fmt.Sprint(fv.Interface())
	default:
		if fv.IsZero() {
			return ""
		}
		return fmt.Sprint(fv.Interface())
	}
}

func toSnakeCase(s string) string {
	var b strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteByte('_')
		}
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}
