package bigqueryorm

import (
	"fmt"
	"strings"

	"cloud.google.com/go/bigquery"
)

// Query represents a BigQuery query builder
type Query struct {
	db           *DB
	tableName    string
	selectFields []string
	whereClauses []string
	whereArgs    []interface{}
	orderBy      []string
	limit        int
	offset       int
	groupBy      []string
	having       []string
	joins        []string
	distinct     bool
	rawSQL       string
	rawArgs      []interface{}
}

// NewQuery creates a new query builder
func NewQuery(db *DB, tableName string) *Query {
	return &Query{
		db:           db,
		tableName:    tableName,
		selectFields: []string{"*"},
		whereClauses: []string{},
		whereArgs:    []interface{}{},
		orderBy:      []string{},
		groupBy:      []string{},
		having:       []string{},
		joins:        []string{},
	}
}

// Select specifies the fields to select
func (q *Query) Select(fields ...string) *Query {
	if len(fields) > 0 {
		q.selectFields = fields
	}
	return q
}

// Where adds a WHERE clause
func (q *Query) Where(query string, args ...interface{}) *Query {
	q.whereClauses = append(q.whereClauses, query)
	q.whereArgs = append(q.whereArgs, args...)
	return q
}

// WhereEqual adds an equality WHERE clause
func (q *Query) WhereEqual(field string, value interface{}) *Query {
	return q.Where(fmt.Sprintf("%s = ?", field), value)
}

// WhereNotEqual adds a not equality WHERE clause
func (q *Query) WhereNotEqual(field string, value interface{}) *Query {
	return q.Where(fmt.Sprintf("%s != ?", field), value)
}

// WhereIn adds an IN WHERE clause
func (q *Query) WhereIn(field string, values ...interface{}) *Query {
	if len(values) == 0 {
		return q
	}
	placeholders := strings.Repeat("?,", len(values))
	placeholders = placeholders[:len(placeholders)-1] // Remove trailing comma
	return q.Where(fmt.Sprintf("%s IN (%s)", field, placeholders), values...)
}

// WhereNotIn adds a NOT IN WHERE clause
func (q *Query) WhereNotIn(field string, values ...interface{}) *Query {
	if len(values) == 0 {
		return q
	}
	placeholders := strings.Repeat("?,", len(values))
	placeholders = placeholders[:len(placeholders)-1] // Remove trailing comma
	return q.Where(fmt.Sprintf("%s NOT IN (%s)", field, placeholders), values...)
}

// WhereLike adds a LIKE WHERE clause
func (q *Query) WhereLike(field string, value string) *Query {
	return q.Where(fmt.Sprintf("%s LIKE ?", field), value)
}

// WhereGreaterThan adds a greater than WHERE clause
func (q *Query) WhereGreaterThan(field string, value interface{}) *Query {
	return q.Where(fmt.Sprintf("%s > ?", field), value)
}

// WhereGreaterThanOrEqual adds a greater than or equal WHERE clause
func (q *Query) WhereGreaterThanOrEqual(field string, value interface{}) *Query {
	return q.Where(fmt.Sprintf("%s >= ?", field), value)
}

// WhereLessThan adds a less than WHERE clause
func (q *Query) WhereLessThan(field string, value interface{}) *Query {
	return q.Where(fmt.Sprintf("%s < ?", field), value)
}

// WhereLessThanOrEqual adds a less than or equal WHERE clause
func (q *Query) WhereLessThanOrEqual(field string, value interface{}) *Query {
	return q.Where(fmt.Sprintf("%s <= ?", field), value)
}

// WhereBetween adds a BETWEEN WHERE clause
func (q *Query) WhereBetween(field string, start, end interface{}) *Query {
	return q.Where(fmt.Sprintf("%s BETWEEN ? AND ?", field), start, end)
}

// WhereNull adds an IS NULL WHERE clause
func (q *Query) WhereNull(field string) *Query {
	return q.Where(fmt.Sprintf("%s IS NULL", field))
}

// WhereNotNull adds an IS NOT NULL WHERE clause
func (q *Query) WhereNotNull(field string) *Query {
	return q.Where(fmt.Sprintf("%s IS NOT NULL", field))
}

// OrderBy adds an ORDER BY clause
func (q *Query) OrderBy(field string, direction string) *Query {
	dir := strings.ToUpper(direction)
	if dir != "ASC" && dir != "DESC" {
		dir = "ASC"
	}
	q.orderBy = append(q.orderBy, fmt.Sprintf("%s %s", field, dir))
	return q
}

// Limit sets the LIMIT clause
func (q *Query) Limit(limit int) *Query {
	q.limit = limit
	return q
}

// Offset sets the OFFSET clause
func (q *Query) Offset(offset int) *Query {
	q.offset = offset
	return q
}

// GroupBy adds a GROUP BY clause
func (q *Query) GroupBy(fields ...string) *Query {
	q.groupBy = append(q.groupBy, fields...)
	return q
}

// Having adds a HAVING clause
func (q *Query) Having(query string, args ...interface{}) *Query {
	q.having = append(q.having, query)
	q.whereArgs = append(q.whereArgs, args...)
	return q
}

