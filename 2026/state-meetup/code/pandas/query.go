package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/apoplexi24/gpandas"
)

var pronouns = regexp.MustCompile(`(?i)\b(he|she)\b`)

type queryRow struct {
	English any `json:"english"`
	Darija  any `json:"darija_Latn"`
}

func queryFolder(folder string, output io.Writer) error {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return fmt.Errorf("read parquet directory: %w", err)
	}

	gp := gpandas.GoPandas{}
	encoder := json.NewEncoder(output)
	files := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".parquet") {
			continue
		}
		files++
		path := filepath.Join(folder, entry.Name())
		df, err := gp.Read_parquet(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		english, ok := df.Columns["english"]
		if !ok {
			return fmt.Errorf("%s: missing column %q", path, "english")
		}
		for i := 0; i < english.Len(); i++ {
			value, err := english.At(i)
			if err != nil {
				return fmt.Errorf("%s: read english row %d: %w", path, i, err)
			}
			if value != nil {
				if _, ok := value.(string); !ok {
					return fmt.Errorf("%s: column %q must contain strings, got %T at row %d", path, "english", value, i)
				}
			}
			if _, ok := df.Columns["darija_Latn"]; !ok {
				return fmt.Errorf("%s: missing column %q", path, "darija_Latn")
			}
		}

		matches, err := df.Where(func(row map[string]any) bool {
			text, ok := row["english"].(string)
			return ok && pronouns.MatchString(text)
		}).Result()
		if err != nil {
			return fmt.Errorf("query %s: %w", path, err)
		}
		for i := 0; i < matches.Columns["english"].Len(); i++ {
			english, err := matches.Columns["english"].At(i)
			if err != nil {
				return fmt.Errorf("%s: read column %q row %d: %w", path, "english", i, err)
			}
			darija, err := matches.Columns["darija_Latn"].At(i)
			if err != nil {
				return fmt.Errorf("%s: read column %q row %d: %w", path, "darija_Latn", i, err)
			}
			row := queryRow{English: english, Darija: darija}
			if err := encoder.Encode(row); err != nil {
				return fmt.Errorf("write matches from %s: %w", path, err)
			}
		}
	}
	if files == 0 {
		return fmt.Errorf("no Parquet files found in %s", folder)
	}
	return nil
}
