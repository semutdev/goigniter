package database

import (
	"fmt"
	"strings"
)

// Builder represents a query builder.
type Builder struct {
	db          *DB
	table       string
	columns     []string
	wheres      []whereClause
	orders      []orderClause
	joins       []joinClause
	limitVal    int
	offsetVal   int
	groupByVal  []string
	havingVal   string
	havingArgs  []any
	err         error
}

type whereClause struct {
	column   string
	operator string
	value    any
	boolean  string // "AND" or "OR"
	isRaw    bool
	rawSQL   string
}

type orderClause struct {
	column    string
	direction string
}

type joinClause struct {
	joinType string // "INNER", "LEFT", "RIGHT"
	table    string
	col1     string
	operator string
	col2     string
}

// newBuilder creates a new query builder.
func newBuilder(db *DB, table string) *Builder {
	b := &Builder{
		db:      db,
		table:   table,
		columns: []string{"*"},
	}
	if !isSelectable(table) || table == "*" {
		b.fail(fmt.Errorf("%w: table %q", ErrInvalidIdentifier, table))
	}
	return b
}

// Select specifies which columns to select.
// Each column must be "*", a name ("id", "users.name", "users.*") or an
// aliased name ("users.name AS user_name"). Use SelectRaw for expressions.
func (b *Builder) Select(columns ...string) *Builder {
	for _, col := range columns {
		if !isSelectable(col) {
			b.fail(fmt.Errorf("%w: column %q (use SelectRaw for expressions)", ErrInvalidIdentifier, col))
		}
	}
	b.columns = columns
	return b
}

// SelectRaw sets a raw SELECT expression, e.g. "COUNT(*) AS total".
// The expression is not validated: never build it from user input.
func (b *Builder) SelectRaw(expr string) *Builder {
	b.columns = []string{expr}
	return b
}

// Where adds a WHERE clause.
func (b *Builder) Where(args ...any) *Builder {
	b.addWhere("AND", args...)
	return b
}

// OrWhere adds an OR WHERE clause.
func (b *Builder) OrWhere(args ...any) *Builder {
	b.addWhere("OR", args...)
	return b
}

func (b *Builder) addWhere(boolean string, args ...any) {
	var w whereClause
	w.boolean = boolean

	switch len(args) {
	case 2:
		// Where("column", value) -> column = value
		w.operator = "="
		w.value = args[1]
	case 3:
		// Where("column", ">", value) -> column > value
		op, ok := args[1].(string)
		if !ok {
			b.fail(fmt.Errorf("%w: operator must be a string", ErrInvalidOperator))
			return
		}
		norm, err := normalizeOperator(op, whereOperators)
		if err != nil {
			b.fail(err)
			return
		}
		w.operator = norm
		w.value = args[2]
	default:
		b.fail(fmt.Errorf("database: Where expects 2 or 3 arguments, got %d", len(args)))
		return
	}

	column, ok := args[0].(string)
	if !ok {
		b.fail(fmt.Errorf("%w: column must be a string", ErrInvalidIdentifier))
		return
	}
	if err := checkIdentifier("column", column); err != nil {
		b.fail(err)
		return
	}
	w.column = column

	b.wheres = append(b.wheres, w)
}

// WhereIn adds a WHERE IN clause.
func (b *Builder) WhereIn(column string, values any) *Builder {
	b.fail(checkIdentifier("column", column))
	b.wheres = append(b.wheres, whereClause{
		column:   column,
		operator: "IN",
		value:    values,
		boolean:  "AND",
	})
	return b
}

// WhereNotIn adds a WHERE NOT IN clause.
func (b *Builder) WhereNotIn(column string, values any) *Builder {
	b.fail(checkIdentifier("column", column))
	b.wheres = append(b.wheres, whereClause{
		column:   column,
		operator: "NOT IN",
		value:    values,
		boolean:  "AND",
	})
	return b
}

// WhereNull adds a WHERE IS NULL clause.
func (b *Builder) WhereNull(column string) *Builder {
	b.fail(checkIdentifier("column", column))
	b.wheres = append(b.wheres, whereClause{
		column:   column,
		operator: "IS NULL",
		boolean:  "AND",
	})
	return b
}