// Join adds a JOIN clause
func (q *Query) Join(joinType, table, condition string) *Query {
	q.joins = append(q.joins, fmt.Sprintf("%s JOIN %s ON %s", joinType, table, condition))
	return q
}

// InnerJoin adds an INNER JOIN clause
func (q *Query) InnerJoin(table, condition string) *Query {
	return q.Join("INNER", table, condition)
}

// LeftJoin adds a LEFT JOIN clause
func (q *Query) LeftJoin(table, condition string) *Query {
	return q.Join("LEFT", table, condition)
}

// RightJoin adds a RIGHT JOIN clause
func (q *Query) RightJoin(table, condition string) *Query {
	return q.Join("RIGHT", table, condition)
}

// Distinct sets the DISTINCT clause
func (q *Query) Distinct() *Query {
	q.distinct = true
	return q
}

// Build builds the SQL query string
func (q *Query) Build() (string, []interface{}) {
	// If raw SQL is provided, return it directly
	if q.rawSQL != "" {
		return q.rawSQL, q.rawArgs
	}

	var sql strings.Builder
	var args []interface{}

	// SELECT
	sql.WriteString("SELECT ")
	if q.distinct {
		sql.WriteString("DISTINCT ")
	}
	sql.WriteString(strings.Join(q.selectFields, ", "))

	// FROM
	sql.WriteString(" FROM ")
	sql.WriteString(q.tableName)

	// JOINs
	if len(q.joins) > 0 {
		sql.WriteString(" ")
		sql.WriteString(strings.Join(q.joins, " "))
	}

	// WHERE
	if len(q.whereClauses) > 0 {
		sql.WriteString(" WHERE ")
		sql.WriteString(strings.Join(q.whereClauses, " AND "))
		args = append(args, q.whereArgs...)
	}

	// GROUP BY
	if len(q.groupBy) > 0 {
		sql.WriteString(" GROUP BY ")
		sql.WriteString(strings.Join(q.groupBy, ", "))
	}

	// HAVING
	if len(q.having) > 0 {
		sql.WriteString(" HAVING ")
		sql.WriteString(strings.Join(q.having, " AND "))
	}

	// ORDER BY
	if len(q.orderBy) > 0 {
		sql.WriteString(" ORDER BY ")
		sql.WriteString(strings.Join(q.orderBy, ", "))
	}

	// LIMIT
	if q.limit > 0 {
		sql.WriteString(fmt.Sprintf(" LIMIT %d", q.limit))
	}

	// OFFSET
	if q.offset > 0 {
		sql.WriteString(fmt.Sprintf(" OFFSET %d", q.offset))
	}

	return sql.String(), args
}

// Execute executes the query and returns a BigQuery iterator
func (q *Query) Execute() (*bigquery.RowIterator, error) {
	sql, args := q.Build()

	// Replace placeholders with actual values
	// Note: BigQuery uses @param syntax instead of ? placeholders
	query := q.db.client.Query(sql)

	// Set parameters if any
	if len(args) > 0 {
		params := make([]bigquery.QueryParameter, len(args))
		for i, arg := range args {
			params[i] = bigquery.QueryParameter{
				Name:  fmt.Sprintf("param_%d", i),
				Value: arg,
			}
		}
		query.Parameters = params
	}

	return query.Read(q.db.ctx)
}

// First executes the query and returns the first result
func (q *Query) First(dest interface{}) error {
	q.Limit(1)
	iter, err := q.Execute()
	if err != nil {
		return err
	}
	// Note: BigQuery RowIterator doesn't have a Stop method

	// Get the first row
	var row []bigquery.Value
	err = iter.Next(&row)
	if err != nil {
		return err
	}

	// Convert row to destination
	return q.convertRowToStruct(row, dest)
}

// Find executes the query and returns all results
func (q *Query) Find(dest interface{}) error {
	iter, err := q.Execute()
	if err != nil {
		return err
	}
	// Note: BigQuery RowIterator doesn't have a Stop method

	// Convert iterator to slice
	return q.convertIteratorToSlice(iter, dest)
}

// Count executes a COUNT query
func (q *Query) Count() (int64, error) {
	// Save original select fields
	originalSelect := q.selectFields
	q.selectFields = []string{"COUNT(*) as count"}

	iter, err := q.Execute()
	if err != nil {
		return 0, err
	}
	// Note: BigQuery RowIterator doesn't have a Stop method

	// Restore original select fields
	q.selectFields = originalSelect

	var row []bigquery.Value
	err = iter.Next(&row)
	if err != nil {
		return 0, err
	}

	if len(row) > 0 {
		if count, ok := row[0].(int64); ok {
			return count, nil
		}
	}

	return 0, fmt.Errorf("failed to get count")
}

// convertRowToStruct converts a BigQuery row to a struct
func (q *Query) convertRowToStruct(row []bigquery.Value, dest interface{}) error {
	// This is a simplified implementation
	// In a real implementation, you would use reflection to map fields
	return fmt.Errorf("convertRowToStruct not implemented")
}

// convertIteratorToSlice converts a BigQuery iterator to a slice
func (q *Query) convertIteratorToSlice(iter *bigquery.RowIterator, dest interface{}) error {
	// This is a simplified implementation
	// In a real implementation, you would use reflection to map fields
	return fmt.Errorf("convertIteratorToSlice not implemented")
}
