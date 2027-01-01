// Package dbcopy moves every row of the app's SQLite database into an empty PostgreSQL one, so an
// installation can change database without losing anything.
package dbcopy

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// The target keeps its own record of the migrations it ran.
const versionTable = "finance_schema_version"

// The app marks here the data repairs it already ran, even on an empty database. The source's marks
// are the ones that describe the copied data, so they replace the target's.
const repairTable = "finance_data_repair"

// Table is the result of copying one table
type Table struct {
	Name string
	Rows int64
}

// Copy copies all rows from the SQLite source into the PostgreSQL target, whose tables must already
// exist and be empty. It runs in one transaction: on any error the target is left as it was.
// It refuses to drop data, so a source table or column the target does not have is an error.
func Copy(ctx context.Context, source, target *sql.DB) ([]Table, error) {
	src, err := source.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer src.Rollback()

	dst, err := target.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer dst.Rollback()

	tables, err := names(ctx, src, "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		return nil, err
	}

	targetTables, err := names(ctx, dst, "SELECT table_name FROM information_schema.tables WHERE table_schema = current_schema() AND table_type = 'BASE TABLE'")
	if err != nil {
		return nil, err
	}

	for _, table := range targetTables {
		if table == versionTable {
			continue
		}

		if table == repairTable {
			if _, err := dst.ExecContext(ctx, "DELETE FROM "+quote(table)); err != nil {
				return nil, err
			}

			continue
		}

		var used bool

		if err := dst.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM "+quote(table)+")").Scan(&used); err != nil {
			return nil, err
		}

		if used {
			return nil, fmt.Errorf("the target database is not empty (table %s has rows), nothing was copied", table)
		}
	}

	var result []Table

	for _, table := range tables {
		if table == versionTable {
			continue
		}

		if !slices.Contains(targetTables, table) {
			return nil, fmt.Errorf("the target database has no table %s", table)
		}

		rows, err := copyTable(ctx, src, dst, table)
		if err != nil {
			return nil, fmt.Errorf("table %s: %w", table, err)
		}

		result = append(result, Table{Name: table, Rows: rows})
	}

	if err := dst.Commit(); err != nil {
		return nil, err
	}

	return result, nil
}

func copyTable(ctx context.Context, src, dst *sql.Tx, table string) (int64, error) {
	types, serials, err := targetColumns(ctx, dst, table)
	if err != nil {
		return 0, err
	}

	rows, err := src.QueryContext(ctx, "SELECT * FROM "+quote(table))
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return 0, err
	}

	quoted := make([]string, len(columns))
	params := make([]string, len(columns))

	for i, column := range columns {
		if _, ok := types[column]; !ok {
			return 0, fmt.Errorf("the target database has no column %s", column)
		}

		quoted[i] = quote(column)
		params[i] = "$" + strconv.Itoa(i+1)
	}

	insert, err := dst.PrepareContext(ctx, "INSERT INTO "+quote(table)+" ("+strings.Join(quoted, ", ")+") VALUES ("+strings.Join(params, ", ")+")")
	if err != nil {
		return 0, err
	}
	defer insert.Close()

	values := make([]any, len(columns))
	pointers := make([]any, len(columns))

	for i := range values {
		pointers[i] = &values[i]
	}

	var count int64

	for rows.Next() {
		if err := rows.Scan(pointers...); err != nil {
			return 0, err
		}

		for i, column := range columns {
			values[i] = convert(values[i], types[column])
		}

		if _, err := insert.ExecContext(ctx, values...); err != nil {
			return 0, err
		}

		count++
	}

	if err := rows.Err(); err != nil {
		return 0, err
	}

	// Rows keep their ids, so the sequence has to continue after the highest one.
	for _, column := range serials {
		_, err := dst.ExecContext(ctx, "SELECT setval(pg_get_serial_sequence($1, $2), COALESCE(MAX("+quote(column)+"), 0) + 1, false) FROM "+quote(table), quote(table), column)
		if err != nil {
			return 0, err
		}
	}

	return count, nil
}

// targetColumns returns the type of every column of a target table and the columns fed by a sequence.
func targetColumns(ctx context.Context, dst *sql.Tx, table string) (map[string]string, []string, error) {
	rows, err := dst.QueryContext(ctx, "SELECT column_name, data_type, COALESCE(column_default, '') FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = $1", table)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	types := map[string]string{}
	var serials []string

	for rows.Next() {
		var column, dataType, def string

		if err := rows.Scan(&column, &dataType, &def); err != nil {
			return nil, nil, err
		}

		types[column] = dataType

		if strings.HasPrefix(def, "nextval(") {
			serials = append(serials, column)
		}
	}

	return types, serials, rows.Err()
}

// convert adapts a SQLite value, which has no booleans and may hold text as bytes, to the target type.
func convert(value any, dataType string) any {
	switch v := value.(type) {
	case int64:
		if dataType == "boolean" {
			return v != 0
		}
	case []byte:
		if dataType != "bytea" {
			return string(v)
		}
	}

	return value
}

func names(ctx context.Context, tx *sql.Tx, query string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []string

	for rows.Next() {
		var name string

		if err := rows.Scan(&name); err != nil {
			return nil, err
		}

		result = append(result, name)
	}

	return result, rows.Err()
}

func quote(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}
