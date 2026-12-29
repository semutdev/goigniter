package drivers

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq" // Pure-Go PostgreSQL driver (no CGO required)
)

// PostgresDriver implements the Driver interface for PostgreSQL.
type PostgresDriver struct{}

func init() {
	pg := &PostgresDriver{}
	Register("postgres", pg)
	Register("postgresql", pg)
}

// Open creates a new PostgreSQL database connection.
// DSN format: postgres://user:password@localhost:5432/dbname?sslmode=disable
func (d *PostgresDriver) Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("postgres: failed to ping database: %w", err)
	}

	return db, nil
}

// Placeholder returns "$1", "$2", ... for PostgreSQL (1-indexed).
func (d *PostgresDriver) Placeholder(index int) string {
	return fmt.Sprintf("$%d", index)
}

// Name returns the canonical driver name ("postgres").
func (d *PostgresDriver) Name() string {
	return "postgres"
}
