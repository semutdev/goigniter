package helpers

import (
	"bytes"
	"html/template"
	"strings"
	"sync"
	"testing"
)

func TestURLHelpersConcurrencyAndReset(t *testing.T) {
	Reset()
	t.Setenv("APP_URL", "https://example.com/")

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got := BaseURL("dashboard")
			if got != "https://example.com/dashboard" {
				t.Errorf("BaseURL = %q", got)
			}
			_ = SiteURL("/users")
			_ = AssetURL("/css/app.css")
		}()
	}
	wg.Wait()

	Init("http://localhost:9000/")
	if got := SiteURL("products/1"); got != "http://localhost:9000/products/1" {
		t.Errorf("SiteURL = %q", got)
	}
	if got := AssetURL("img/logo.png"); got != "http://localhost:9000/public/img/logo.png" {
		t.Errorf("AssetURL = %q", got)
	}
}

func TestAllTemplateFuncsAndPrintDebug(t *testing.T) {
	Init("http://localhost:8080")
	tpl := template.Must(template.New("t").Funcs(AllTemplateFuncs()).Parse(
		`{{ base_url "/a" }}|{{ title "hello world_go" }}|{{ upper "ab" }}|{{ default "Guest" .Name }}|{{ safe "<b>ok</b>" }}`,
	))

	var buf bytes.Buffer
	if err := tpl.Execute(&buf, map[string]any{"Name": ""}); err != nil {
		t.Fatalf("template execute: %v", err)
	}
	want := `http://localhost:8080/a|Hello World_Go|AB|Guest|<b>ok</b>`
	if buf.String() != want {
		t.Errorf("template output = %q, want %q", buf.String(), want)
	}

	// Ensure PrintDebug handles nil, structs, and non-JSON-serializable values without panicking
	PrintDebug(nil)
	PrintDebug(struct{ Name string }{Name: "GoIgniter"})
	PrintDebug(map[string]any{"fn": func() {}})
	_ = strings.TrimSpace(buf.String())
}
