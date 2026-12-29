package database

import (
	"strings"

	"github.com/semutdev/goigniter/system/libraries/database/drivers"
)

// Rebind converts "?" parameter placeholders in query into the active driver's
// placeholder syntax (e.g. "$1, $2, ..." for PostgreSQL), ignoring "?" inside
// single- or double-quoted SQL literals.
func (db *DB) Rebind(query string) string {
	if db == nil {
		return query
	}
	return rebindQuery(query, db.driver)
}

func (b *Builder) rebind(query string) string {
	if b == nil || b.db == nil {
		return query
	}
	return rebindQuery(query, b.db.driver)
}

func (b *Builder) usesReturningID() bool {
	if b == nil || b.db == nil || b.db.driver == nil {
		return false
	}
	name := b.db.driver.Name()
	return name == "postgres" || name == "postgresql"
}

func rebindQuery(query string, drv drivers.Driver) string {
	if drv == nil || drv.Placeholder(1) == "?" || !strings.Contains(query, "?") {
		return query
	}

	var out strings.Builder
	out.Grow(len(query) + 16)

	paramIdx := 1
	inSingleQuote := false
	inDoubleQuote := false

	for i := 0; i < len(query); i++ {
		ch := query[i]

		if inSingleQuote {
			out.WriteByte(ch)
			if ch == '\'' {
				// Escaped single quote '' inside string literal
				if i+1 < len(query) && query[i+1] == '\'' {
					out.WriteByte('\'')
					i++
					continue
				}
				inSingleQuote = false
			}
			continue
		}

		if inDoubleQuote {
			out.WriteByte(ch)
			if ch == '"' {
				if i+1 < len(query) && query[i+1] == '"' {
					out.WriteByte('"')
					i++
					continue
				}
				inDoubleQuote = false
			}
			continue
		}

		switch ch {
		case '\'':
			inSingleQuote = true
			out.WriteByte(ch)
		case '"':
			inDoubleQuote = true
			out.WriteByte(ch)
		case '?':
			out.WriteString(drv.Placeholder(paramIdx))
			paramIdx++
		default:
			out.WriteByte(ch)
		}
	}

	return out.String()
}
