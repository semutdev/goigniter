package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
)

var identPartRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

func runMakeCmd(kind string, args []string, stdout io.Writer) error {
	var workDir string
	var force bool
	var migDir string

	fs := flag.NewFlagSet(kind, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&workDir, "cwd", "", "Project root directory")
	fs.BoolVar(&force, "force", false, "Overwrite existing file")
	if kind == "make:migration" {
		fs.StringVar(&migDir, "dir", "", "Migrations directory (default: ./database/migrations)")
	}

	var target string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		target, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if target == "" {
		target = fs.Arg(0)
	}
	target = strings.TrimSpace(target)
	if target == "" {
		return fmt.Errorf("usage: goigniter %s <name>", kind)
	}

	if workDir == "" {
		var err error
		workDir, err = os.Getwd()
		if err != nil {
			return err
		}
	}

	switch kind {
	case "make:controller":
		return makeController(workDir, target, force, stdout)
	case "make:model":
		return makeModel(workDir, target, force, stdout)
	case "make:migration":
		if migDir == "" {
			migDir = filepath.Join(workDir, "database", "migrations")
		} else if !filepath.IsAbs(migDir) {
			migDir = filepath.Join(workDir, migDir)
		}
		return makeMigration(workDir, migDir, target, force, stdout)
	default:
		return fmt.Errorf("unknown generator %q", kind)
	}
}

func makeController(workDir, rawName string, force bool, stdout io.Writer) error {
	cleaned := strings.Trim(filepath.ToSlash(rawName), "/")
	cleaned = strings.TrimSuffix(cleaned, ".go")
	parts := strings.Split(cleaned, "/")
	for _, p := range parts {
		if !identPartRe.MatchString(p) {
			return fmt.Errorf("invalid controller name %q", rawName)
		}
	}

	basePart := parts[len(parts)-1]
	structName := toPascalCase(basePart)
	fileSnake := toSnakeIdentifier(basePart)

	pkgName := "controllers"
	var prefixArg string
	relDir := filepath.Join("application", "controllers")

	if len(parts) > 1 {
		subParts := make([]string, len(parts)-1)
		for i, sp := range parts[:len(parts)-1] {
			subParts[i] = strings.ToLower(toSnakeIdentifier(sp))
		}
		pkgName = subParts[len(subParts)-1]
		prefixPath := strings.Join(subParts, "/")
		prefixArg = fmt.Sprintf(", %q", prefixPath)
		relDir = filepath.Join(append([]string{"application", "controllers"}, subParts...)...)
	}

	dest := filepath.Join(workDir, relDir, fileSnake+".go")
	routePreview := "/" + fileSnake
	if len(parts) > 1 {
		routePreview = "/" + strings.TrimPrefix(filepath.ToSlash(relDir), "application/controllers/") + "/" + fileSnake
	}

	content := fmt.Sprintf(`package %s

import (
	"net/http"

	"github.com/semutdev/goigniter/system/core"
)

func init() {
	core.Register(&%s{}%s)
}

type %s struct {
	core.Controller
}

// Index handles GET %s
func (ctrl *%s) Index() error {
	return ctrl.Ctx.JSON(http.StatusOK, core.Map{
		"controller": %q,
		"action":     "index",
	})
}
`, pkgName, structName, prefixArg, structName, routePreview, structName, structName)

	if err := writeGeneratedFile(dest, content, force); err != nil {
		return err
	}
	rel, _ := filepath.Rel(workDir, dest)
	if rel == "" {
		rel = dest
	}
	fmt.Fprintf(stdout, "Created controller: %s\n", filepath.ToSlash(rel))
	return nil
}

func makeModel(workDir, rawName string, force bool, stdout io.Writer) error {
	cleaned := strings.TrimSuffix(strings.TrimSpace(rawName), ".go")
	if !identPartRe.MatchString(cleaned) {
		return fmt.Errorf("invalid model name %q", rawName)
	}

	singularSnake := strings.TrimSuffix(toSnakeIdentifier(cleaned), "s")
	if singularSnake == "" {
		singularSnake = toSnakeIdentifier(cleaned)
	}
	structName := toPascalCase(singularSnake)
	pluralSnake := pluralizeSnake(singularSnake)
	pluralPascal := toPascalCase(pluralSnake)

	dest := filepath.Join(workDir, "application", "models", singularSnake+".go")

	content := fmt.Sprintf(`package models

import (
	"time"

	"github.com/semutdev/goigniter/system/libraries/database"
	"github.com/semutdev/goigniter/system/libraries/pagination"
)

type %s struct {
	ID        int64 `+"`"+`db:"id" json:"id"`+"`"+`
	Name      string `+"`"+`db:"name" json:"name"`+"`"+`
	CreatedAt int64 `+"`"+`db:"created_at" json:"created_at"`+"`"+`
	UpdatedAt int64 `+"`"+`db:"updated_at" json:"updated_at"`+"`"+`
}

func Find%sByID(db *database.DB, id int64) (*%s, error) {
	return database.FirstOf[%s](db.Table(%q).Where("id", id))
}

func Paginate%s(db *database.DB, page, perPage int) ([]%s, *pagination.Result, error) {
	return database.PaginateAll[%s](
		db.Table(%q).OrderBy("id", "DESC"),
		page,
		perPage,
	)
}

func Create%s(db *database.DB, item *%s) error {
	now := time.Now().Unix()
	if item.CreatedAt == 0 {
		item.CreatedAt = now
	}
	item.UpdatedAt = now

	id, err := db.Table(%q).InsertStructGetId(item)
	if err != nil {
		return err
	}
	item.ID = id
	return nil
}

func Update%s(db *database.DB, item *%s) error {
	item.UpdatedAt = time.Now().Unix()
	return db.Table(%q).Where("id", item.ID).UpdateStruct(item)
}

func Delete%s(db *database.DB, id int64) error {
	return db.Table(%q).Where("id", id).Delete()
}
`,
		structName,
		structName, structName, structName, pluralSnake,
		pluralPascal, structName, structName, pluralSnake,
		structName, structName, pluralSnake,
		structName, structName, pluralSnake,
		structName, pluralSnake,
	)

	if err := writeGeneratedFile(dest, content, force); err != nil {
		return err
	}
	rel, _ := filepath.Rel(workDir, dest)
	if rel == "" {
		rel = dest
	}
	fmt.Fprintf(stdout, "Created model: %s\n", filepath.ToSlash(rel))
	return nil
}