// WhereNotNull adds a WHERE IS NOT NULL clause.
func (b *Builder) WhereNotNull(column string) *Builder {
	b.fail(checkIdentifier("column", column))
	b.wheres = append(b.wheres, whereClause{
		column:   column,
		operator: "IS NOT NULL",
		boolean:  "AND",
	})
	return b
}

// WhereRaw adds a raw WHERE clause. Pass values as ? arguments; the SQL
// text itself is not validated, so never build it from user input.
func (b *Builder) WhereRaw(sql string, args ...any) *Builder {
	b.wheres = append(b.wheres, whereClause{
		isRaw:   true,
		rawSQL:  sql,
		value:   args,
		boolean: "AND",
	})
	return b
}

// OrderBy adds an ORDER BY clause. Direction must be "ASC" or "DESC"
// (case-insensitive); an empty direction means ASC.
func (b *Builder) OrderBy(column, direction string) *Builder {
	b.fail(checkIdentifier("column", column))
	dir := strings.ToUpper(strings.TrimSpace(direction))
	if dir == "" {
		dir = "ASC"
	}
	if dir != "ASC" && dir != "DESC" {
		b.fail(fmt.Errorf("%w: %q", ErrInvalidDirection, direction))
		dir = "ASC"
	}
	b.orders = append(b.orders, orderClause{
		column:    column,
		direction: dir,
	})
	return b
}

// Limit sets the LIMIT clause.
func (b *Builder) Limit(limit int) *Builder {
	b.limitVal = limit
	return b
}

// Offset sets the OFFSET clause.
func (b *Builder) Offset(offset int) *Builder {
	b.offsetVal = offset
	return b
}

// GroupBy sets the GROUP BY clause.
func (b *Builder) GroupBy(columns ...string) *Builder {
	for _, col := range columns {
		b.fail(checkIdentifier("column", col))
	}
	b.groupByVal = columns
	return b
}

// Having sets the HAVING clause. Like WhereRaw, the SQL text is not
// validated: pass values as ? arguments.
func (b *Builder) Having(sql string, args ...any) *Builder {
	b.havingVal = sql
	b.havingArgs = args
	return b
}

// Join adds an INNER JOIN clause.
func (b *Builder) Join(table, col1, operator, col2 string) *Builder {
	return b.addJoin("INNER", table, col1, operator, col2)
}

// LeftJoin adds a LEFT JOIN clause.
func (b *Builder) LeftJoin(table, col1, operator, col2 string) *Builder {
	return b.addJoin("LEFT", table, col1, operator, col2)
}

// RightJoin adds a RIGHT JOIN clause.
func (b *Builder) RightJoin(table, col1, operator, col2 string) *Builder {
	return b.addJoin("RIGHT", table, col1, operator, col2)
}

func (b *Builder) addJoin(joinType, table, col1, operator, col2 string) *Builder {
	if !isSelectable(table) || table == "*" {
		b.fail(fmt.Errorf("%w: table %q", ErrInvalidIdentifier, table))
	}
	b.fail(checkIdentifier("column", col1))
	b.fail(checkIdentifier("column", col2))
	op, err := normalizeOperator(operator, joinOperators)
	b.fail(err)
	b.joins = append(b.joins, joinClause{
		joinType: joinType,
		table:    table,
		col1:     col1,
		operator: op,
		col2:     col2,
	})
	return b
}

