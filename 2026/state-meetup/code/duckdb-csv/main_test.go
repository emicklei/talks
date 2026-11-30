package main

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCSVImportCommand(t *testing.T) {
	binaryPath := filepath.Join(t.TempDir(), "csv-loader")
	if output, err := exec.Command("go", "build", "-o", binaryPath, ".").CombinedOutput(); err != nil {
		t.Fatalf("build command: %v\n%s", err, output)
	}
	directory := filepath.Join(t.TempDir(), `input"data`)
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []struct{ file, content string }{
		{"input's data.csv", "id,name,n1\n42,\"example, quoted\",123\n"},
		{"other.CSV", "name,id,note,n1\nother,43,extra,4567\nshort,44\n"},
		{"ignored.txt", "not csv"},
	} {
		if err := os.WriteFile(filepath.Join(directory, fixture.file), []byte(fixture.content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(directory, "nested.csv"), 0700); err != nil {
		t.Fatal(err)
	}
	databasePath := filepath.Join(t.TempDir(), "output.duckdb")
	for attempt := 0; attempt < 2; attempt++ {
		output, err := exec.Command(binaryPath, "-csv", directory, "-db", databasePath).CombinedOutput()
		if err != nil {
			t.Fatalf("import command: %v\n%s", err, output)
		}
		if !strings.Contains(string(output), `Wrote 3 rows to main."input""data"`) {
			t.Fatalf("expected count of rows written in this import\n%s", output)
		}
		wantDigits := fmt.Sprintf(`contains %d digits in column "n1"`, (attempt+1)*7)
		if !strings.Contains(string(output), wantDigits) {
			t.Fatalf("expected log %q\n%s", wantDigits, output)
		}
	}
	if err := os.WriteFile(filepath.Join(directory, "invalid.csv"), []byte("id,name\n44,\"unterminated\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command(binaryPath, "-csv", directory, "-db", databasePath).CombinedOutput(); err == nil {
		t.Fatalf("expected failure for an invalid CSV file\n%s", output)
	}

	db, err := sql.Open("duckdb", databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count, total, missingNotes, quotedNames int
	if err := db.QueryRow(`SELECT count(*), sum(id), count(*) FILTER (WHERE note IS NULL), count(*) FILTER (WHERE name = 'example, quoted') FROM "input""data"`).Scan(&count, &total, &missingNotes, &quotedNames); err != nil {
		t.Fatal(err)
	}
	if count != 6 || total != 258 || missingNotes != 4 || quotedNames != 2 {
		t.Fatalf("got count=%d, total=%d, missing notes=%d, quoted names=%d; want 6, 258, 4, 2", count, total, missingNotes, quotedNames)
	}

	t.Run("digits in words", func(t *testing.T) {
		directory := t.TempDir()
		csv := "other,n1\n999,salam3likom\n999,7na 2026\n,\n,\"\"\n"
		if err := os.WriteFile(filepath.Join(directory, "words.csv"), []byte(csv), 0600); err != nil {
			t.Fatal(err)
		}
		output, err := exec.Command(binaryPath, "-csv", directory, "-db", filepath.Join(t.TempDir(), "words.duckdb")).CombinedOutput()
		if err != nil {
			t.Fatalf("import command: %v\n%s", err, output)
		}
		if !strings.Contains(string(output), `contains 6 digits in column "n1"`) {
			t.Fatalf("expected six digits across all n1 values only\n%s", output)
		}
	})
	t.Run("empty directory", func(t *testing.T) {
		output, err := exec.Command(binaryPath, "-csv", t.TempDir(), "-db", filepath.Join(t.TempDir(), "empty.duckdb")).CombinedOutput()
		if err == nil || !strings.Contains(string(output), "no CSV files found") {
			t.Fatalf("expected empty directory failure; got %v\n%s", err, output)
		}
	})
	t.Run("missing flag", func(t *testing.T) {
		output, err := exec.Command(binaryPath).CombinedOutput()
		if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 2 {
			t.Fatalf("expected usage exit code 2; got %v\n%s", err, output)
		}
	})
}
