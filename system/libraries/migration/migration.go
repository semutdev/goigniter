// Package migration provides tracked database schema migrations (Up, Rollback, Reset, Status)
// supporting SQL files (on disk or embed.FS) and programmatic Go migration functions.
package migration

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/semutdev/goigniter/system/libraries/database"
)

// DefaultTable is the default schema migration tracking table name.
const DefaultTable = "migrations"

// Migration defines a single versioned database migration.
type Migration struct {
	Version string
	Name    string
	Up      func(tx *database.DB) error
	Down    func(tx *database.DB) error
}

// MigrationStatus describes the current state of a migration.
type MigrationStatus struct {
	Version   string `json:"version"`
	Name      string `json:"name"`
	Applied   bool   `json:"applied"`
	Batch     int    `json:"batch"`
	AppliedAt int64  `json:"applied_at"`
	Missing   bool   `json:"missing"` // true if recorded in DB but definition file is missing
}

type appliedRecord struct {
	ID        int64  `db:"id"`
	Version   string `db:"version"`
	Name      string `db:"name"`
	Batch     int    `db:"batch"`
	AppliedAt int64  `db:"applied_at"`
}

// Option configures a Migrator.
type Option func(*Migrator)

// WithTable overrides the migration tracking table name (default "migrations").
func WithTable(table string) Option {
	return func(m *Migrator) {
		if strings.TrimSpace(table) != "" {
			m.table = strings.TrimSpace(table)
		}
	}
}

// Migrator manages and executes schema migrations against a database.DB.
type Migrator struct {
	db         *database.DB
	table      string
	migrations map[string]Migration
}

// New creates a new Migrator for db.
func New(db *database.DB, opts ...Option) *Migrator {
	m := &Migrator{
		db:         db,
		table:      DefaultTable,
		migrations: make(map[string]Migration),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

// Register adds programmatic Go migrations to the migrator.
func (m *Migrator) Register(list ...Migration) error {
	for _, mig := range list {
		ver := strings.TrimSpace(mig.Version)
		if ver == "" {
			return errors.New("migration: version cannot be empty")
		}
		if _, dup := m.migrations[ver]; dup {
			return fmt.Errorf("migration: duplicate version %q", ver)
		}
		mig.Version = ver
		if mig.Name == "" {
			mig.Name = ver
		}
		m.migrations[ver] = mig
	}
	return nil
}

// LoadDir loads `.sql` migration files from a filesystem directory.
// Supports both single-file (`-- +goigniter Up` / `-- +goigniter Down`)
// and paired (`<ver>_<name>.up.sql` / `<ver>_<name>.down.sql`) formats.
// If dir does not exist, LoadDir returns nil with zero migrations loaded.
func (m *Migrator) LoadDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("migration: stat %s: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("migration: %s is not a directory", dir)
	}
	return m.LoadFS(os.DirFS(dir), ".")
}

// LoadFS loads `.sql` migration files from an io/fs.FS (including embed.FS).
func (m *Migrator) LoadFS(fsys fs.FS, dir string) error {
	if dir == "" {
		dir = "."
	}
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return fmt.Errorf("migration: read dir %s: %w", dir, err)
	}

	type sqlPair struct {
		version string
		name    string
		upSQL   string
		downSQL string
	}
	pairs := make(map[string]*sqlPair)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		fname := entry.Name()
		if !strings.HasSuffix(strings.ToLower(fname), ".sql") {
			continue
		}

		fullPath := fname
		if dir != "." {
			fullPath = path.Join(dir, fname)
		}
		raw, err := fs.ReadFile(fsys, fullPath)
		if err != nil {
			return fmt.Errorf("migration: read %s: %w", fullPath, err)
		}
		content := string(raw)

		lower := strings.ToLower(fname)
		switch {
		case strings.HasSuffix(lower, ".up.sql"):
			base := fname[:len(fname)-len(".up.sql")]
			ver, name, err := splitVersionAndName(base)
			if err != nil {
				return fmt.Errorf("migration: %s: %w", fname, err)
			}
			p := pairs[ver]
			if p == nil {
				p = &sqlPair{version: ver, name: name}
				pairs[ver] = p
			}
			p.upSQL = content

		case strings.HasSuffix(lower, ".down.sql"):
			base := fname[:len(fname)-len(".down.sql")]
			ver, name, err := splitVersionAndName(base)
			if err != nil {
				return fmt.Errorf("migration: %s: %w", fname, err)
			}
			p := pairs[ver]
			if p == nil {
				p = &sqlPair{version: ver, name: name}
				pairs[ver] = p
			}
			p.downSQL = content

		default:
			base := fname[:len(fname)-len(".sql")]
			ver, name, err := splitVersionAndName(base)
			if err != nil {
				return fmt.Errorf("migration: %s: %w", fname, err)
			}
			upSQL, downSQL := parseAnnotatedSQL(content)
			if _, exists := pairs[ver]; exists {
				return fmt.Errorf("migration: conflicting files for version %q", ver)
			}
			pairs[ver] = &sqlPair{
				version: ver,
				name:    name,
				upSQL:   upSQL,
				downSQL: downSQL,
			}
		}
	}

	versions := make([]string, 0, len(pairs))
	for ver := range pairs {
		versions = append(versions, ver)
	}
	sort.Strings(versions)

	for _, ver := range versions {
		p := pairs[ver]
		upStmts := splitSQLStatements(p.upSQL)
		downStmts := splitSQLStatements(p.downSQL)

		mig := Migration{
			Version: p.version,
			Name:    p.name,
			Up: func(tx *database.DB) error {
				return execStatements(tx, upStmts)
			},
			Down: func(tx *database.DB) error {
				return execStatements(tx, downStmts)
			},
		}
		if err := m.Register(mig); err != nil {
			return err
		}
	}

	return nil
}

