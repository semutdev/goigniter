package validation

import (
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	numericRe = regexp.MustCompile(`^[+-]?(\d+(\.\d+)?|\.\d+)$`)
	integerRe = regexp.MustCompile(`^[+-]?\d+$`)
	decimalRe = regexp.MustCompile(`^[+-]?\d+\.\d+$`)
)

func (v *Validator) evalRule(field, label, value string, r parsedRule) string {
	// Check validator-scoped custom rule first, then global custom rules.
	if fn, ok := v.customRules[r.name]; ok {
		if err := fn(field, label, value, r.param, v.data); err != nil {
			return v.formatMessage(field, label, r.name, r.param, err.Error())
		}
		return ""
	}
	globalRulesMu.RLock()
	gfn, gok := globalRules[r.name]
	globalRulesMu.RUnlock()
	if gok {
		if err := gfn(field, label, value, r.param, v.data); err != nil {
			return v.formatMessage(field, label, r.name, r.param, err.Error())
		}
		return ""
	}

	switch r.name {
	case "required":
		if strings.TrimSpace(value) == "" {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field is required.")
		}

	case "min_length":
		n, err := strconv.Atoi(r.param)
		if err == nil && utf8.RuneCountInString(value) < n {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must be at least {param} characters in length.")
		}

	case "max_length":
		n, err := strconv.Atoi(r.param)
		if err == nil && utf8.RuneCountInString(value) > n {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field cannot exceed {param} characters in length.")
		}

	case "exact_length":
		n, err := strconv.Atoi(r.param)
		if err == nil && utf8.RuneCountInString(value) != n {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must be exactly {param} characters in length.")
		}

	case "min":
		bound, err1 := strconv.ParseFloat(r.param, 64)
		num, err2 := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err1 == nil && (err2 != nil || num < bound) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must contain a number greater than or equal to {param}.")
		}

	case "max":
		bound, err1 := strconv.ParseFloat(r.param, 64)
		num, err2 := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err1 == nil && (err2 != nil || num > bound) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must contain a number less than or equal to {param}.")
		}

	case "greater_than":
		bound, err1 := strconv.ParseFloat(r.param, 64)
		num, err2 := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err1 == nil && (err2 != nil || num <= bound) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must contain a number greater than {param}.")
		}

	case "less_than":
		bound, err1 := strconv.ParseFloat(r.param, 64)
		num, err2 := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err1 == nil && (err2 != nil || num >= bound) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must contain a number less than {param}.")
		}

	case "email":
		if !isValidEmail(value) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must contain a valid email address.")
		}

	case "url":
		if !isValidURL(value) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must contain a valid URL.")
		}

	case "numeric":
		if !numericRe.MatchString(strings.TrimSpace(value)) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must contain only numbers.")
		}

	case "integer":
		if !integerRe.MatchString(strings.TrimSpace(value)) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must contain an integer.")
		}

	case "decimal":
		if !decimalRe.MatchString(strings.TrimSpace(value)) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must contain a decimal number.")
		}

	case "alpha":
		if !allRunes(value, unicode.IsLetter) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field may only contain alphabetical characters.")
		}

	case "alpha_num":
		if !allRunes(value, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field may only contain alpha-numeric characters.")
		}

	case "alpha_dash":
		if !allRunes(value, func(r rune) bool {
			return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-'
		}) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field may only contain alpha-numeric characters, underscores, and dashes.")
		}

	case "alpha_numeric_spaces":
		if !allRunes(value, func(r rune) bool {
			return unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' '
		}) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field may only contain alpha-numeric characters and spaces.")
		}

	case "in":
		allowed := strings.Split(r.param, ",")
		matched := false
		for _, item := range allowed {
			if value == strings.TrimSpace(item) {
				matched = true
				break
			}
		}
		if !matched {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field must be one of: {param}.")
		}

	case "not_in":
		disallowed := strings.Split(r.param, ",")
		for _, item := range disallowed {
			if value == strings.TrimSpace(item) {
				return v.formatMessage(field, label, r.name, r.param, "The {field} field must not be one of: {param}.")
			}
		}

	case "regex":
		re, err := regexp.Compile(r.param)
		if err != nil || !re.MatchString(value) {
			return v.formatMessage(field, label, r.name, r.param, "The {field} field is not in the correct format.")
		}

	case "matches":
		otherVal := v.data[r.param]
		if value != otherVal {
			otherLabel := humanizeField(r.param)
			if idx, ok := v.specIndex[r.param]; ok && v.specs[idx].label != "" {
				otherLabel = v.specs[idx].label
			}
			return v.formatMessage(field, label, r.name, otherLabel, "The {field} field does not match the {param} field.")
		}

	case "differs":
		otherVal := v.data[r.param]
		if value == otherVal {
			otherLabel := humanizeField(r.param)
			if idx, ok := v.specIndex[r.param]; ok && v.specs[idx].label != "" {
				otherLabel = v.specs[idx].label
			}
			return v.formatMessage(field, label, r.name, otherLabel, "The {field} field must differ from the {param} field.")
		}
	}

	return ""
}

func isValidEmail(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, " \t\r\n<>") {
		return false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return false
	}
	at := strings.LastIndexByte(s, '@')
	if at <= 0 || at == len(s)-1 {
		return false
	}
	domain := s[at+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}

func isValidURL(s string) bool {
	s = strings.TrimSpace(s)
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func allRunes(s string, pred func(rune) bool) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !pred(r) {
			return false
		}
	}
	return true
}
