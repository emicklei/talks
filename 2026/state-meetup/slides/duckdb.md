# DuckDB

DuckDB is an open-source database designed for fast **data analysis directly on your computer**, without needing a separate server.

"the SQLite for analytics"

**What does it look like in Go** ?

---
# DuckDB for Go conforms to "database/sql"

```
db, err := sql.Open("duckdb", databasePath)
if err != nil {
    return fmt.Errorf("open database: %w", err)
}
defer func() {
    if err := db.Close(); err != nil && resultErr == nil {
        resultErr = fmt.Errorf("close database: %w", err)
    }
}()
```

---
# DuckDB is transactional, the "A" in ACID (1)

```
tx, err := db.Begin()
if err != nil {
    return fmt.Errorf("begin import: %w", err)
}
defer tx.Rollback()
```

(1) Atomicity, Consistency, Isolation, and Durability

---
# DuckDB can infer schema (all files!)

```
query := "CREATE TEMP TABLE parquet_import AS 
    SELECT * FROM read_parquet([" + strings.Join(placeholders, ", ") + "], 
    union_by_name = true)"

if _, err := tx.Exec(query, files...); err != nil {
    return fmt.Errorf("read Parquet files: %w", err)
}
```

---
# DuckDB insert all entries from all files

```
if _, err := tx.Exec(
    "INSERT INTO " + table + 
    " BY NAME SELECT * FROM parquet_import"); err != nil {

    return fmt.Errorf("append Parquet data: %w", err)
}
```

BY NAME tells DuckDB to match source columns to destination columns by name rather than position.

---
# DuckDB commit

```
log.Print("Committing transaction")
if err := tx.Commit(); err != nil {
    return fmt.Errorf("commit import: %w", err)
}
```

---
# DuckDB count the **rows** and **words**

Rows
```
var count int64
if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil {
    return fmt.Errorf("count rows after committed import: %w", err)
}
```

Words
```
if err := db.QueryRow(
    `SELECT coalesce(sum(array_length(regexp_extract_all("darija_Latn", '\S+'))), 0) FROM ` + 
    
    table).Scan(&words); err != nil {
    return fmt.Errorf("count darija_Latn words after committed import: %w", err)
}
```

---
# DuckDB commit

demo

---
# DuckDB and CSV

Prepare and create Table
```
query := "CREATE TEMP TABLE csv_import AS SELECT * FROM read_csv([" + 
    strings.Join(placeholders, ", ") + 
    "], delim = ',', quote = '\"', escape = '\"', 
        header = true, strict_mode = true, null_padding = true, 
        union_by_name = true, sample_size = -1)"

if _, err := tx.Exec(query, files...); err != nil {
    return fmt.Errorf("read CSV files: %w", err)
}

if _, err := tx.Exec(
    "CREATE TABLE IF NOT EXISTS " + table + " AS SELECT * FROM csv_import WHERE false"); 
    err != nil {
    return fmt.Errorf("create destination table: %w", err)
}
```

---
# DuckDB importing files

![height:500px center](./img/darija-topics-csv.png)

---
# DuckDB importing files

![height:500px center](./img/time-csv.png)

---
# DuckDB importing files

```
result, err := tx.Exec("INSERT INTO " + table + " BY NAME SELECT * FROM csv_import")
if err != nil {
    return fmt.Errorf("append CSV data: %w", err)
}
```

--- 
# DuckDB count the total digits used in the first column "n1" of each row

```
query = `SELECT 
    coalesce(
        sum(
            array_length(
                regexp_extract_all(
                    CAST("n1" AS VARCHAR), '[0-9]'))), 0)
    FROM ` + table
    
if err := db.QueryRow(query).Scan(&digits); err != nil {
    return fmt.Errorf("count n1 digits after committed import: %w", err)
}
```

---
# DuckDB importing CSV

demo