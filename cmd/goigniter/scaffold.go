package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"

	"github.com/semutdev/goigniter/system/core"
)

//go:embed templates
var templateFS embed.FS

// Options configures a new project.
type Options struct {
	Name   string // project and directory name
	Dir    string // parent directory; the project goes in Dir/Name
	Module string // Go module path (default: Name)

	DB     string // "sqlite", "mysql", or "postgres"
	DBHost string
	DBPort string
	DBUser string
	DBPass string
	DBName string

	// Version is the goigniter version written to go.mod
	// (default: the version this CLI was built from).
	Version string
	// Local, if set, adds a replace directive pointing go.mod at a local
	// goigniter checkout (for framework development and tests).
	Local string
}

// file maps an embedded template to its path in the generated project.
type file struct {
	tmpl, out string
}

var projectFiles = []file{
	{"gomod.tmpl", "go.mod"},
	{"env.tmpl", ".env"},
	{"env.example.tmpl", ".env.example"},
	{"gitignore.tmpl", ".gitignore"},
	{"main.go.tmpl", "main.go"},

	{"database.go.tmpl", "application/config/database.go"},
	{"user.go.tmpl", "application/models/user.go"},
	{"setting.go.tmpl", "application/models/setting.go"},
	{"auth.go.tmpl", "application/controllers/auth.go"},
	{"dashboard.go.tmpl", "application/controllers/admin/dashboard.go"},
	{"users.go.tmpl", "application/controllers/admin/users.go"},
	{"settings.go.tmpl", "application/controllers/admin/settings.go"},
	{"auth_lib.go.tmpl", "application/libs/auth.go"},
	{"seed.go.tmpl", "database/seed.go"},
	{"init_migration.sql.tmpl", "database/migrations/0001_create_initial_tables.sql"},

	{"login.html.tmpl", "application/views/auth/login.html"},
	{"dashboard.html.tmpl", "application/views/admin/dashboard.html"},
	{"users_index.html.tmpl", "application/views/admin/users/index.html"},
	{"users_form.html.tmpl", "application/views/admin/users/_form.html"},
	{"settings_index.html.tmpl", "application/views/admin/settings/index.html"},
	{"header.html.tmpl", "application/views/admin/partials/_header.html"},
	{"sidebar.html.tmpl", "application/views/admin/partials/_sidebar.html"},

	{"style.css.tmpl", "public/css/style.css"},
}

var nameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// Scaffold creates a new project and returns its directory.
func Scaffold(opts Options) (string, error) {
	if !nameRe.MatchString(opts.Name) {
		return "", fmt.Errorf("invalid project name %q: use letters, digits, '-' and '_', starting with a letter", opts.Name)
	}
	if opts.Module == "" {
		opts.Module = opts.Name
	}
	if opts.Version == "" {
		opts.Version = cliVersion()
	}
	opts.DB = strings.ToLower(strings.TrimSpace(opts.DB))
	if opts.DB == "" {
		opts.DB = "sqlite"
	}
	if opts.DB == "postgresql" {
		opts.DB = "postgres"
	}
	if opts.DBHost == "" {
		opts.DBHost = "127.0.0.1"
	}
	if opts.DBPort == "" {
		if opts.DB == "postgres" {
			opts.DBPort = "5432"
		} else {
			opts.DBPort = "3306"
		}
	}
	if opts.DBUser == "" {
		if opts.DB == "postgres" {
			opts.DBUser = "postgres"
		} else {
			opts.DBUser = "root"
		}
	}

	dsn, err := buildDSN(opts)
	if err != nil {
		return "", err
	}

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", fmt.Errorf("generate APP_KEY: %w", err)
	}

	projectDir := filepath.Join(opts.Dir, opts.Name)
	if _, err := os.Stat(projectDir); err == nil {
		return "", fmt.Errorf("directory %q already exists", projectDir)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	// Placeholders are replaced literally (not with text/template) because
	// the view templates contain their own {{ }} actions.
	replacer := strings.NewReplacer(
		"{{.AppName}}", opts.Name,
		"{{.ModulePath}}", opts.Module,
		"{{.GoIgniterVersion}}", opts.Version,
		"{{.DbType}}", opts.DB,
		"{{.DbDsn}}", dsn,
		"{{.AppKey}}", hex.EncodeToString(key),
		"{{.InitMigrationSQL}}", buildInitMigrationSQL(opts.DB),
	)

	for _, f := range projectFiles {
		raw, err := templateFS.ReadFile("templates/" + f.tmpl)
		if err != nil {
			return "", err
		}
		content := replacer.Replace(string(raw))
		if f.out == "go.mod" && opts.Local != "" {
			local, err := filepath.Abs(opts.Local)
			if err != nil {
				return "", err
			}
			content += "\nreplace github.com/semutdev/goigniter => " + filepath.ToSlash(local) + "\n"
		}

		dest := filepath.Join(projectDir, filepath.FromSlash(f.out))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return "", err
		}
		perm := os.FileMode(0o644)
		if f.out == ".env" {
			perm = 0o600 // contains APP_KEY and database credentials
		}
		if err := os.WriteFile(dest, []byte(content), perm); err != nil {
			return "", err
		}
	}

	return projectDir, nil
}

