package database

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Errors returned when a query is built from unsafe input. Table names,
// column names, operators and sort directions are written into the SQL
// text (they cannot be bound as ? parameters), so they are validated
// instead of escaped.
var (
	ErrInvalidIdentifier = errors.New("database: invalid identifier")
	ErrInvalidOperator   = errors.New("database: invalid operator")
	ErrInvalidDirection  = errors.New("database: invalid sort direction, use ASC or DESC")
	ErrNoWhere           = errors.New("database: refusing UPDATE/DELETE without WHERE (use WhereRaw(\"1 = 1\") to affect all rows)")
)

// identifierRe matches name, table.name, schema.table.name and table.*.
var identifierRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*(\.\*)?$`)

// aliasRe matches "<identifier> AS <alias>" (AS is case-insensitive).
var aliasRe = regexp.MustCompile(`^(\S+)\s+(?i:as)\s+([A-Za-z_][A-Za-z0-9_]*)$`)

var whereOperators = map[string]bool{
	"=": true, "!=": true, "<>": true, "<": true, ">": true, "<=": true, ">=": true,
	"LIKE": true, "NOT LIKE": true,
}

var joinOperators = map[string]bool{
	"=": true, "!=": true, "<>": true, "<": true, ">": true, "<=": true, ">=": true,
}

func isIdentifier(s string) bool {
	return identifierRe.MatchString(s)
}

// isSelectable reports whether s is "*", an identifier, or an aliased identifier.
func isSelectable(s string) bool {
	s = strings.TrimSpace(s)
	if s == "*" || isIdentifier(s) {
		return true
	}
	m := aliasRe.FindStringSubmatch(s)
	return m != nil && isIdentifier(m[1])
}

func checkIdentifier(kind, s string) error {
	if !isIdentifier(s) {
		return fmt.Errorf("%w: %s %q", ErrInvalidIdentifier, kind, s)
	}
	return nil
}

// normalizeOperator upper-cases and collapses whitespace in op and checks
// it against allowed.
func normalizeOperator(op string, allowed map[string]bool) (string, error) {
	norm := strings.ToUpper(strings.Join(strings.Fields(op), " "))
	if !allowed[norm] {
		return "", fmt.Errorf("%w: %q", ErrInvalidOperator, op)
	}
	return norm, nil
}

// fail records the first error encountered while building the query.
// Execution methods return it instead of running the query.
func (b *Builder) fail(err error) {
	if b.err == nil && err != nil {
		b.err = err
	}
}

// Err returns the first error recorded while building the query, if any.
func (b *Builder) Err() error {
	return b.err
}