func makeMigration(workDir, migDir, rawName string, force bool, stdout io.Writer) error {
	cleaned := strings.TrimSuffix(strings.TrimSpace(rawName), ".sql")
	snake := toSnakeIdentifier(cleaned)
	if snake == "" || !identPartRe.MatchString(snake) {
		return fmt.Errorf("invalid migration name %q", rawName)
	}

	cfg, _ := loadProjectConfig(filepath.Join(workDir, ".env"))
	driver := "sqlite"
	if cfg != nil {
		driver = cfg.DBDriver()
	}

	ts := time.Now().UTC().Format("20060102150405")
	filename := fmt.Sprintf("%s_%s.sql", ts, snake)
	dest := filepath.Join(migDir, filename)

	upBody, downBody := defaultMigrationSQL(snake, driver)
	content := fmt.Sprintf("-- +goigniter Up\n%s\n\n-- +goigniter Down\n%s\n", upBody, downBody)

	if err := writeGeneratedFile(dest, content, force); err != nil {
		return err
	}
	rel, _ := filepath.Rel(workDir, dest)
	if rel == "" {
		rel = dest
	}
	fmt.Fprintf(stdout, "Created migration: %s\n", filepath.ToSlash(rel))
	return nil
}

func defaultMigrationSQL(snakeName, driver string) (up, down string) {
	// Detect "create_<table_name>_table" or "create_<table_name>"
	if strings.HasPrefix(snakeName, "create_") {
		tbl := strings.TrimPrefix(snakeName, "create_")
		tbl = strings.TrimSuffix(tbl, "_table")
		if tbl != "" && identPartRe.MatchString(tbl) {
			switch driver {
			case "mysql":
				up = fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at BIGINT NOT NULL DEFAULT 0,
    updated_at BIGINT NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`, tbl)
			case "postgres", "postgresql":
				up = fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at BIGINT NOT NULL DEFAULT 0,
    updated_at BIGINT NOT NULL DEFAULT 0
);`, tbl)
			default:
				up = fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    created_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0
);`, tbl)
			}
			down = fmt.Sprintf("DROP TABLE IF EXISTS %s;", tbl)
			return up, down
		}
	}

	return "-- Write your UP SQL statements here;", "-- Write your DOWN SQL statements here;"
}

func writeGeneratedFile(dest, content string, force bool) error {
	if !force {
		if _, err := os.Stat(dest); err == nil {
			return fmt.Errorf("file %q already exists (use --force to overwrite)", dest)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dest, []byte(content), 0o644)
}

func toSnakeIdentifier(s string) string {
	s = strings.ReplaceAll(s, "-", "_")
	var out strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 && s[i-1] != '_' && !unicode.IsUpper(rune(s[i-1])) {
				out.WriteByte('_')
			}
			out.WriteRune(unicode.ToLower(r))
		} else {
			out.WriteRune(r)
		}
	}
	res := strings.Trim(out.String(), "_")
	for strings.Contains(res, "__") {
		res = strings.ReplaceAll(res, "__", "_")
	}
	return res
}

func toPascalCase(s string) string {
	snake := toSnakeIdentifier(s)
	parts := strings.Split(snake, "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	return b.String()
}

func pluralizeSnake(s string) string {
	if strings.HasSuffix(s, "y") && len(s) > 1 && !strings.ContainsRune("aeiou", rune(s[len(s)-2])) {
		return s[:len(s)-1] + "ies"
	}
	if strings.HasSuffix(s, "s") || strings.HasSuffix(s, "x") || strings.HasSuffix(s, "ch") || strings.HasSuffix(s, "sh") {
		return s + "es"
	}
	return s + "s"
}
