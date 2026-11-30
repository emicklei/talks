# CSV to DuckDB

Load CSV files from a directory into a persistent DuckDB database:

```sh
go run . -csv ./csv-files -db output.duckdb
```

The `-csv` directory flag is required. `-db` defaults to `output.duckdb`. All `.csv` files directly in the directory are loaded into a table named after the directory; extensions are case-insensitive and subdirectories are not scanned. The table is created if needed, otherwise rows are appended. Running the command again appends the same rows again.

CSV files must be comma-separated with a header row and standard double-quote escaping. DuckDB automatically detects column types, sampling all rows for type inference. Files are combined by column name, with missing columns filled with NULL. Existing tables must be compatible with the imported columns and types. The import is transactional and fails if the directory has no CSV files or any file cannot be loaded.

After committing, the program logs the number of rows written by this import, excluding previously loaded rows.
It also logs the total occurrences of digits `0` through `9` in the destination
table's `n1` column across all rows, including previously loaded rows, regardless
of the column's position. Values are converted to
text for counting; NULL and empty values contribute zero. A statistics-query
failure is reported after the import has already committed.

Building requires Go and a C compiler with CGO enabled. Run `go test ./...` to check the command and database behavior.