// EnsureTable creates the migration tracking table if it does not exist yet.
func (m *Migrator) EnsureTable() error {
	if m.db == nil {
		return errors.New("migration: database handle is nil")
	}

	driverName := "sqlite"
	if m.db.Driver() != nil {
		driverName = m.db.Driver().Name()
	}

	var ddl string
	switch driverName {
	case "mysql":
		ddl = fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			version VARCHAR(191) NOT NULL UNIQUE,
			name VARCHAR(255) NOT NULL,
			batch INT NOT NULL,
			applied_at BIGINT NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, m.table)
	case "postgres", "postgresql":
		ddl = fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id BIGSERIAL PRIMARY KEY,
			version VARCHAR(191) NOT NULL UNIQUE,
			name VARCHAR(255) NOT NULL,
			batch INT NOT NULL,
			applied_at BIGINT NOT NULL
		)`, m.table)
	default:
		ddl = fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			version TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			batch INTEGER NOT NULL,
			applied_at INTEGER NOT NULL
		)`, m.table)
	}

	_, err := m.db.Exec(ddl)
	return err
}

// Up applies all pending migrations in ascending version order under a new batch number.
// Returns the list of applied migration IDs ("<version>_<name>").
func (m *Migrator) Up() ([]string, error) {
	if err := m.EnsureTable(); err != nil {
		return nil, err
	}

	appliedMap, maxBatch, err := m.loadApplied()
	if err != nil {
		return nil, err
	}

	ordered := m.sortedMigrations()
	nextBatch := maxBatch + 1
	var ran []string

	for _, mig := range ordered {
		if _, done := appliedMap[mig.Version]; done {
			continue
		}

		err := m.db.Transaction(func(tx *database.DB) error {
			if mig.Up != nil {
				if err := mig.Up(tx); err != nil {
					return err
				}
			}
			return tx.Table(m.table).Insert(map[string]any{
				"version":    mig.Version,
				"name":       mig.Name,
				"batch":      nextBatch,
				"applied_at": time.Now().Unix(),
			})
		})
		if err != nil {
			return ran, fmt.Errorf("migration up %s_%s: %w", mig.Version, mig.Name, err)
		}

		ran = append(ran, formatMigrationID(mig.Version, mig.Name))
	}

	return ran, nil
}

// Rollback reverts all migrations from the latest applied batch in reverse order.
// Returns the list of rolled-back migration IDs.
func (m *Migrator) Rollback() ([]string, error) {
	if err := m.EnsureTable(); err != nil {
		return nil, err
	}

	records, maxBatch, err := m.loadAppliedList()
	if err != nil {
		return nil, err
	}
	if maxBatch == 0 || len(records) == 0 {
		return nil, nil
	}

	var target []appliedRecord
	for i := len(records) - 1; i >= 0; i-- {
		if records[i].Batch == maxBatch {
			target = append(target, records[i])
		}
	}

	return m.rollbackRecords(target)
}

// Down is an alias for Rollback (rolls back the latest batch).
func (m *Migrator) Down() ([]string, error) {
	return m.Rollback()
}