// buildSelect builds a SELECT query.
func (b *Builder) buildSelect() (string, []any) {
	var args []any
	var sql strings.Builder

	// SELECT columns
	sql.WriteString("SELECT ")
	sql.WriteString(strings.Join(b.columns, ", "))

	// FROM table
	sql.WriteString(" FROM ")
	sql.WriteString(b.table)

	// JOINs
	for _, j := range b.joins {
		sql.WriteString(fmt.Sprintf(" %s JOIN %s ON %s %s %s",
			j.joinType, j.table, j.col1, j.operator, j.col2))
	}

	// WHERE
	if len(b.wheres) > 0 {
		sql.WriteString(" WHERE ")
		whereSQL, whereArgs := b.buildWheres()
		sql.WriteString(whereSQL)
		args = append(args, whereArgs...)
	}

	// GROUP BY
	if len(b.groupByVal) > 0 {
		sql.WriteString(" GROUP BY ")
		sql.WriteString(strings.Join(b.groupByVal, ", "))
	}

	// HAVING
	if b.havingVal != "" {
		sql.WriteString(" HAVING ")
		sql.WriteString(b.havingVal)
		args = append(args, b.havingArgs...)
	}

	// ORDER BY
	if len(b.orders) > 0 {
		sql.WriteString(" ORDER BY ")
		var orderParts []string
		for _, o := range b.orders {
			orderParts = append(orderParts, fmt.Sprintf("%s %s", o.column, o.direction))
		}
		sql.WriteString(strings.Join(orderParts, ", "))
	}

	// LIMIT
	if b.limitVal > 0 {
		sql.WriteString(fmt.Sprintf(" LIMIT %d", b.limitVal))
	}

	// OFFSET
	if b.offsetVal > 0 {
		sql.WriteString(fmt.Sprintf(" OFFSET %d", b.offsetVal))
	}

	return sql.String(), args
}

func (b *Builder) buildWheres() (string, []any) {
	var parts []string
	var args []any

	for i, w := range b.wheres {
		var part string

		if w.isRaw {
			part = w.rawSQL
			if rawArgs, ok := w.value.([]any); ok {
				args = append(args, rawArgs...)
			}
		} else if w.operator == "IS NULL" || w.operator == "IS NOT NULL" {
			part = fmt.Sprintf("%s %s", w.column, w.operator)
		} else if w.operator == "IN" || w.operator == "NOT IN" {
			placeholders, inArgs := b.buildInClause(w.value)
			part = fmt.Sprintf("%s %s (%s)", w.column, w.operator, placeholders)
			args = append(args, inArgs...)
		} else {
			part = fmt.Sprintf("%s %s ?", w.column, w.operator)
			args = append(args, w.value)
		}

		if i == 0 {
			parts = append(parts, part)
		} else {
			parts = append(parts, fmt.Sprintf("%s %s", w.boolean, part))
		}
	}

	return strings.Join(parts, " "), args
}

func (b *Builder) buildInClause(value any) (string, []any) {
	var placeholders []string
	var args []any

	switch v := value.(type) {
	case []int:
		for _, val := range v {
			placeholders = append(placeholders, "?")
			args = append(args, val)
		}
	case []int64:
		for _, val := range v {
			placeholders = append(placeholders, "?")
			args = append(args, val)
		}
	case []string:
		for _, val := range v {
			placeholders = append(placeholders, "?")
			args = append(args, val)
		}
	case []any:
		for _, val := range v {
			placeholders = append(placeholders, "?")
			args = append(args, val)
		}
	}

	return strings.Join(placeholders, ", "), args
}

// Get executes the query and scans results into dest.
func (b *Builder) Get(dest any) error {
	if b.err != nil {
		return b.err
	}
	query, args := b.buildSelect()
	rows, err := b.db.execer().Query(query, args...)
	if err != nil {
		b.db.lastError = err
		return err
	}
	defer rows.Close()

	return scanRows(rows, dest)
}

// GetMap executes the query and returns results as []map[string]any.
func (b *Builder) GetMap() ([]map[string]any, error) {
	if b.err != nil {
		return nil, b.err
	}
	query, args := b.buildSelect()
	rows, err := b.db.execer().Query(query, args...)
	if err != nil {
		b.db.lastError = err
		return nil, err
	}
	defer rows.Close()

	return scanRowsToMap(rows)
}

// First gets the first result into a single struct.
func (b *Builder) First(dest any) error {
	if b.err != nil {
		return b.err
	}
	query, args := b.buildSelect()
	// Add LIMIT 1 if not already set
	if b.limitVal == 0 {
		query += " LIMIT 1"
	}
	rows, err := b.db.execer().Query(query, args...)
	if err != nil {
		b.db.lastError = err
		return err
	}
	defer rows.Close()

	return scanRow(rows, dest)
}

// FirstMap gets the first result as map.
func (b *Builder) FirstMap() (map[string]any, error) {
	b.limitVal = 1
	results, err := b.GetMap()
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return results[0], nil
}

