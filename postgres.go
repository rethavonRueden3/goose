package goose

import (
	"database/sql"
	"fmt"
	"strings"
)

// PostgresDialect struct
type PostgresDialect struct {}

// dbVersionQuery checks if the migration table exists and returns the version.
func (pg PostgresDialect) dbVersionQuery(db *sql.DB, table string) (string, error) {
	schema, tableName := "public", table
	if strings.Contains(table, ".") {
		parts := strings.Split(table, ".")
		schema = parts[0]
		tableName = parts[1]
	}

	// Check if table exists in the specified schema
	var exists bool
	query := `SELECT EXISTS (
		SELECT 1 
		FROM information_schema.tables 
		WHERE table_schema = $1 AND table_name = $2
	)`
	err := db.QueryRow(query, schema, tableName).Scan(&exists)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", fmt.Errorf("migration table %s does not exist", table)
	}

	return fmt.Sprintf("SELECT version_id FROM %s ORDER BY id DESC LIMIT 1", table), nil
}