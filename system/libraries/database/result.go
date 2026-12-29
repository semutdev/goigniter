package database

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
)

// RawResult represents a raw query result.
type RawResult struct {
	db    *DB
	query string
	args  []any
}

// Get executes the raw query and scans results into dest.
func (r *RawResult) Get(dest any) error {
	rows, err := r.db.execer().Query(r.query, r.args...)
	if err != nil {
		r.db.setError(err)
		return err
	}
	defer rows.Close()

	return scanRows(rows, dest)
}

// GetMap executes the raw query and returns results as []map[string]any.
func (r *RawResult) GetMap() ([]map[string]any, error) {
	rows, err := r.db.execer().Query(r.query, r.args...)
	if err != nil {
		r.db.setError(err)
		return nil, err
	}
	defer rows.Close()

	return scanRowsToMap(rows)
}

// First gets the first result.
func (r *RawResult) First(dest any) error {
	rows, err := r.db.execer().Query(r.query, r.args...)
	if err != nil {
		r.db.setError(err)
		return err
	}
	defer rows.Close()

	return scanRow(rows, dest)
}

// FirstMap gets the first result as map.
func (r *RawResult) FirstMap() (map[string]any, error) {
	results, err := r.GetMap()
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return results[0], nil
}

// GetAll executes b and returns a typed slice []T without manual destination allocation.
func GetAll[T any](b *Builder) ([]T, error) {
	var list []T
	if err := b.Get(&list); err != nil {
		return nil, err
	}
	return list, nil
}

// FirstOf executes b.First and returns *T (or sql.ErrNoRows when no row matches).
func FirstOf[T any](b *Builder) (*T, error) {
	var item T
	if err := b.First(&item); err != nil {
		return nil, err
	}
	return &item, nil
}

// scanRows scans all rows into a slice of structs.
func scanRows(rows *sql.Rows, dest any) error {
	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr {
		return fmt.Errorf("database: dest must be a pointer")
	}

	sliceValue := destValue.Elem()
	if sliceValue.Kind() != reflect.Slice {
		return fmt.Errorf("database: dest must be a pointer to a slice")
	}

	elemType := sliceValue.Type().Elem()
	isPtr := elemType.Kind() == reflect.Ptr
	if isPtr {
		elemType = elemType.Elem()
	}

	columns, err := rows.Columns()
	if err != nil {
		return err
	}

	for rows.Next() {
		elem := reflect.New(elemType).Elem()
		scanDest := makeScanDest(elem, columns)

		if err := rows.Scan(scanDest...); err != nil {
			return err
		}

		if isPtr {
			sliceValue.Set(reflect.Append(sliceValue, elem.Addr()))
		} else {
			sliceValue.Set(reflect.Append(sliceValue, elem))
		}
	}

	return rows.Err()
}

// scanRow scans a single row into a struct or primitive type.
func scanRow(rows *sql.Rows, dest any) error {
	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr {
		return fmt.Errorf("database: dest must be a pointer")
	}

	elemValue := destValue.Elem()
	elemType := elemValue.Type()

	// Handle pointer to pointer
	if elemType.Kind() == reflect.Ptr {
		elemType = elemType.Elem()
		newElem := reflect.New(elemType)
		elemValue.Set(newElem)
		elemValue = newElem.Elem()
	}

	columns, err := rows.Columns()
	if err != nil {
		return err
	}

	if !rows.Next() {
		return sql.ErrNoRows
	}

	// Handle slice destination (e.g. var users []User; db.First(&users))
	if elemType.Kind() == reflect.Slice {
		sliceElemType := elemType.Elem()
		isPtr := sliceElemType.Kind() == reflect.Ptr
		if isPtr {
			sliceElemType = sliceElemType.Elem()
		}
		if sliceElemType.Kind() == reflect.Struct {
			newElem := reflect.New(sliceElemType)
			scanDest := makeScanDest(newElem.Elem(), columns)
			if err := rows.Scan(scanDest...); err != nil {
				return err
			}
			if isPtr {
				elemValue.Set(reflect.Append(elemValue, newElem))
			} else {
				elemValue.Set(reflect.Append(elemValue, newElem.Elem()))
			}
			return nil
		}
	}

	// Handle primitive types (int, int64, string, float64, bool, etc.)
	if elemType.Kind() != reflect.Struct {
		if len(columns) > 0 {
			return rows.Scan(dest)
		}
		return fmt.Errorf("database: no columns to scan")
	}

	scanDest := makeScanDest(elemValue, columns)
	return rows.Scan(scanDest...)
}

