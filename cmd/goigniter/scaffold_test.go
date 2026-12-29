package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var cliPlaceholderRe = regexp.MustCompile(`\{\{\.(AppName|ModulePath|GoIgniterVersion|DbType|DbDsn|AppKey|InitMigrationSQL)\}\}`)

func TestScaffoldWritesProject(t *testing.T) {
	dir, err := Scaffold(Options{Name: "demo-app", Dir: t.TempDir(), Version: "v9.9.9"})
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range projectFiles {
		raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f.out)))
		if err != nil {
			t.Errorf("missing %s: %v", f.out, err)
			continue
		}
		if m := cliPlaceholderRe.Find(raw); m != nil {
			t.Errorf("%s still contains placeholder %s", f.out, m)
		}
	}

	gomod, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	if !strings.Contains(string(gomod), "module demo-app") || !strings.Contains(string(gomod), "github.com/semutdev/goigniter v9.9.9") {
		t.Errorf("unexpected go.mod:\n%s", gomod)
	}
	if strings.Contains(string(gomod), "gorm") {
		t.Errorf("go.mod should not depend on gorm:\n%s", gomod)
	}

	env, _ := os.ReadFile(filepath.Join(dir, ".env"))
	if !regexp.MustCompile(`(?m)^APP_KEY=[0-9a-f]{64}$`).Match(env) {
		t.Errorf(".env has no 64-char hex APP_KEY:\n%s", env)
	}
	if !strings.Contains(string(env), "DB_DRIVER=sqlite") {
		t.Errorf(".env should default to sqlite:\n%s", env)
	}
}

func TestScaffoldMySQL(t *testing.T) {
	dir, err := Scaffold(Options{Name: "shop", Dir: t.TempDir(), DB: "mysql", DBUser: "app", DBPass: "s3cret"})
	if err != nil {
		t.Fatal(err)
	}
	env, _ := os.ReadFile(filepath.Join(dir, ".env"))
	want := "DB_DSN=app:s3cret@tcp(127.0.0.1:3306)/shop?charset=utf8mb4&parseTime=True&loc=Local"
	if !strings.Contains(string(env), want) {
		t.Errorf(".env missing %q:\n%s", want, env)
	}
}

func TestScaffoldPostgres(t *testing.T) {
	dir, err := Scaffold(Options{Name: "pg-shop", Dir: t.TempDir(), DB: "postgres", DBUser: "pguser", DBPass: "pgpass"})
	if err != nil {
		t.Fatal(err)
	}
	env, _ := os.ReadFile(filepath.Join(dir, ".env"))
	want := "DB_DSN=postgres://pguser:pgpass@127.0.0.1:5432/pg_shop?sslmode=disable"
	if !strings.Contains(string(env), want) || !strings.Contains(string(env), "DB_DRIVER=postgres") {
		t.Errorf(".env missing postgres config:\n%s", env)
	}
	mig, _ := os.ReadFile(filepath.Join(dir, "database", "migrations", "0001_create_initial_tables.sql"))
	if !strings.Contains(string(mig), "BIGSERIAL PRIMARY KEY") {
		t.Errorf("postgres migration missing BIGSERIAL:\n%s", mig)
	}
}

func TestScaffoldRejectsBadInput(t *testing.T) {
	parent := t.TempDir()
	for _, name := range []string{"", "1app", "my app", "../escape", "a/b"} {
		if _, err := Scaffold(Options{Name: name, Dir: parent}); err == nil {
			t.Errorf("name %q should be rejected", name)
		}
	}
	if _, err := Scaffold(Options{Name: "app", Dir: parent, DB: "oracle"}); err == nil {
		t.Error("unknown database should be rejected")
	}

	os.Mkdir(filepath.Join(parent, "exists"), 0o755)
	if _, err := Scaffold(Options{Name: "exists", Dir: parent}); err == nil {
		t.Error("existing directory should be rejected")
	}
}

