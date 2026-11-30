# Parquet to DuckDB

Load Parquet files from a directory into a persistent DuckDB database:

```sh
go run . -parquet ./parquet-files -db output.duckdb
```

The `-parquet` directory flag is required. `-db` defaults to `output.duckdb`. All `.parquet` files directly in the directory are loaded into a table named after the directory; extensions are case-insensitive and subdirectories are not scanned. The table is created if needed, otherwise rows are appended. Running the command again appends the same rows again.

Files are combined by column name, with missing columns filled with NULL. Existing tables must be compatible with the imported columns and types. The import is transactional and fails if the directory has no Parquet files or any file cannot be loaded.

After committing the import, the program queries and logs the destination table's total row count and total word count in `darija_Latn`, including previously loaded rows. Words are whitespace-separated tokens; NULL and empty values contribute zero. The destination table must have a string `darija_Latn` column; a word-count query failure is reported after the import has already committed.

Building requires Go and a C compiler with CGO enabled. Run `go test ./...` to check the loader.