func buildDSN(opts Options) (string, error) {
	dbName := opts.DBName
	if dbName == "" {
		dbName = strings.ReplaceAll(opts.Name, "-", "_")
	}
	auth := opts.DBUser
	if opts.DBPass != "" {
		auth += ":" + opts.DBPass
	}

	switch opts.DB {
	case "sqlite":
		return "./app.db", nil
	case "mysql":
		return fmt.Sprintf("%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			auth, opts.DBHost, opts.DBPort, dbName), nil
	case "postgres":
		return fmt.Sprintf("postgres://%s@%s:%s/%s?sslmode=disable",
			auth, opts.DBHost, opts.DBPort, dbName), nil
	default:
		return "", fmt.Errorf("unknown database %q: use sqlite, mysql, or postgres", opts.DB)
	}
}

func buildInitMigrationSQL(dbType string) string {
	switch dbType {
	case "mysql":
		return `-- +goigniter Up
CREATE TABLE IF NOT EXISTS users (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) DEFAULT '',
    last_name VARCHAR(100) DEFAULT '',
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    is_active TINYINT(1) NOT NULL DEFAULT 1,
    created_at BIGINT NOT NULL DEFAULT 0,
    updated_at BIGINT NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS settings (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    setting_key VARCHAR(100) NOT NULL UNIQUE,
    setting_value TEXT,
    created_at BIGINT NOT NULL DEFAULT 0,
    updated_at BIGINT NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goigniter Down
DROP TABLE IF EXISTS settings;
DROP TABLE IF EXISTS users;`

	case "postgres":
		return `-- +goigniter Up
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) DEFAULT '',
    last_name VARCHAR(100) DEFAULT '',
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at BIGINT NOT NULL DEFAULT 0,
    updated_at BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS settings (
    id BIGSERIAL PRIMARY KEY,
    setting_key VARCHAR(100) NOT NULL UNIQUE,
    setting_value TEXT DEFAULT '',
    created_at BIGINT NOT NULL DEFAULT 0,
    updated_at BIGINT NOT NULL DEFAULT 0
);

-- +goigniter Down
DROP TABLE IF EXISTS settings;
DROP TABLE IF EXISTS users;`

	default:
		return `-- +goigniter Up
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    first_name TEXT DEFAULT '',
    last_name TEXT DEFAULT '',
    role TEXT NOT NULL DEFAULT 'user',
    is_active INTEGER NOT NULL DEFAULT 1,
    created_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    setting_key TEXT NOT NULL UNIQUE,
    setting_value TEXT DEFAULT '',
    created_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0
);

-- +goigniter Down
DROP TABLE IF EXISTS settings;
DROP TABLE IF EXISTS users;`
	}
}

// cliVersion returns the goigniter version this binary was built from:
// the module version when installed with "go install ...@version",
// otherwise the framework's Version constant. Versions stamped from a
// local checkout (e.g. "+dirty") cannot be downloaded, so they are skipped.
func cliVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" && !strings.Contains(v, "+") {
			return v
		}
	}
	return "v" + core.Version
}
