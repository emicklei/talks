package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/apoplexi24/gpandas"
)

// queryFolderSafe assumes valid input and uses panic-on-error helpers.
func queryFolderSafe(folder string, output io.Writer) {
	entries := mustValue(os.ReadDir(folder))
	gp := gpandas.GoPandas{}
	encoder := json.NewEncoder(output)
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".parquet") {
			continue
		}
		df := mustValue(gp.Read_parquet(filepath.Join(folder, entry.Name())))
		matches := df.Where(func(row map[string]any) bool {
			text, ok := row["english"].(string)
			return ok && pronouns.MatchString(text)
		}).MustResult()
		for i := 0; i < matches.Columns["english"].Len(); i++ {
			row := queryRow{
				English: mustValue(matches.Columns["english"].At(i)),
				Darija:  mustValue(matches.Columns["darija_Latn"].At(i)),
			}
			mustSucceed(encoder.Encode(row))
		}
	}
}

func mustValue[T any](value T, err error) T {
	mustSucceed(err)
	return value
}

func mustSucceed(err error) {
	if err != nil {
		panic(err)
	}
}