// TestGeneratedProjectRuns generates a project against this checkout, builds
// it without cgo, starts it and walks through the admin over HTTP.
func TestGeneratedProjectRuns(t *testing.T) {
	if testing.Short() {
		t.Skip("downloads dependencies and builds a project")
	}

	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := Scaffold(Options{Name: "smoke", Dir: t.TempDir(), Local: repoRoot})
	if err != nil {
		t.Fatal(err)
	}

	// Exercise make:controller, make:model, and make:migration before building
	var cliOut bytes.Buffer
	if err := run([]string{"make:controller", "Products", "--cwd", dir}, strings.NewReader(""), &cliOut); err != nil {
		t.Fatalf("make:controller failed: %v", err)
	}
	if err := run([]string{"make:model", "Product", "--cwd", dir}, strings.NewReader(""), &cliOut); err != nil {
		t.Fatalf("make:model failed: %v", err)
	}
	if err := run([]string{"make:migration", "create_products_table", "--cwd", dir}, strings.NewReader(""), &cliOut); err != nil {
		t.Fatalf("make:migration failed: %v", err)
	}

	goCmd(t, dir, nil, "mod", "tidy")
	goCmd(t, dir, nil, "vet", "./...")
	bin := filepath.Join(dir, "smoke")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	goCmd(t, dir, []string{"CGO_ENABLED=0"}, "build", "-o", bin, ".")

	base, logs := startApp(t, dir, bin)
	c := newClient(t, base, logs)

	// Guests are sent to the login page, while public generated controller works
	c.expect("GET", "/", nil, nil, 200, "Login")
	c.expect("GET", "/products", nil, nil, 200, `"controller":"Products"`)
	c.expect("GET", "/admin/users", nil, nil, 200, "Login")
	c.expect("GET", "/static/css/style.css", nil, nil, 200, ".login-container")

	// Login
	c.expect("POST", "/auth/dologin", form("email", "admin@admin.com", "password", "wrong"), nil, 200, "Invalid email or password")
	c.expect("POST", "/auth/dologin", form("email", "admin@admin.com", "password", "test-password-123"), nil, 200, "Welcome back, Admin User!")

	// Users CRUD
	c.expect("GET", "/admin/users", nil, nil, 200, "admin@admin.com")
	c.expect("GET", "/admin/users/create", nil, nil, 200, "Create User")
	c.expect("POST", "/admin/users/store", form("email", "jane@example.com", "password", "pw-123456", "first_name", "Jane", "last_name", "Doe", "role", "user"), nil, 200, "jane@example.com")
	c.expect("GET", "/admin/users/edit/2", nil, nil, 200, "jane@example.com")
	c.expect("POST", "/admin/users/update/2", form("email", "jane@example.com", "first_name", "Janet", "last_name", "Doe", "role", "user", "is_active", "on"), nil, 200, "Janet Doe")
	c.expect("GET", "/admin/users/delete/2", nil, nil, 404, "") // mutating action: POST only
	c.expect("POST", "/admin/users/delete/1", nil, htmx, 400, "cannot delete your own account")
	c.expect("POST", "/admin/users/delete/2", nil, htmx, 200, "")
	if body := c.expect("GET", "/admin/users", nil, nil, 200, "admin@admin.com"); strings.Contains(body, "jane@example.com") {
		t.Error("deleted user still listed")
	}

	// Settings
	c.expect("GET", "/admin/settings", nil, nil, 200, `value="smoke"`)
	c.expect("POST", "/admin/settings/update", form("site_name", "Renamed", "site_tagline", "t", "site_logo", ""), nil, 200, "Settings saved successfully!")
	c.expect("GET", "/admin/settings", nil, nil, 200, `value="Renamed"`)

	// Logout
	c.expect("GET", "/auth/logout", nil, nil, 200, "Login")
	c.expect("GET", "/admin/dashboard", nil, nil, 200, "Login")
}

var htmx = map[string]string{"HX-Request": "true"}

func form(kv ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return v
}

func goCmd(t *testing.T, dir string, env []string, args ...string) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// syncBuffer collects the app's console output.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func startApp(t *testing.T, dir, bin string) (string, *syncBuffer) {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	port := addr[strings.LastIndex(addr, ":"):]

	logs := &syncBuffer{}
	cmd := exec.Command(bin)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = logs, logs
	cmd.Env = append(os.Environ(),
		"APP_PORT="+port,
		"APP_URL=http://127.0.0.1"+port,
		"ADMIN_PASSWORD=test-password-123",
	)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})

	base := "http://127.0.0.1" + port
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if conn, err := net.Dial("tcp", "127.0.0.1"+port); err == nil {
			conn.Close()
			return base, logs
		}
	}
	t.Fatalf("app did not start\n%s", logs)
	return "", nil
}

type client struct {
	t    *testing.T
	base string
	http *http.Client
	logs *syncBuffer
}

func newClient(t *testing.T, base string, logs *syncBuffer) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: base, http: &http.Client{Jar: jar, Timeout: 10 * time.Second}, logs: logs}
}

// expect sends a request (following redirects) and checks the final status
// and that the body contains want. It returns the body.
func (c *client) expect(method, path string, data url.Values, headers map[string]string, status int, want string) string {
	c.t.Helper()

	var body io.Reader
	if data != nil {
		body = strings.NewReader(data.Encode())
	}
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		c.t.Fatal(err)
	}
	if data != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v\n%s", method, path, err, c.logs)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	text := string(raw)

	if resp.StatusCode != status || !strings.Contains(text, want) {
		c.t.Fatalf("%s %s: got %d (final URL %s), want %d containing %q\nbody:\n%s\napp output:\n%s",
			method, path, resp.StatusCode, resp.Request.URL.Path, status, want, truncate(text), c.logs)
	}
	return text
}

func truncate(s string) string {
	if len(s) > 2000 {
		return s[:2000] + fmt.Sprintf("... (%d bytes)", len(s))
	}
	return s
}
