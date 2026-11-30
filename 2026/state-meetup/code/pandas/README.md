# Query Parquet with gpandas

```sh
go run . -parquet /path/to/parquet-files
```

The `-parquet` folder flag is required. All `.parquet` files directly in that
folder are read with gpandas (extensions are case-insensitive; no recursion).
Each file becomes a DataFrame, queried with `Where(...).Result()` for whole words
`he` or `she` in the `english` column, ignoring case. Punctuation separates words;
substrings such as `the` and `shelf` do not match. Word boundaries use Go's ASCII
regular-expression semantics.

Matching entries are printed as JSON Lines with `english` first and
`darija_Latn` second, one entry per line. The `darija_Latn` column is required.
Null values do not match. No matches produces no output. Missing or non-string
`english` columns, unreadable files, and folders without Parquet files are errors.
If a later file fails, earlier matches may already have been printed.
Files are processed in filename order, one DataFrame in memory at a time.

`queryFolderSafe` is a simplified copy for valid inputs, without inline error
handling or schema validation. It uses panic-on-error helpers for I/O and
`MustResult()` for filtering. An empty folder produces no output. The CLI
continues to use the original error-returning `queryFolder`.

Requires Go 1.25 or newer (dependency requirements may select a newer toolchain).
Run `go test ./...` to check the query against generated Parquet files.
