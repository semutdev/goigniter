package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/semutdev/goigniter/system/core"
	"github.com/semutdev/goigniter/system/libraries/database"
	_ "github.com/semutdev/goigniter/system/libraries/database/drivers"
	"github.com/semutdev/goigniter/system/libraries/migration"
)

func runMigrateCmd(action string, args []string, stdout io.Writer) error {
	var migDir string
	var envFile string
	var workDir string
	var steps int

	fs := flag.NewFlagSet(action, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&migDir, "dir", "", "Migrations directory (default: ./database/migrations)")
	fs.StringVar(&envFile, "env", "", "Path to .env file (default: ./.env)")
	fs.StringVar(&workDir, "cwd", "", "Working directory (default: current directory)")
	if action == "migrate:rollback" {
		fs.IntVar(&steps, "steps", 0, "Number of migrations to roll back (default: latest batch)")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}

	if workDir == "" {
		var err error
		workDir, err = os.Getwd()
		if err != nil {
			return err
		}
	}
	if migDir == "" {
		migDir = filepath.Join(workDir, "database", "migrations")
	} else if !filepath.IsAbs(migDir) {
		migDir = filepath.Join(workDir, migDir)
	}
	if envFile == "" {
		envFile = filepath.Join(workDir, ".env")
	} else if !filepath.IsAbs(envFile) {
		envFile = filepath.Join(workDir, envFile)
	}

	cfg, err := loadProjectConfig(envFile)
	if err != nil {
		return err
	}

	driver := cfg.DBDriver()
	dsn := cfg.DBDSN()
	// Make relative SQLite DSN relative to workDir so --cwd works predictably.
	if driver == "sqlite" && dsn != ":memory:" && !filepath.IsAbs(dsn) {
		dsn = filepath.Join(workDir, dsn)
	}

	db, err := database.Open(driver, dsn)
	if err != nil {
		return fmt.Errorf("connect %s database: %w", driver, err)
	}
	defer db.Close()

	migrator := migration.New(db)
	if err := migrator.LoadDir(migDir); err != nil {
		return err
	}

	switch action {
	case "migrate":
		applied, err := migrator.Up()
		for _, id := range applied {
			fmt.Fprintf(stdout, "Migrated:  %s\n", id)
		}
		if err != nil {
			return err
		}
		if len(applied) == 0 {
			fmt.Fprintln(stdout, "Nothing to migrate (already up to date).")
		}
		return nil

	case "migrate:rollback":
		var rolled []string
		if steps > 0 {
			rolled, err = migrator.RollbackSteps(steps)
		} else {
			rolled, err = migrator.Rollback()
		}
		for _, id := range rolled {
			fmt.Fprintf(stdout, "Rolled back: %s\n", id)
		}
		if err != nil {
			return err
		}
		if len(rolled) == 0 {
			fmt.Fprintln(stdout, "Nothing to rollback.")
		}
		return nil

	case "migrate:reset":
		rolled, err := migrator.Reset()
		for _, id := range rolled {
			fmt.Fprintf(stdout, "Rolled back: %s\n", id)
		}
		if err != nil {
			return err
		}
		if len(rolled) == 0 {
			fmt.Fprintln(stdout, "Nothing to reset.")
		}
		return nil

	case "migrate:status":
		statuses, err := migrator.Status()
		if err != nil {
			return err
		}
		if len(statuses) == 0 {
			fmt.Fprintln(stdout, "No migrations found.")
			return nil
		}
		fmt.Fprintf(stdout, "%-10s %-6s %s\n", "Status", "Batch", "Migration")
		fmt.Fprintln(stdout, "--------------------------------------------------")
		for _, s := range statuses {
			state := "Pending"
			batchStr := "-"
			if s.Applied {
				state = "Applied"
				batchStr = fmt.Sprintf("%d", s.Batch)
			}
			label := s.Version + "_" + s.Name
			if s.Name == "" || s.Name == s.Version {
				label = s.Version
			}
			if s.Missing {
				label += " (missing file)"
			}
			fmt.Fprintf(stdout, "%-10s %-6s %s\n", state, batchStr, label)
		}
		return nil

	default:
		return fmt.Errorf("unknown migrate action %q", action)
	}
}

// loadProjectConfig reads envFile (if it exists) without mutating global OS env,
// giving precedence to any variables already set in the OS environment.
func loadProjectConfig(envFile string) (*core.Config, error) {
	merged := make(map[string]string)
	f, err := os.Open(envFile)
	if err == nil {
		parsed, parseErr := core.ParseEnv(f)
		_ = f.Close()
		if parseErr != nil {
			return nil, fmt.Errorf("parse %s: %w", envFile, parseErr)
		}
		for k, v := range parsed {
			if osVal, exists := os.LookupEnv(k); exists {
				merged[k] = osVal
			} else {
				merged[k] = v
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return core.NewConfig(merged), nil
}
