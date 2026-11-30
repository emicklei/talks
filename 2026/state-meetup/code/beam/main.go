// Command parquet2csv reads the "darija_Ltn" and "english" columns from all
// Parquet files in a folder and writes them to a single CSV file using Apache Beam.
package main

import (
	"context"
	"encoding/csv"
	"flag"
	"log"
	"path/filepath"
	"reflect"

	"github.com/apache/beam/sdks/v2/go/pkg/beam"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/io/filesystem"
	_ "github.com/apache/beam/sdks/v2/go/pkg/beam/io/filesystem/local"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/io/parquetio"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/register"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/x/beamx"
)

var (
	input  = flag.String("input", "./data", "folder containing the Parquet files")
	output = flag.String("output", "output.csv", "CSV file to write")
)

// Translation selects only the two columns of interest from the Parquet schema.
// Field names must match the (capitalized) Parquet column names for parquet-go to find them.
type Translation struct {
	Darija_Latn *string `parquet:"name=darija_Latn, type=BYTE_ARRAY, convertedtype=UTF8, repetitiontype=OPTIONAL"`
	English     *string `parquet:"name=english, type=BYTE_ARRAY, convertedtype=UTF8, repetitiontype=OPTIONAL"`
}

func init() {
	beam.RegisterType(reflect.TypeOf((*Translation)(nil)).Elem())
	register.Function1x1(toRecord)
	register.DoFn3x1[context.Context, int, func(*[]string) bool, error](&writeCSVFn{})
	register.Iter1[[]string]()
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func toRecord(t Translation) []string {
	return []string{deref(t.Darija_Latn), deref(t.English)}
}

// writeCSVFn writes all grouped records, preceded by a header, into one CSV file.
type writeCSVFn struct {
	Filename string `json:"filename"`
}

func (f *writeCSVFn) ProcessElement(ctx context.Context, _ int, rows func(*[]string) bool) error {
	fs, err := filesystem.New(ctx, f.Filename)
	if err != nil {
		return err
	}
	defer fs.Close()

	wc, err := fs.OpenWrite(ctx, f.Filename)
	if err != nil {
		return err
	}
	w := csv.NewWriter(wc)
	if err := w.Write([]string{"darija_Latn", "english"}); err != nil {
		wc.Close()
		return err
	}
	var row []string
	for rows(&row) {
		if err := w.Write(row); err != nil {
			wc.Close()
			return err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		wc.Close()
		return err
	}
	return wc.Close()
}

func main() {
	flag.Parse()
	beam.Init()

	pipeline, scope := beam.NewPipelineWithRoot()

	glob := filepath.Join(*input, "*.parquet")
	translations := parquetio.Read(scope, glob, reflect.TypeOf(Translation{}))
	records := beam.ParDo(scope, toRecord, translations)

	// Group everything under one key so a single worker writes a single file.
	grouped := beam.GroupByKey(scope, beam.AddFixedKey(scope, records))
	beam.ParDo0(scope, &writeCSVFn{Filename: *output}, grouped)

	if err := beamx.Run(context.Background(), pipeline); err != nil {
		log.Fatalf("pipeline failed: %v", err)
	}
}
