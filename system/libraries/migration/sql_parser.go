package migration

import (
	"fmt"
	"strings"

	"github.com/semutdev/goigniter/system/libraries/database"
)

// splitVersionAndName splits a filename stem like "20261229080000_create_users"
// or "0001_init" into ("20261229080000", "create_users").
func splitVersionAndName(stem string) (version, name string, err error) {
	stem = strings.TrimSpace(stem)
	if stem == "" {
		return "", "", fmt.Errorf("empty migration filename")
	}
	idx := strings.IndexByte(stem, '_')
	if idx <= 0 {
		return stem, stem, nil
	}
	ver := strings.TrimSpace(stem[:idx])
	nm := strings.TrimSpace(stem[idx+1:])
	if ver == "" {
		return "", "", fmt.Errorf("missing version prefix in %q", stem)
	}
	if nm == "" {
		nm = ver
	}
	return ver, nm, nil
}

// parseAnnotatedSQL splits a single SQL file using `-- +goigniter Up` and `-- +goigniter Down`
// markers (also accepting `-- +goose Up` / `-- +goose Down` for compatibility).
// If no markers are present, the entire file is treated as the Up section.
func parseAnnotatedSQL(content string) (upSQL, downSQL string) {
	var upBuf, downBuf strings.Builder
	section := "up"
	sawMarker := false

	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)

		switch {
		case lower == "-- +goigniter up" || lower == "-- +goose up":
			sawMarker = true
			section = "up"
			continue
		case lower == "-- +goigniter down" || lower == "-- +goose down":
			sawMarker = true
			section = "down"
			continue
		}

		if section == "down" {
			downBuf.WriteString(line)
			downBuf.WriteByte('\n')
		} else {
			upBuf.WriteString(line)
			upBuf.WriteByte('\n')
		}
	}

	if !sawMarker {
		return content, ""
	}
	return upBuf.String(), downBuf.String()
}

// splitSQLStatements splits a SQL script into individual statements by semicolon ';',
// respecting single-quoted literals, double-quoted identifiers, backticks, line comments (--),
// and explicit `-- +goigniter StatementBegin` ... `-- +goigniter StatementEnd` blocks.
func splitSQLStatements(script string) []string {
	script = strings.ReplaceAll(script, "\r\n", "\n")
	lines := strings.Split(script, "\n")

	var stmts []string
	var cur strings.Builder
	inStatementBlock := false
	inSingle := false
	inDouble := false
	inBacktick := false

	flush := func() {
		s := strings.TrimSpace(cur.String())
		cur.Reset()
		if hasExecutableSQL(s) {
			stmts = append(stmts, s)
		}
	}

	for _, line := range lines {
		trimmedLower := strings.ToLower(strings.TrimSpace(line))
		if trimmedLower == "-- +goigniter statementbegin" || trimmedLower == "-- +goose statementbegin" {
			inStatementBlock = true
			continue
		}
		if trimmedLower == "-- +goigniter statementend" || trimmedLower == "-- +goose statementend" {
			inStatementBlock = false
			flush()
			continue
		}

		if inStatementBlock {
			cur.WriteString(line)
			cur.WriteByte('\n')
			continue
		}

		for i := 0; i < len(line); i++ {
			ch := line[i]

			if !inSingle && !inDouble && !inBacktick {
				// Line comment: rest of line is comment
				if ch == '-' && i+1 < len(line) && line[i+1] == '-' {
					break
				}
			}

			if inSingle {
				cur.WriteByte(ch)
				if ch == '\'' {
					if i+1 < len(line) && line[i+1] == '\'' {
						cur.WriteByte('\'')
						i++
						continue
					}
					inSingle = false
				}
				continue
			}

			if inDouble {
				cur.WriteByte(ch)
				if ch == '"' {
					if i+1 < len(line) && line[i+1] == '"' {
						cur.WriteByte('"')
						i++
						continue
					}
					inDouble = false
				}
				continue
			}

			if inBacktick {
				cur.WriteByte(ch)
				if ch == '`' {
					inBacktick = false
				}
				continue
			}

			switch ch {
			case '\'':
				inSingle = true
				cur.WriteByte(ch)
			case '"':
				inDouble = true
				cur.WriteByte(ch)
			case '`':
				inBacktick = true
				cur.WriteByte(ch)
			case ';':
				flush()
			default:
				cur.WriteByte(ch)
			}
		}
		cur.WriteByte('\n')
	}

	flush()
	return stmts
}

func hasExecutableSQL(s string) bool {
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "--") {
			continue
		}
		return true
	}
	return false
}

func execStatements(tx *database.DB, stmts []string) error {
	for _, stmt := range stmts {
		if _, err := tx.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
