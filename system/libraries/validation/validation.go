// Package validation provides zero-dependency form, query, map, and struct validation.
package validation

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
)

// Errors maps each invalid field name to its first human-readable validation message.
// It serializes cleanly to JSON (`{"email": "..."}`) and works directly in Go templates (`{{.Errors.email}}`).
type Errors map[string]string

// Error implements the error interface.
func (e Errors) Error() string {
	if len(e) == 0 {
		return ""
	}
	keys := make([]string, 0, len(e))
	for k := range e {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s: %s", k, e[k]))
	}
	return strings.Join(parts, "; ")
}

// HasErrors reports whether at least one validation error occurred.
func (e Errors) HasErrors() bool {
	return len(e) > 0
}

// Has reports whether field has a validation error.
func (e Errors) Has(field string) bool {
	_, ok := e[field]
	return ok
}

// Get returns the error message for field, or "" if valid.
func (e Errors) Get(field string) string {
	return e[field]
}

// First is an alias for Get.
func (e Errors) First(field string) string {
	return e[field]
}

// CustomFunc validates a field value with an optional rule parameter and access to all input data.
// Return a non-nil error (or use errors.New("custom message")) when validation fails.
type CustomFunc func(field, label, value, param string, data map[string]string) error

var (
	globalRulesMu sync.RWMutex
	globalRules   = make(map[string]CustomFunc)
)

// RegisterRule registers a reusable custom validation rule globally across the application.
func RegisterRule(name string, fn CustomFunc) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" || fn == nil {
		return
	}
	globalRulesMu.Lock()
	globalRules[key] = fn
	globalRulesMu.Unlock()
}

type fieldSpec struct {
	field     string
	label     string
	rules     []parsedRule
	callbacks []func(value string) error
}

type parsedRule struct {
	name  string
	param string
}

// Validator validates form/query/map inputs against declared rules.
type Validator struct {
	data        map[string]string
	present     map[string]bool
	specs       []fieldSpec
	specIndex   map[string]int
	customRules map[string]CustomFunc
	messages    map[string]string // "field.rule" or "rule" -> template
	firstErrs   Errors
	allErrs     map[string][]string
}

// New creates a Validator from map[string]string, map[string]any, or url.Values.
func New(input any) *Validator {
	data := make(map[string]string)
	present := make(map[string]bool)

	switch v := input.(type) {
	case map[string]string:
		for k, val := range v {
			data[k] = val
			present[k] = true
		}
	case map[string]any:
		for k, val := range v {
			present[k] = val != nil
			if val == nil {
				data[k] = ""
			} else {
				data[k] = fmt.Sprint(val)
			}
		}
	case url.Values:
		for k, vals := range v {
			present[k] = true
			if len(vals) > 0 {
				data[k] = vals[0]
			}
		}
	}

	return &Validator{
		data:        data,
		present:     present,
		specIndex:   make(map[string]int),
		customRules: make(map[string]CustomFunc),
		messages:    make(map[string]string),
		firstErrs:   make(Errors),
		allErrs:     make(map[string][]string),
	}
}

// FromValues creates a Validator from url.Values.
func FromValues(v url.Values) *Validator {
	return New(v)
}

// FromRequest creates a Validator from an *http.Request's form and query parameters.
func FromRequest(r *http.Request) *Validator {
	if r == nil {
		return New(nil)
	}
	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		_ = r.ParseMultipartForm(32 << 20)
	} else {
		_ = r.ParseForm()
	}
	if len(r.Form) > 0 {
		return New(r.Form)
	}
	return New(r.URL.Query())
}

// Rule adds pipe-separated validation rules for field (e.g. "required|email|max_length:255"
// or CodeIgniter 3 bracket syntax "required|min_length[6]|matches[password]").
func (v *Validator) Rule(field, label, rules string) *Validator {
	if label == "" {
		label = humanizeField(field)
	}
	parsed := parseRules(rules)
	if idx, exists := v.specIndex[field]; exists {
		v.specs[idx].label = label
		v.specs[idx].rules = append(v.specs[idx].rules, parsed...)
		return v
	}
	v.specIndex[field] = len(v.specs)
	v.specs = append(v.specs, fieldSpec{
		field: field,
		label: label,
		rules: parsed,
	})
	return v
}

// SetRules is a CodeIgniter 3-named alias for Rule.
func (v *Validator) SetRules(field, label, rules string) *Validator {
	return v.Rule(field, label, rules)
}

// Custom attaches an inline callback validator to field.
func (v *Validator) Custom(field, label string, fn func(value string) error) *Validator {
	if fn == nil {
		return v
	}
	if label == "" {
		label = humanizeField(field)
	}
	if idx, exists := v.specIndex[field]; exists {
		if v.specs[idx].label == "" {
			v.specs[idx].label = label
		}
		v.specs[idx].callbacks = append(v.specs[idx].callbacks, fn)
		return v
	}
	v.specIndex[field] = len(v.specs)
	v.specs = append(v.specs, fieldSpec{
		field:     field,
		label:     label,
		callbacks: []func(value string) error{fn},
	})
	return v
}

