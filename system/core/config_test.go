package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseEnv(t *testing.T) {
	input := "\xef\xbb\xbf" + `
# Application settings
APP_ENV=production
export APP_PORT=9090
APP_NAME="GoIgniter App\nLine2"
SINGLE_QUOTED='literal # not a comment \n'
UNQUOTED=hello_world # inline comment
EMPTY_VAL=
SPACED_KEY = spaced value
`
	got, err := ParseEnv(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseEnv error: %v", err)
	}

	checks := map[string]string{
		"APP_ENV":       "production",
		"APP_PORT":      "9090",
		"APP_NAME":      "GoIgniter App\nLine2",
		"SINGLE_QUOTED": `literal # not a comment \n`,
		"UNQUOTED":      "hello_world",
		"EMPTY_VAL":     "",
		"SPACED_KEY":    "spaced value",
	}
	for k, want := range checks {
		if got[k] != want {
			t.Errorf("got[%q] = %q, want %q", k, got[k], want)
		}
	}
}

func TestParseEnvErrors(t *testing.T) {
	badInputs := []string{
		"NO_EQUALS_SIGN",
		`=missing_key`,
		`BAD KEY=val`,
		`KEY="unterminated`,
		`KEY='unterminated`,
		`KEY="closed" trailing`,
	}
	for _, in := range badInputs {
		if _, err := ParseEnv(strings.NewReader(in)); err == nil {
			t.Errorf("ParseEnv(%q) succeeded, expected error", in)
		}
	}
}

func TestLoadEnvRespectsExistingOSEnv(t *testing.T) {
	dir := t.TempDir()
	envFile := filepath.Join(dir, ".env")
	content := "GI_TEST_EXISTING=from_file\nGI_TEST_NEW=from_file_new\n"
	if err := os.WriteFile(envFile, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GI_TEST_EXISTING", "from_os")
	os.Unsetenv("GI_TEST_NEW")
	t.Cleanup(func() { os.Unsetenv("GI_TEST_NEW") })

	if err := LoadEnv(envFile); err != nil {
		t.Fatalf("LoadEnv failed: %v", err)
	}
	if got := os.Getenv("GI_TEST_EXISTING"); got != "from_os" {
		t.Errorf("OS env should win: got %q, want %q", got, "from_os")
	}
	if got := os.Getenv("GI_TEST_NEW"); got != "from_file_new" {
		t.Errorf("new var from .env: got %q, want %q", got, "from_file_new")
	}

	if err := OverloadEnv(envFile); err != nil {
		t.Fatalf("OverloadEnv failed: %v", err)
	}
	if got := os.Getenv("GI_TEST_EXISTING"); got != "from_file" {
		t.Errorf("OverloadEnv should overwrite: got %q, want %q", got, "from_file")
	}
}

func TestLoadEnvMissingImplicitFileIsIgnored(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })

	if err := LoadEnv(); err != nil {
		t.Errorf("implicit LoadEnv() with no .env should return nil, got %v", err)
	}
	if err := LoadEnv("nonexistent.env"); err == nil {
		t.Error("explicit LoadEnv(nonexistent.env) should return error")
	}
}

func TestConfigTypedAccessorsAndStandardHelpers(t *testing.T) {
	cfg := NewConfig(map[string]string{
		"APP_ENV":     "prod",
		"APP_PORT":    "8081",
		"MAX_ITEMS":   "25",
		"BIG_NUM":     "9876543210",
		"RATIO":       "0.75",
		"FEATURE_ON":  "yes",
		"FEATURE_OFF": "off",
		"TIMEOUT":     "15s",
		"TIMEOUT_SEC": "30",
		"TAGS":        "go, web , ci3 ",
		"DB_DRIVER":   "MYSQL",
		"DB_USER":     "admin",
		"DB_PASS":     "secret",
		"DB_NAME":     "shop",
	})

	if cfg.Int("MAX_ITEMS", 10) != 25 || cfg.Int("MISSING_INT", 10) != 10 {
		t.Errorf("Int accessor failed")
	}
	if cfg.Int64("BIG_NUM") != 9876543210 {
		t.Errorf("Int64 accessor failed")
	}
	if cfg.Float64("RATIO") != 0.75 {
		t.Errorf("Float64 accessor failed")
	}
	if !cfg.Bool("FEATURE_ON") || cfg.Bool("FEATURE_OFF", true) || !cfg.Bool("MISSING_BOOL", true) {
		t.Errorf("Bool accessor failed")
	}
	if cfg.Duration("TIMEOUT") != 15*time.Second || cfg.Duration("TIMEOUT_SEC") != 30*time.Second {
		t.Errorf("Duration accessor failed")
	}
	tags := cfg.Strings("TAGS", ",")
	if len(tags) != 3 || tags[0] != "go" || tags[1] != "web" || tags[2] != "ci3" {
		t.Errorf("Strings accessor = %v", tags)
	}

	if !cfg.IsProduction() || cfg.Env() != EnvProduction || cfg.Debug() {
		t.Errorf("Env/IsProduction/Debug unexpected for prod: env=%s debug=%v", cfg.Env(), cfg.Debug())
	}
	if cfg.Port() != ":8081" {
		t.Errorf("Port() = %q, want :8081", cfg.Port())
	}
	if cfg.AppURL() != "http://localhost:8081" {
		t.Errorf("AppURL() = %q", cfg.AppURL())
	}
	if cfg.DBDriver() != "mysql" {
		t.Errorf("DBDriver() = %q", cfg.DBDriver())
	}
	wantDSN := "admin:secret@tcp(127.0.0.1:3306)/shop?charset=utf8mb4&parseTime=True&loc=Local"
	if got := cfg.DBDSN(); got != wantDSN {
		t.Errorf("DBDSN() = %q, want %q", got, wantDSN)
	}

	app := New()
	app.SetConfig(cfg)
	if !app.IsProduction() || app.IsDevelopment() || app.IsTest() {
		t.Errorf("Application environment helpers mismatch")
	}
}