// scanRowsToMap scans all rows into []map[string]any.
func scanRowsToMap(rows *sql.Rows) ([]map[string]any, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var results []map[string]any

	for rows.Next() {
		values := make([]any, len(columns))
		valuePtrs := make([]any, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		row := make(map[string]any)
		for i, col := range columns {
			val := values[i]
			if b, ok := val.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}
		results = append(results, row)
	}

	return results, rows.Err()
}

// makeScanDest creates scan destinations for a struct.
// Supports embedded structs via FieldByIndex.
func makeScanDest(elem reflect.Value, columns []string) []any {
	scanDest := make([]any, len(columns))
	fieldMap := makeFieldMap(elem.Type())

	for i, col := range columns {
		colLower := strings.ToLower(col)
		if fieldIdx, ok := fieldMap[colLower]; ok {
			scanDest[i] = elem.FieldByIndex(fieldIdx).Addr().Interface()
		} else {
			var dummy any
			scanDest[i] = &dummy
		}
	}

	return scanDest
}

// makeFieldMap creates a map of lowercase column names to field indices.
// Supports embedded (anonymous) structs by walking into them.
func makeFieldMap(t reflect.Type) map[string][]int {
	fieldMap := make(map[string][]int)
	makeFieldMapRecursive(t, nil, fieldMap)
	return fieldMap
}

func resolveFieldTag(field reflect.StructField) (colName string, omitEmpty bool, skip bool) {
	if tag := field.Tag.Get("db"); tag != "" {
		parts := strings.Split(tag, ",")
		if parts[0] == "-" {
			return "", false, true
		}
		for _, opt := range parts[1:] {
			if strings.TrimSpace(opt) == "omitempty" {
				omitEmpty = true
			}
		}
		if parts[0] != "" {
			return parts[0], omitEmpty, false
		}
	}
	if tag := field.Tag.Get("json"); tag != "" {
		parts := strings.Split(tag, ",")
		if parts[0] == "-" {
			return "", false, true
		}
		if parts[0] != "" {
			return parts[0], omitEmpty, false
		}
	}
	return toSnakeCase(field.Name), omitEmpty, false
}

// makeFieldMapRecursive recursively builds the field map, handling embedded structs.
func makeFieldMapRecursive(t reflect.Type, indexPrefix []int, fieldMap map[string][]int) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fullIndex := append([]int{}, indexPrefix...)
		fullIndex = append(fullIndex, i)

		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			makeFieldMapRecursive(field.Type, fullIndex, fieldMap)
			continue
		}

		if field.PkgPath != "" {
			continue
		}

		colName, _, skip := resolveFieldTag(field)
		if skip {
			continue
		}

		fieldMap[strings.ToLower(colName)] = fullIndex
	}
}

// InsertStruct inserts a struct into the table. Zero-valued "id" fields and
// fields tagged with `db:"...,omitempty"` when zero are omitted automatically.
func (b *Builder) InsertStruct(src any) error {
	data := structToMap(src, false)
	return b.Insert(data)
}

// InsertStructGetId inserts a struct and returns the last insert ID.
func (b *Builder) InsertStructGetId(src any) (int64, error) {
	data := structToMap(src, false)
	return b.InsertGetId(data)
}

// UpdateStruct updates matching rows with struct data. Primary-key "id" fields
// and zero-valued fields tagged `db:"...,omitempty"` are omitted automatically.
func (b *Builder) UpdateStruct(src any) error {
	data := structToMap(src, true)
	return b.Update(data)
}

// structToMap converts a struct (including embedded anonymous structs) to map[string]any.
func structToMap(src any, isUpdate bool) map[string]any {
	data := make(map[string]any)
	if src == nil {
		return data
	}

	val := reflect.ValueOf(src)
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return data
		}
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return data
	}

	structToMapRecursive(val, isUpdate, data)
	return data
}

func structToMapRecursive(val reflect.Value, isUpdate bool, data map[string]any) {
	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		fieldVal := val.Field(i)

		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			structToMapRecursive(fieldVal, isUpdate, data)
			continue
		}

		if !fieldVal.CanInterface() {
			continue
		}

		colName, omitEmpty, skip := resolveFieldTag(field)
		if skip {
			continue
		}

		isID := strings.EqualFold(colName, "id")
		if isUpdate && isID {
			continue
		}
		if !isUpdate && isID && fieldVal.IsZero() {
			continue
		}
		if omitEmpty && fieldVal.IsZero() {
			continue
		}

		data[colName] = fieldVal.Interface()
	}
}

// toSnakeCase converts CamelCase to snake_case.
func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}