// RollbackSteps reverts up to steps most recently applied migrations in reverse order.
func (m *Migrator) RollbackSteps(steps int) ([]string, error) {
	if steps <= 0 {
		return m.Rollback()
	}
	if err := m.EnsureTable(); err != nil {
		return nil, err
	}

	records, _, err := m.loadAppliedList()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}

	var target []appliedRecord
	for i := len(records) - 1; i >= 0 && len(target) < steps; i-- {
		target = append(target, records[i])
	}
	return m.rollbackRecords(target)
}

// Reset reverts all applied migrations in reverse order.
func (m *Migrator) Reset() ([]string, error) {
	if err := m.EnsureTable(); err != nil {
		return nil, err
	}

	records, _, err := m.loadAppliedList()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}

	target := make([]appliedRecord, 0, len(records))
	for i := len(records) - 1; i >= 0; i-- {
		target = append(target, records[i])
	}
	return m.rollbackRecords(target)
}

// Refresh rolls back all applied migrations and re-runs Up().
func (m *Migrator) Refresh() ([]string, error) {
	if _, err := m.Reset(); err != nil {
		return nil, err
	}
	return m.Up()
}

// Status returns the ordered status of all registered and applied migrations.
func (m *Migrator) Status() ([]MigrationStatus, error) {
	if err := m.EnsureTable(); err != nil {
		return nil, err
	}

	appliedMap, _, err := m.loadApplied()
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	var out []MigrationStatus

	for _, mig := range m.sortedMigrations() {
		seen[mig.Version] = true
		if rec, ok := appliedMap[mig.Version]; ok {
			out = append(out, MigrationStatus{
				Version:   mig.Version,
				Name:      mig.Name,
				Applied:   true,
				Batch:     rec.Batch,
				AppliedAt: rec.AppliedAt,
			})
		} else {
			out = append(out, MigrationStatus{
				Version: mig.Version,
				Name:    mig.Name,
				Applied: false,
			})
		}
	}

	// Include any applied records whose migration files are no longer registered.
	var missingVers []string
	for ver := range appliedMap {
		if !seen[ver] {
			missingVers = append(missingVers, ver)
		}
	}
	sort.Strings(missingVers)
	for _, ver := range missingVers {
		rec := appliedMap[ver]
		out = append(out, MigrationStatus{
			Version:   rec.Version,
			Name:      rec.Name,
			Applied:   true,
			Batch:     rec.Batch,
			AppliedAt: rec.AppliedAt,
			Missing:   true,
		})
	}

	return out, nil
}

func (m *Migrator) rollbackRecords(target []appliedRecord) ([]string, error) {
	var rolledBack []string
	for _, rec := range target {
		mig, exists := m.migrations[rec.Version]
		if !exists {
			return rolledBack, fmt.Errorf("migration rollback: definition for applied version %q (%s) not found", rec.Version, rec.Name)
		}

		err := m.db.Transaction(func(tx *database.DB) error {
			if mig.Down != nil {
				if err := mig.Down(tx); err != nil {
					return err
				}
			}
			return tx.Table(m.table).Where("version", rec.Version).Delete()
		})
		if err != nil {
			return rolledBack, fmt.Errorf("migration down %s_%s: %w", rec.Version, rec.Name, err)
		}

		rolledBack = append(rolledBack, formatMigrationID(rec.Version, rec.Name))
	}
	return rolledBack, nil
}

func (m *Migrator) loadApplied() (map[string]appliedRecord, int, error) {
	list, maxBatch, err := m.loadAppliedList()
	if err != nil {
		return nil, 0, err
	}
	byVer := make(map[string]appliedRecord, len(list))
	for _, r := range list {
		byVer[r.Version] = r
	}
	return byVer, maxBatch, nil
}

func (m *Migrator) loadAppliedList() ([]appliedRecord, int, error) {
	var records []appliedRecord
	if err := m.db.Table(m.table).OrderBy("version", "ASC").Get(&records); err != nil {
		return nil, 0, err
	}
	maxBatch := 0
	for _, r := range records {
		if r.Batch > maxBatch {
			maxBatch = r.Batch
		}
	}
	return records, maxBatch, nil
}

func (m *Migrator) sortedMigrations() []Migration {
	vers := make([]string, 0, len(m.migrations))
	for v := range m.migrations {
		vers = append(vers, v)
	}
	sort.Strings(vers)

	out := make([]Migration, 0, len(vers))
	for _, v := range vers {
		out = append(out, m.migrations[v])
	}
	return out
}

func formatMigrationID(version, name string) string {
	if name == "" || name == version {
		return version
	}
	return version + "_" + name
}