// Count returns the count of rows.
func (b *Builder) Count() (int64, error) {
	if b.err != nil {
		return 0, b.err
	}
	// Save original columns
	originalColumns := b.columns
	b.columns = []string{"COUNT(*) as count"}
	query, args := b.buildSelect()
	// Restore columns
	b.columns = originalColumns

	var count int64
	err := b.db.execer().QueryRow(query, args...).Scan(&count)
	if err != nil {
		b.db.lastError = err
		return 0, err
	}
	return count, nil
}

// Sum returns the sum of a column.
func (b *Builder) Sum(column string) (float64, error) {
	return b.aggregate("COALESCE(SUM(%s), 0) as sum", column)
}

// Avg returns the average of a column.
func (b *Builder) Avg(column string) (float64, error) {
	return b.aggregate("COALESCE(AVG(%s), 0) as avg", column)
}

// Min returns the minimum value of a column.
func (b *Builder) Min(column string) (float64, error) {
	return b.aggregate("MIN(%s) as min", column)
}

// Max returns the maximum value of a column.
func (b *Builder) Max(column string) (float64, error) {
	return b.aggregate("MAX(%s) as max", column)
}

// aggregate runs a single-value aggregate; format receives the column name.
func (b *Builder) aggregate(format, column string) (float64, error) {
	b.fail(checkIdentifier("column", column))
	if b.err != nil {
		return 0, b.err
	}
	originalColumns := b.columns
	b.columns = []string{fmt.Sprintf(format, column)}
	query, args := b.buildSelect()
	b.columns = originalColumns

	var value float64
	err := b.db.execer().QueryRow(query, args...).Scan(&value)
	if err != nil {
		b.db.lastError = err
		return 0, err
	}
	return value, nil
}

// buildInsert builds an INSERT query, validating the column names.
func (b *Builder) buildInsert(data map[string]any) (string, []any, error) {
	if b.err != nil {
		return "", nil, b.err
	}

	var columns []string
	var placeholders []string
	var args []any

	for col, val := range data {
		if err := checkIdentifier("column", col); err != nil {
			return "", nil, err
		}
		columns = append(columns, col)
		placeholders = append(placeholders, "?")
		args = append(args, val)
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		b.table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))
	return query, args, nil
}

// Insert inserts a new row.
func (b *Builder) Insert(data map[string]any) error {
	query, args, err := b.buildInsert(data)
	if err != nil {
		return err
	}

	_, err = b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.lastError = err
	}
	return err
}

// InsertGetId inserts a new row and returns the last insert ID.
func (b *Builder) InsertGetId(data map[string]any) (int64, error) {
	query, args, err := b.buildInsert(data)
	if err != nil {
		return 0, err
	}

	result, err := b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.lastError = err
		return 0, err
	}

	return result.LastInsertId()
}

// Update updates rows. It refuses to run without a WHERE clause
// (ErrNoWhere) so a missing condition cannot overwrite the whole table.
func (b *Builder) Update(data map[string]any) error {
	if b.err != nil {
		return b.err
	}
	if len(b.wheres) == 0 {
		return ErrNoWhere
	}

	var setParts []string
	var args []any

	for col, val := range data {
		if err := checkIdentifier("column", col); err != nil {
			return err
		}
		setParts = append(setParts, fmt.Sprintf("%s = ?", col))
		args = append(args, val)
	}

	query := fmt.Sprintf("UPDATE %s SET %s", b.table, strings.Join(setParts, ", "))

	whereSQL, whereArgs := b.buildWheres()
	query += " WHERE " + whereSQL
	args = append(args, whereArgs...)

	_, err := b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.lastError = err
	}
	return err
}

// Delete deletes rows. It refuses to run without a WHERE clause
// (ErrNoWhere) so a missing condition cannot empty the whole table.
func (b *Builder) Delete() error {
	if b.err != nil {
		return b.err
	}
	if len(b.wheres) == 0 {
		return ErrNoWhere
	}

	query := fmt.Sprintf("DELETE FROM %s", b.table)
	whereSQL, args := b.buildWheres()
	query += " WHERE " + whereSQL

	_, err := b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.lastError = err
	}
	return err
}

// ToSQL returns the SQL query string (for debugging).
// It returns an empty string if the query is invalid; see Err.
func (b *Builder) ToSQL() string {
	if b.err != nil {
		return ""
	}
	query, _ := b.buildSelect()
	return query
}
