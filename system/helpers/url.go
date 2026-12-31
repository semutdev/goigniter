package helpers

import (
	"html/template"
	"os"
	"strings"
	"sync"
)

var (
	urlMu       sync.RWMutex
	baseURL     string
	initialized bool
)

// Init sets the application base URL in a thread-safe manner.
func Init(url string) {
	urlMu.Lock()
	baseURL = strings.TrimRight(url, "/")
	initialized = true
	urlMu.Unlock()
}

// Reset clears the cached base URL so subsequent BaseURL calls re-read APP_URL / APP_PORT.
func Reset() {
	urlMu.Lock()
	baseURL = ""
	initialized = false
	urlMu.Unlock()
}

// BaseURL returns the base URL with an optional path appended.
// Example: BaseURL("/css/style.css") → "http://localhost:8080/css/style.css"
func BaseURL(path ...string) string {
	urlMu.RLock()
	initDone := initialized
	cur := baseURL
	urlMu.RUnlock()

	if !initDone && cur == "" {
		urlMu.Lock()
		if !initialized && baseURL == "" {
			u := os.Getenv("APP_URL")
			if u == "" {
				port := os.Getenv("APP_PORT")
				if port == "" {
					port = ":8080"
				} else if !strings.Contains(port, ":") {
					port = ":" + port
				}
				u = "http://localhost" + port
			}
			baseURL = strings.TrimRight(u, "/")
			initialized = true
		}
		cur = baseURL
		urlMu.Unlock()
	}

	if len(path) > 0 && path[0] != "" {
		p := path[0]
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		return cur + p
	}
	return cur
}

// SiteURL is an alias for BaseURL (CodeIgniter 3 compatibility).
func SiteURL(path ...string) string {
	return BaseURL(path...)
}

// AssetURL returns a URL for static assets under /public/.
func AssetURL(path string) string {
	return BaseURL("/public/" + strings.TrimPrefix(path, "/"))
}

// TemplateFuncs returns a template.FuncMap containing URL helpers.
func TemplateFuncs() template.FuncMap {
	return template.FuncMap{
		"base_url":  BaseURL,
		"site_url":  SiteURL,
		"asset_url": AssetURL,
	}
}