// AddRule registers a custom rule scoped to this Validator instance.
func (v *Validator) AddRule(name string, fn CustomFunc) *Validator {
	key := strings.ToLower(strings.TrimSpace(name))
	if key != "" && fn != nil {
		v.customRules[key] = fn
	}
	return v
}

// SetMessage overrides the message template for a rule ("required") or a specific
// field+rule ("email.required"). Placeholders {field} and {param} are expanded.
func (v *Validator) SetMessage(key, template string) *Validator {
	v.messages[strings.ToLower(strings.TrimSpace(key))] = template
	return v
}

// Validate executes all configured rules and returns the resulting Errors map (empty when valid).
func (v *Validator) Validate() Errors {
	v.firstErrs = make(Errors)
	v.allErrs = make(map[string][]string)

	for _, spec := range v.specs {
		val := v.data[spec.field]
		trimmed := strings.TrimSpace(val)
		hasRequired := false
		for _, r := range spec.rules {
			if r.name == "required" {
				hasRequired = true
				break
			}
		}

		// Optional empty fields skip non-required rules unless a custom callback runs.
		if !hasRequired && trimmed == "" && len(spec.callbacks) == 0 {
			continue
		}

		for _, r := range spec.rules {
			if r.name != "required" && trimmed == "" {
				continue
			}
			if msg := v.evalRule(spec.field, spec.label, val, r); msg != "" {
				v.recordError(spec.field, msg)
			}
		}

		for _, cb := range spec.callbacks {
			if err := cb(val); err != nil {
				v.recordError(spec.field, err.Error())
			}
		}
	}

	return v.firstErrs
}

// Run executes validation and reports whether all rules passed (CodeIgniter 3 style).
func (v *Validator) Run() bool {
	return !v.Validate().HasErrors()
}

// Errors returns the first error per field from the last Validate/Run call.
func (v *Validator) Errors() Errors {
	return v.firstErrs
}

// AllErrors returns all validation errors per field from the last Validate/Run call.
func (v *Validator) AllErrors() map[string][]string {
	return v.allErrs
}

func (v *Validator) recordError(field, msg string) {
	if _, exists := v.firstErrs[field]; !exists {
		v.firstErrs[field] = msg
	}
	v.allErrs[field] = append(v.allErrs[field], msg)
}

func (v *Validator) formatMessage(field, label, ruleName, param, defaultTemplate string) string {
	tpl := defaultTemplate
	if custom, ok := v.messages[strings.ToLower(field)+"."+ruleName]; ok {
		tpl = custom
	} else if custom, ok := v.messages[ruleName]; ok {
		tpl = custom
	}
	replacer := strings.NewReplacer(
		"{field}", label,
		"{param}", param,
	)
	return replacer.Replace(tpl)
}

// parseRules splits pipe-delimited rules while respecting regex[...] or regex:... parameters that contain '|'.
func parseRules(raw string) []parsedRule {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	var tokens []string
	var cur strings.Builder
	bracketDepth := 0
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if ch == '[' {
			bracketDepth++
		} else if ch == ']' && bracketDepth > 0 {
			bracketDepth--
		}
		if ch == '|' && bracketDepth == 0 {
			tokens = append(tokens, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(ch)
	}
	if cur.Len() > 0 {
		tokens = append(tokens, cur.String())
	}

	out := make([]parsedRule, 0, len(tokens))
	for _, tok := range tokens {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		// CI3 bracket syntax: min_length[6]
		if openIdx := strings.IndexByte(tok, '['); openIdx > 0 && strings.HasSuffix(tok, "]") {
			name := normalizeRuleName(tok[:openIdx])
			param := tok[openIdx+1 : len(tok)-1]
			out = append(out, parsedRule{name: name, param: param})
			continue
		}
		// Colon syntax: min_length:6
		if colonIdx := strings.IndexByte(tok, ':'); colonIdx > 0 {
			name := normalizeRuleName(tok[:colonIdx])
			param := tok[colonIdx+1:]
			out = append(out, parsedRule{name: name, param: param})
			continue
		}
		out = append(out, parsedRule{name: normalizeRuleName(tok)})
	}
	return out
}

func normalizeRuleName(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	switch n {
	case "valid_email":
		return "email"
	case "valid_url":
		return "url"
	case "alpha_numeric":
		return "alpha_num"
	case "in_list":
		return "in"
	case "regex_match":
		return "regex"
	case "greater_than_equal_to":
		return "min"
	case "less_than_equal_to":
		return "max"
	default:
		return n
	}
}

func humanizeField(field string) string {
	replaced := strings.NewReplacer("_", " ", "-", " ").Replace(strings.TrimSpace(field))
	words := strings.Fields(replaced)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	if len(words) == 0 {
		return field
	}
	return strings.Join(words, " ")
}
