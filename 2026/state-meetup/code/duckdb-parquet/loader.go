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

func loadParquet(parquetPath, databasePath string) (resultErr error) {
	log.Printf("Starting import from %q into %q", parquetPath, databasePath)

	directory, err := filepath.Abs(parquetPath)
	if err != nil {
		return fmt.Errorf("resolve Parquet directory: %w", err)
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return fmt.Errorf("read Parquet directory: %w", err)
	}
	var files []any
	var placeholders []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".parquet") {
			files = append(files, filepath.Join(directory, entry.Name()))
			placeholders = append(placeholders, "?")
		}
	}
	if len(files) == 0 {
		return fmt.Errorf("no Parquet files found in %s", directory)
	}
	table := `main."` + strings.ReplaceAll(filepath.Base(directory), `"`, `""`) + `"`
	log.Printf("Found %d Parquet files for table %s", len(files), table)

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

	log.Print("Reading Parquet files")
	query := "CREATE TEMP TABLE parquet_import AS SELECT * FROM read_parquet([" + strings.Join(placeholders, ", ") + "], union_by_name = true)"
	if _, err := tx.Exec(query, files...); err != nil {
		return fmt.Errorf("read Parquet files: %w", err)
	}
	log.Printf("Preparing destination table %s", table)
	if _, err := tx.Exec("CREATE TABLE IF NOT EXISTS " + table + " AS SELECT * FROM parquet_import WHERE false"); err != nil {
		return fmt.Errorf("create destination table: %w", err)
	}
	log.Printf("Appending rows to %s", table)
	if _, err := tx.Exec("INSERT INTO " + table + " BY NAME SELECT * FROM parquet_import"); err != nil {
		return fmt.Errorf("append Parquet data: %w", err)
	}
	log.Print("Committing transaction")
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit import: %w", err)
	}
	var count int64
	if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil {
		return fmt.Errorf("count rows after committed import: %w", err)
	}
	log.Printf("Table %s contains %d rows", table, count)
	var words int64
	if err := db.QueryRow(`SELECT coalesce(sum(array_length(regexp_extract_all("darija_Latn", '\S+'))), 0) FROM ` + table).Scan(&words); err != nil {
		return fmt.Errorf("count darija_Latn words after committed import: %w", err)
	}
	log.Printf("Table %s contains %d words in darija_Latn", table, words)
	return nil
}
