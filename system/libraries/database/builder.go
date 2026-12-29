package database

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// Builder represents a SQL query builder.
type Builder struct {
	db         *DB
	table      string
	distinct   bool
	columns    []string
	wheres     []whereClause
	orders     []orderClause
	joins      []joinClause
	limitVal   int
	offsetVal  int
	groupByVal []string
	havingVal  string
	havingArgs []any
	err        error
}

type whereClause struct {
	column   string
	operator string
	value    any
	boolean  string // "AND" or "OR"
	isRaw    bool
	rawSQL   string
	group    []whereClause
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

// Distinct adds DISTINCT to the SELECT query.
func (b *Builder) Distinct() *Builder {
	b.distinct = true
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

// Where adds an AND WHERE clause.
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
		w.operator = "="
		w.value = args[1]
	case 3:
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

// WhereGroup adds a parenthesized AND group of WHERE conditions
// (equivalent to CodeIgniter 3's group_start() ... group_end()).
func (b *Builder) WhereGroup(fn func(q *Builder)) *Builder {
	return b.addWhereGroup("AND", fn)
}

// OrWhereGroup adds a parenthesized OR group of WHERE conditions
// (equivalent to CodeIgniter 3's or_group_start() ... group_end()).
func (b *Builder) OrWhereGroup(fn func(q *Builder)) *Builder {
	return b.addWhereGroup("OR", fn)
}

func (b *Builder) addWhereGroup(boolean string, fn func(q *Builder)) *Builder {
	if fn == nil {
		return b
	}
	sub := &Builder{
		db:      b.db,
		table:   b.table,
		columns: []string{"*"},
	}
	fn(sub)
	if sub.err != nil {
		b.fail(sub.err)
		return b
	}
	if len(sub.wheres) > 0 {
		b.wheres = append(b.wheres, whereClause{
			boolean: boolean,
			group:   sub.wheres,
		})
	}
	return b
}

// Like adds a LIKE condition with CodeIgniter 3 wildcard placement.
// Optional side controls "%" placement: "both" (default), "before", "after", or "none".
func (b *Builder) Like(column, match string, side ...string) *Builder {
	return b.addLike("AND", "LIKE", column, match, side...)
}

// OrLike adds an OR LIKE condition.
func (b *Builder) OrLike(column, match string, side ...string) *Builder {
	return b.addLike("OR", "LIKE", column, match, side...)
}

// NotLike adds a NOT LIKE condition.
func (b *Builder) NotLike(column, match string, side ...string) *Builder {
	return b.addLike("AND", "NOT LIKE", column, match, side...)
}

// OrNotLike adds an OR NOT LIKE condition.
func (b *Builder) OrNotLike(column, match string, side ...string) *Builder {
	return b.addLike("OR", "NOT LIKE", column, match, side...)
}

func (b *Builder) addLike(boolean, operator, column, match string, side ...string) *Builder {
	if err := checkIdentifier("column", column); err != nil {
		b.fail(err)
		return b
	}
	pos := "both"
	if len(side) > 0 && side[0] != "" {
		pos = strings.ToLower(strings.TrimSpace(side[0]))
	}
	var pattern string
	switch pos {
	case "both":
		pattern = "%" + match + "%"
	case "before":
		pattern = "%" + match
	case "after":
		pattern = match + "%"
	case "none":
		pattern = match
	default:
		b.fail(fmt.Errorf("database: invalid Like side %q (use both, before, after, or none)", side[0]))
		return b
	}
	b.wheres = append(b.wheres, whereClause{
		column:   column,
		operator: operator,
		value:    pattern,
		boolean:  boolean,
	})
	return b
}

// WhereBetween adds an AND column BETWEEN min AND max condition.
func (b *Builder) WhereBetween(column string, min, max any) *Builder {
	return b.addBetween("AND", "BETWEEN", column, min, max)
}

// OrWhereBetween adds an OR column BETWEEN min AND max condition.
func (b *Builder) OrWhereBetween(column string, min, max any) *Builder {
	return b.addBetween("OR", "BETWEEN", column, min, max)
}

// WhereNotBetween adds an AND column NOT BETWEEN min AND max condition.
func (b *Builder) WhereNotBetween(column string, min, max any) *Builder {
	return b.addBetween("AND", "NOT BETWEEN", column, min, max)
}

// OrWhereNotBetween adds an OR column NOT BETWEEN min AND max condition.
func (b *Builder) OrWhereNotBetween(column string, min, max any) *Builder {
	return b.addBetween("OR", "NOT BETWEEN", column, min, max)
}

func (b *Builder) addBetween(boolean, operator, column string, min, max any) *Builder {
	if err := checkIdentifier("column", column); err != nil {
		b.fail(err)
		return b
	}
	b.wheres = append(b.wheres, whereClause{
		column:   column,
		operator: operator,
		value:    [2]any{min, max},
		boolean:  boolean,
	})
	return b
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

// OrWhereIn adds an OR WHERE IN clause.
func (b *Builder) OrWhereIn(column string, values any) *Builder {
	b.fail(checkIdentifier("column", column))
	b.wheres = append(b.wheres, whereClause{
		column:   column,
		operator: "IN",
		value:    values,
		boolean:  "OR",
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

// OrWhereNotIn adds an OR WHERE NOT IN clause.
func (b *Builder) OrWhereNotIn(column string, values any) *Builder {
	b.fail(checkIdentifier("column", column))
	b.wheres = append(b.wheres, whereClause{
		column:   column,
		operator: "NOT IN",
		value:    values,
		boolean:  "OR",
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

// buildSelect builds a SELECT query rebound for the active database dialect.
func (b *Builder) buildSelect() (string, []any) {
	q, args := b.buildSelectWithOptions(true)
	return b.rebind(q), args
}

func (b *Builder) buildSelectWithOptions(includeOrderLimitOffset bool) (string, []any) {
	var args []any
	var sqlBuf strings.Builder

	// SELECT [DISTINCT] columns
	sqlBuf.WriteString("SELECT ")
	if b.distinct {
		sqlBuf.WriteString("DISTINCT ")
	}
	sqlBuf.WriteString(strings.Join(b.columns, ", "))

	// FROM table
	sqlBuf.WriteString(" FROM ")
	sqlBuf.WriteString(b.table)

	// JOINs
	for _, j := range b.joins {
		sqlBuf.WriteString(fmt.Sprintf(" %s JOIN %s ON %s %s %s",
			j.joinType, j.table, j.col1, j.operator, j.col2))
	}

	// WHERE
	if len(b.wheres) > 0 {
		sqlBuf.WriteString(" WHERE ")
		whereSQL, whereArgs := buildWhereClauses(b.wheres)
		sqlBuf.WriteString(whereSQL)
		args = append(args, whereArgs...)
	}

	// GROUP BY
	if len(b.groupByVal) > 0 {
		sqlBuf.WriteString(" GROUP BY ")
		sqlBuf.WriteString(strings.Join(b.groupByVal, ", "))
	}

	// HAVING
	if b.havingVal != "" {
		sqlBuf.WriteString(" HAVING ")
		sqlBuf.WriteString(b.havingVal)
		args = append(args, b.havingArgs...)
	}

	if includeOrderLimitOffset {
		// ORDER BY
		if len(b.orders) > 0 {
			sqlBuf.WriteString(" ORDER BY ")
			orderParts := make([]string, 0, len(b.orders))
			for _, o := range b.orders {
				orderParts = append(orderParts, fmt.Sprintf("%s %s", o.column, o.direction))
			}
			sqlBuf.WriteString(strings.Join(orderParts, ", "))
		}

		// LIMIT & OFFSET
		// Note: SQLite and MySQL require LIMIT when OFFSET is specified.
		if b.limitVal > 0 {
			sqlBuf.WriteString(fmt.Sprintf(" LIMIT %d", b.limitVal))
		} else if b.offsetVal > 0 {
			sqlBuf.WriteString(" LIMIT -1")
		}

		if b.offsetVal > 0 {
			sqlBuf.WriteString(fmt.Sprintf(" OFFSET %d", b.offsetVal))
		}
	}

	return sqlBuf.String(), args
}

func (b *Builder) buildWheres() (string, []any) {
	return buildWhereClauses(b.wheres)
}

func buildWhereClauses(clauses []whereClause) (string, []any) {
	var parts []string
	var args []any

	for i, w := range clauses {
		var part string

		if len(w.group) > 0 {
			subSQL, subArgs := buildWhereClauses(w.group)
			part = "(" + subSQL + ")"
			args = append(args, subArgs...)
		} else if w.isRaw {
			part = w.rawSQL
			if rawArgs, ok := w.value.([]any); ok {
				args = append(args, rawArgs...)
			}
		} else if w.operator == "IS NULL" || w.operator == "IS NOT NULL" {
			part = fmt.Sprintf("%s %s", w.column, w.operator)
		} else if w.operator == "BETWEEN" || w.operator == "NOT BETWEEN" {
			bounds := w.value.([2]any)
			part = fmt.Sprintf("%s %s ? AND ?", w.column, w.operator)
			args = append(args, bounds[0], bounds[1])
		} else if w.operator == "IN" || w.operator == "NOT IN" {
			placeholders, inArgs := buildInClause(w.value)
			if len(inArgs) == 0 {
				if w.operator == "IN" {
					part = "1 = 0"
				} else {
					part = "1 = 1"
				}
			} else {
				part = fmt.Sprintf("%s %s (%s)", w.column, w.operator, placeholders)
				args = append(args, inArgs...)
			}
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

func buildInClause(value any) (string, []any) {
	if value == nil {
		return "", nil
	}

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
	default:
		rv := reflect.ValueOf(value)
		if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
			for i := 0; i < rv.Len(); i++ {
				placeholders = append(placeholders, "?")
				args = append(args, rv.Index(i).Interface())
			}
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
		b.db.setError(err)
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
		b.db.setError(err)
		return nil, err
	}
	defer rows.Close()

	return scanRowsToMap(rows)
}

// First gets the first result into dest without producing invalid SQL when Offset is set.
func (b *Builder) First(dest any) error {
	if b.err != nil {
		return b.err
	}
	origLimit := b.limitVal
	if b.limitVal == 0 {
		b.limitVal = 1
	}
	query, args := b.buildSelect()
	b.limitVal = origLimit

	rows, err := b.db.execer().Query(query, args...)
	if err != nil {
		b.db.setError(err)
		return err
	}
	defer rows.Close()

	return scanRow(rows, dest)
}

// FirstMap gets the first result as map[string]any.
func (b *Builder) FirstMap() (map[string]any, error) {
	origLimit := b.limitVal
	b.limitVal = 1
	results, err := b.GetMap()
	b.limitVal = origLimit
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return results[0], nil
}

// Exists reports whether at least one row matches the query.
func (b *Builder) Exists() (bool, error) {
	if b.err != nil {
		return false, b.err
	}
	origCols := b.columns
	origLimit := b.limitVal
	b.columns = []string{"1"}
	b.limitVal = 1
	query, args := b.buildSelect()
	b.columns = origCols
	b.limitVal = origLimit

	var one int
	err := b.db.execer().QueryRow(query, args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		b.db.setError(err)
		return false, err
	}
	return true, nil
}

// Count returns the count of matching rows (correctly counting groups when GroupBy or Distinct is used).
func (b *Builder) Count() (int64, error) {
	if b.err != nil {
		return 0, b.err
	}

	var query string
	var args []any

	if len(b.groupByVal) > 0 || b.distinct {
		innerQuery, innerArgs := b.buildSelectWithOptions(false)
		query = b.rebind("SELECT COUNT(*) as count FROM (" + innerQuery + ") AS _count_sub")
		args = innerArgs
	} else {
		origCols := b.columns
		b.columns = []string{"COUNT(*) as count"}
		rawQuery, rawArgs := b.buildSelectWithOptions(false)
		b.columns = origCols
		query = b.rebind(rawQuery)
		args = rawArgs
	}

	var count int64
	err := b.db.execer().QueryRow(query, args...).Scan(&count)
	if err != nil {
		b.db.setError(err)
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
		b.db.setError(err)
		return 0, err
	}
	return value, nil
}

// buildInsert builds an INSERT query with deterministic column order, validating column names.
func (b *Builder) buildInsert(data map[string]any) (string, []any, error) {
	if b.err != nil {
		return "", nil, b.err
	}
	if len(data) == 0 {
		return "", nil, errors.New("database: cannot insert empty data")
	}

	columns := make([]string, 0, len(data))
	for col := range data {
		if err := checkIdentifier("column", col); err != nil {
			return "", nil, err
		}
		columns = append(columns, col)
	}
	sort.Strings(columns)

	placeholders := make([]string, len(columns))
	args := make([]any, len(columns))
	for i, col := range columns {
		placeholders[i] = "?"
		args[i] = data[col]
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		b.table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))
	return b.rebind(query), args, nil
}

// buildInsertGetId builds the dialect-appropriate INSERT statement for InsertGetId,
// appending "RETURNING id" for drivers such as PostgreSQL.
func (b *Builder) buildInsertGetId(data map[string]any) (query string, args []any, returning bool, err error) {
	q, a, err := b.buildInsert(data)
	if err != nil {
		return "", nil, false, err
	}
	if b.usesReturningID() {
		return q + " RETURNING id", a, true, nil
	}
	return q, a, false, nil
}

// Insert inserts a new row.
func (b *Builder) Insert(data map[string]any) error {
	query, args, err := b.buildInsert(data)
	if err != nil {
		return err
	}

	_, err = b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.setError(err)
	}
	return err
}

// InsertGetId inserts a new row and returns the generated ID
// (uses LastInsertId on SQLite/MySQL and RETURNING id on PostgreSQL).
func (b *Builder) InsertGetId(data map[string]any) (int64, error) {
	query, args, returning, err := b.buildInsertGetId(data)
	if err != nil {
		return 0, err
	}

	if returning {
		var id int64
		if err := b.db.execer().QueryRow(query, args...).Scan(&id); err != nil {
			b.db.setError(err)
			return 0, err
		}
		return id, nil
	}

	result, err := b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.setError(err)
		return 0, err
	}

	return result.LastInsertId()
}

// InsertBatch inserts multiple rows in a single statement
// (equivalent to CodeIgniter 3's insert_batch()).
func (b *Builder) InsertBatch(rows []map[string]any) error {
	if b.err != nil {
		return b.err
	}
	if len(rows) == 0 {
		return nil
	}

	colSet := make(map[string]bool)
	for _, row := range rows {
		for col := range row {
			if err := checkIdentifier("column", col); err != nil {
				return err
			}
			colSet[col] = true
		}
	}
	if len(colSet) == 0 {
		return errors.New("database: cannot batch insert empty rows")
	}

	columns := make([]string, 0, len(colSet))
	for col := range colSet {
		columns = append(columns, col)
	}
	sort.Strings(columns)

	singleRowPlaceholders := "(" + strings.TrimSuffix(strings.Repeat("?, ", len(columns)), ", ") + ")"
	rowTuples := make([]string, len(rows))
	args := make([]any, 0, len(rows)*len(columns))

	for i, row := range rows {
		rowTuples[i] = singleRowPlaceholders
		for _, col := range columns {
			args = append(args, row[col])
		}
	}

	query := b.rebind(fmt.Sprintf("INSERT INTO %s (%s) VALUES %s",
		b.table,
		strings.Join(columns, ", "),
		strings.Join(rowTuples, ", ")))

	_, err := b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.setError(err)
	}
	return err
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
	if len(data) == 0 {
		return errors.New("database: cannot update with empty data")
	}

	columns := make([]string, 0, len(data))
	for col := range data {
		if err := checkIdentifier("column", col); err != nil {
			return err
		}
		columns = append(columns, col)
	}
	sort.Strings(columns)

	setParts := make([]string, 0, len(columns))
	args := make([]any, 0, len(columns))
	for _, col := range columns {
		setParts = append(setParts, fmt.Sprintf("%s = ?", col))
		args = append(args, data[col])
	}

	query := fmt.Sprintf("UPDATE %s SET %s", b.table, strings.Join(setParts, ", "))

	whereSQL, whereArgs := b.buildWheres()
	query = b.rebind(query + " WHERE " + whereSQL)
	args = append(args, whereArgs...)

	_, err := b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.setError(err)
	}
	return err
}

// UpdateBatch updates multiple rows keyed by indexColumn using a single CASE statement
// (equivalent to CodeIgniter 3's update_batch()).
func (b *Builder) UpdateBatch(rows []map[string]any, indexColumn string) error {
	if b.err != nil {
		return b.err
	}
	if len(rows) == 0 {
		return nil
	}
	if err := checkIdentifier("column", indexColumn); err != nil {
		return err
	}

	colSet := make(map[string]bool)
	indexValues := make([]any, 0, len(rows))
	for _, row := range rows {
		idxVal, ok := row[indexColumn]
		if !ok {
			return fmt.Errorf("database: UpdateBatch row missing index column %q", indexColumn)
		}
		indexValues = append(indexValues, idxVal)
		for col := range row {
			if col == indexColumn {
				continue
			}
			if err := checkIdentifier("column", col); err != nil {
				return err
			}
			colSet[col] = true
		}
	}
	if len(colSet) == 0 {
		return errors.New("database: UpdateBatch requires at least one column to update")
	}

	columns := make([]string, 0, len(colSet))
	for col := range colSet {
		columns = append(columns, col)
	}
	sort.Strings(columns)

	var setParts []string
	var args []any

	for _, col := range columns {
		var caseBuf strings.Builder
		caseBuf.WriteString(col)
		caseBuf.WriteString(" = CASE")
		hasBranch := false
		for _, row := range rows {
			val, exists := row[col]
			if !exists {
				continue
			}
			hasBranch = true
			caseBuf.WriteString(fmt.Sprintf(" WHEN %s = ? THEN ?", indexColumn))
			args = append(args, row[indexColumn], val)
		}
		if !hasBranch {
			continue
		}
		caseBuf.WriteString(fmt.Sprintf(" ELSE %s END", col))
		setParts = append(setParts, caseBuf.String())
	}

	inPlaceholders := make([]string, len(indexValues))
	for i, v := range indexValues {
		inPlaceholders[i] = "?"
		args = append(args, v)
	}

	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s IN (%s)",
		b.table,
		strings.Join(setParts, ", "),
		indexColumn,
		strings.Join(inPlaceholders, ", "))

	if len(b.wheres) > 0 {
		extraSQL, extraArgs := b.buildWheres()
		query += " AND (" + extraSQL + ")"
		args = append(args, extraArgs...)
	}
	query = b.rebind(query)

	_, err := b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.setError(err)
	}
	return err
}

// Increment atomically adds amount (default 1) to column for matching rows.
// Requires at least one WHERE clause (returns ErrNoWhere otherwise).
func (b *Builder) Increment(column string, amount ...int64) error {
	delta := int64(1)
	if len(amount) > 0 {
		delta = amount[0]
	}
	return b.addDelta(column, "+", delta)
}

// Decrement atomically subtracts amount (default 1) from column for matching rows.
// Requires at least one WHERE clause (returns ErrNoWhere otherwise).
func (b *Builder) Decrement(column string, amount ...int64) error {
	delta := int64(1)
	if len(amount) > 0 {
		delta = amount[0]
	}
	return b.addDelta(column, "-", delta)
}

func (b *Builder) addDelta(column, op string, delta int64) error {
	if b.err != nil {
		return b.err
	}
	if err := checkIdentifier("column", column); err != nil {
		return err
	}
	if len(b.wheres) == 0 {
		return ErrNoWhere
	}

	whereSQL, whereArgs := b.buildWheres()
	query := b.rebind(fmt.Sprintf("UPDATE %s SET %s = %s %s ? WHERE %s",
		b.table, column, column, op, whereSQL))
	args := append([]any{delta}, whereArgs...)

	_, err := b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.setError(err)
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
	query = b.rebind(query + " WHERE " + whereSQL)

	_, err := b.db.execer().Exec(query, args...)
	if err != nil {
		b.db.setError(err)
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
