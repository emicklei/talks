package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/parquet-go/parquet-go"
)

func TestQueryFolder(t *testing.T) {
	type record struct {
		ID      int64   `parquet:"id"`
		English *string `parquet:"english,optional"`
		Darija  string  `parquet:"darija_Latn"`
	}
	text := func(s string) *string { return &s }
	folder := t.TempDir()
	if err := parquet.WriteFile(filepath.Join(folder, "a.parquet"), []record{
		{1, text("He is here."), "howa hna"},
		{2, text("Did SHE say that?"), "wach hiya galet hadchi?"},
		{3, text("the theme on the shelf"), "ignored"},
		{4, nil, "ignored"},
		{5, text("he/she"), "howa/hiya"},
		{6, text(""), "ignored"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := parquet.WriteFile(filepath.Join(folder, "b.PARQUET"), []record{
		{7, text("she's ready"), "hiya wajda"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "ignored.txt"), []byte("not parquet"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(folder, "ignored.parquet"), 0700); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := queryFolder(folder, &output); err != nil {
		t.Fatal(err)
	}
	var safeOutput bytes.Buffer
	queryFolderSafe(folder, &safeOutput)
	if !bytes.Equal(safeOutput.Bytes(), output.Bytes()) {
		t.Fatalf("queryFolderSafe output differs: %s", safeOutput.String())
	}
	wantJSONL := "{\"english\":\"He is here.\",\"darija_Latn\":\"howa hna\"}\n" +
		"{\"english\":\"Did SHE say that?\",\"darija_Latn\":\"wach hiya galet hadchi?\"}\n" +
		"{\"english\":\"he/she\",\"darija_Latn\":\"howa/hiya\"}\n" +
		"{\"english\":\"she's ready\",\"darija_Latn\":\"hiya wajda\"}\n"
	if output.String() != wantJSONL {
		t.Fatalf("unexpected JSONL field order: %s", output.String())
	}
	t.Run("safe output failure panics", func(t *testing.T) {
		reader, writer := io.Pipe()
		if err := reader.Close(); err != nil {
			t.Fatal(err)
		}
		defer writer.Close()
		defer func() {
			err, ok := recover().(error)
			if !ok || !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("expected closed pipe panic, got %v", err)
			}
		}()
		queryFolderSafe(folder, writer)
	})
	decoder := json.NewDecoder(&output)
	var got []map[string]any
	for {
		var row map[string]any
		if err := decoder.Decode(&row); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		got = append(got, row)
	}
	want := []map[string]any{
		{"english": "He is here.", "darija_Latn": "howa hna"},
		{"english": "Did SHE say that?", "darija_Latn": "wach hiya galet hadchi?"},
		{"english": "he/she", "darija_Latn": "howa/hiya"},
		{"english": "she's ready", "darija_Latn": "hiya wajda"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestQueryFolderSafeReadFailurePanics(t *testing.T) {
	defer func() {
		err, ok := recover().(error)
		if !ok || !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected missing directory panic, got %v", err)
		}
	}()
	queryFolderSafe(filepath.Join(t.TempDir(), "missing"), io.Discard)
}

func TestQueryFolderNoMatches(t *testing.T) {
	nonMatch := "the shelf"
	for _, rows := range [][]struct {
		English *string `parquet:"english,optional"`
		Darija  string  `parquet:"darija_Latn"`
	}{
		{},
		{{nil, ""}},
		{{&nonMatch, ""}},
	} {
		folder := t.TempDir()
		if err := parquet.WriteFile(filepath.Join(folder, "data.parquet"), rows); err != nil {
			t.Fatal(err)
		}
		var output bytes.Buffer
		if err := queryFolder(folder, &output); err != nil {
			t.Fatal(err)
		}
		if output.Len() != 0 {
			t.Fatalf("expected no matches, got %s", output.String())
		}
	}
}

func TestQueryFolderErrors(t *testing.T) {
	tests := []struct {
		name  string
		setup func(string) error
		want  string
	}{
		{"empty", func(string) error { return nil }, "no Parquet files"},
		{"corrupt", func(folder string) error {
			return os.WriteFile(filepath.Join(folder, "bad.parquet"), []byte("invalid"), 0600)
		}, "read "},
		{"missing column", func(folder string) error {
			return parquet.WriteFile(filepath.Join(folder, "data.parquet"), []struct {
				Other string `parquet:"other"`
			}{{"he"}})
		}, `missing column "english"`},
		{"missing darija", func(folder string) error {
			return parquet.WriteFile(filepath.Join(folder, "data.parquet"), []struct {
				English string `parquet:"english"`
			}{{"he"}})
		}, `missing column "darija_Latn"`},
		{"wrong type", func(folder string) error {
			return parquet.WriteFile(filepath.Join(folder, "data.parquet"), []struct {
				English int64 `parquet:"english"`
			}{{1}})
		}, "must contain strings"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			folder := t.TempDir()
			if err := tt.setup(folder); err != nil {
				t.Fatal(err)
			}
			err := queryFolder(folder, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want error containing %q", err, tt.want)
			}
		})
	}
}
