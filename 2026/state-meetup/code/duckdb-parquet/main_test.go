package main

import (
	"bytes"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadParquet(t *testing.T) {
	var logs bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(originalOutput) })

	directory := filepath.Join(t.TempDir(), `input"data`)
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	databasePath := filepath.Join(t.TempDir(), "output.duckdb")

	fixtureDB, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []struct{ file, query string }{
		{"input's data.parquet", "SELECT 42 AS id, 'example' AS name, '  salam   labas ' AS darija_Latn"},
		{"other.PARQUET", "SELECT 43 AS id, 'other' AS name, 'extra' AS note"},
	} {
		path := filepath.Join(directory, fixture.file)
		if _, err := fixtureDB.Exec("COPY (" + fixture.query + ") TO '" + strings.ReplaceAll(path, "'", "''") + "' (FORMAT PARQUET)"); err != nil {
			t.Fatal(err)
		}
	}
	if closeErr := fixtureDB.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err := os.WriteFile(filepath.Join(directory, "ignored.txt"), []byte("not parquet"), 0600); err != nil {
		t.Fatal(err)
	}
	for attempt := 0; attempt < 2; attempt++ {
		logs.Reset()
		if err := loadParquet(directory, databasePath); err != nil {
			t.Fatal(err)
		}
		want := fmt.Sprintf(`Table main."input""data" contains %d rows`, (attempt+1)*2)
		if !strings.Contains(logs.String(), want) {
			t.Fatalf("expected log %q, got %s", want, logs.String())
		}
		wantWords := fmt.Sprintf("contains %d words in darija_Latn", (attempt+1)*2)
		if !strings.Contains(logs.String(), wantWords) {
			t.Fatalf("expected log %q, got %s", wantWords, logs.String())
		}
	}
	if err := os.WriteFile(filepath.Join(directory, "invalid.parquet"), []byte("not parquet"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := loadParquet(directory, databasePath); err == nil {
		t.Fatal("expected an error for an invalid Parquet file")
	}

	db, err := sql.Open("duckdb", databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count, total, missingNotes int
	if err := db.QueryRow(`SELECT count(*), sum(id), count(*) FILTER (WHERE note IS NULL) FROM "input""data"`).Scan(&count, &total, &missingNotes); err != nil {
		t.Fatal(err)
	}
	if count != 4 || total != 170 || missingNotes != 2 {
		t.Fatalf("got count=%d, total=%d, missing notes=%d; want 4, 170, 2", count, total, missingNotes)
	}
}

func TestLoadParquetWordCounts(t *testing.T) {
	for _, tt := range []struct {
		name  string
		query string
		words int
	}{
		{"whitespace and nulls", `SELECT * FROM (VALUES (''), ('   '), (NULL), (E' wa\tnta\nlabas '), ('salam!')) AS t(darija_Latn)`, 4},
		{"all null", `SELECT NULL::VARCHAR AS darija_Latn`, 0},
		{"no rows", `SELECT NULL::VARCHAR AS darija_Latn WHERE false`, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			originalOutput := log.Writer()
			log.SetOutput(&logs)
			t.Cleanup(func() { log.SetOutput(originalOutput) })

			directory := t.TempDir()
			fixtureDB, err := sql.Open("duckdb", "")
			if err != nil {
				t.Fatal(err)
			}
			defer fixtureDB.Close()
			path := filepath.Join(directory, "data.parquet")
			if _, err := fixtureDB.Exec("COPY (" + tt.query + ") TO '" + strings.ReplaceAll(path, "'", "''") + "' (FORMAT PARQUET)"); err != nil {
				t.Fatal(err)
			}
			if err := loadParquet(directory, filepath.Join(t.TempDir(), "output.duckdb")); err != nil {
				t.Fatal(err)
			}
			want := fmt.Sprintf("contains %d words in darija_Latn", tt.words)
			if !strings.Contains(logs.String(), want) {
				t.Fatalf("expected log %q, got %s", want, logs.String())
			}
		})
	}
}

func TestLoadParquetEmptyDirectory(t *testing.T) {
	if err := loadParquet(t.TempDir(), filepath.Join(t.TempDir(), "output.duckdb")); err == nil {
		t.Fatal("expected an error when no Parquet files are found")
	}
}
