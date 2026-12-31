package helpers

import (
	"html/template"
	"strings"
	"unicode"
)

// AllTemplateFuncs returns all built-in helper functions for Go html/template rendering.
func AllTemplateFuncs() template.FuncMap {
	return template.FuncMap{
		// URL helpers
		"base_url":  BaseURL,
		"site_url":  SiteURL,
		"asset_url": AssetURL,

		// String helpers
		"safe": func(s string) template.HTML {
			return template.HTML(s)
		},
		"upper":    strings.ToUpper,
		"lower":    strings.ToLower,
		"title":    titleCase,
		"trim":     strings.TrimSpace,
		"contains": strings.Contains,
		"replace":  strings.ReplaceAll,
		"split":    strings.Split,
		"join":     strings.Join,

		// Conditional helpers
		"default": func(def, val any) any {
			if val == nil || val == "" || val == 0 {
				return def
			}
			return val
		},
		"eq": func(a, b any) bool {
			return a == b
		},
		"ne": func(a, b any) bool {
			return a != b
		},
	}
}

// titleCase uppercases the first letter of each whitespace/punctuation-delimited word
// without relying on the deprecated stdlib strings.Title.
func titleCase(s string) string {
	prevSpace := true
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' || r == '_' || r == '/' {
			prevSpace = true
			return r
		}
		if prevSpace {
			prevSpace = false
			return unicode.ToTitle(r)
		}
		return r
	}, s)
}
