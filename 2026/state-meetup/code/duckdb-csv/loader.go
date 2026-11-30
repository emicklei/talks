package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/duckdb/duckdb-go/v2"
)

func loadCSV(csvPath, databasePath string) (resultErr error) {
	log.Printf("Starting import from %q into %q", csvPath, databasePath)

	directory, err := filepath.Abs(csvPath)
	if err != nil {
		return fmt.Errorf("resolve CSV directory: %w", err)
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return fmt.Errorf("read CSV directory: %w", err)
	}
	var files []any
	var placeholders []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".csv") {
			files = append(files, filepath.Join(directory, entry.Name()))
			placeholders = append(placeholders, "?")
		}
	}
	if len(files) == 0 {
		return fmt.Errorf("no CSV files found in %s", directory)
	}
	table := `main."` + strings.ReplaceAll(filepath.Base(directory), `"`, `""`) + `"`
	log.Printf("Found %d CSV files for table %s", len(files), table)

	log.Print("Opening database and starting transaction")
	db, err := sql.Open("duckdb", databasePath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil && resultErr == nil {
			resultErr = fmt.Errorf("close database: %w", err)
		}
	}()

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin import: %w", err)
	}
	defer tx.Rollback()

	log.Print("Reading CSV files")
	query := "CREATE TEMP TABLE csv_import AS SELECT * FROM read_csv([" + strings.Join(placeholders, ", ") + "], delim = ',', quote = '\"', escape = '\"', header = true, strict_mode = true, null_padding = true, union_by_name = true, sample_size = -1)"
	if _, err := tx.Exec(query, files...); err != nil {
		return fmt.Errorf("read CSV files: %w", err)
	}
	log.Printf("Preparing destination table %s", table)
	if _, err := tx.Exec("CREATE TABLE IF NOT EXISTS " + table + " AS SELECT * FROM csv_import WHERE false"); err != nil {
		return fmt.Errorf("create destination table: %w", err)
	}
	log.Printf("Appending rows to %s", table)
	result, err := tx.Exec("INSERT INTO " + table + " BY NAME SELECT * FROM csv_import")
	if err != nil {
		return fmt.Errorf("append CSV data: %w", err)
	}
	written, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count written CSV rows: %w", err)
	}
	log.Print("Committing transaction")
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit import: %w", err)
	}
	log.Printf("Wrote %d rows to %s", written, table)
	var digits int64
	query = `SELECT coalesce(sum(array_length(regexp_extract_all(CAST("n1" AS VARCHAR), '[0-9]'))), 0) FROM ` + table
	if err := db.QueryRow(query).Scan(&digits); err != nil {
		return fmt.Errorf("count n1 digits after committed import: %w", err)
	}
	log.Printf("Table %s contains %d digits in column %q", table, digits, "n1")
	return nil
}
