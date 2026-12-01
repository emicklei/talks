---
marp: true
theme: default
paginate: true 
color: "#EEE"
backgroundColor: "#26015c"
footer: <b>BBTG</b>
header: <h4>Dec 2026, State of Go in Data Engineering</h4>

---
<style>
section strong,
section b {
  color: #ff4200;
  font-weight: 800;
}
</style>

# State of Go in Data Engineering

using Go where Python still dominates


<style>
pre,code {
  background: #00527A;
  color: yellow;
}
code[contenteditable]:focus {
  outline: 2px solid orange;
  cursor: text;
}
table,td {
  color: black;
}
</style>

---
# Who am i

![height:80px center](./img/emicklei_hackers_logo.png)

- chief platform engineering (day) at BBTG
- open-source developer (night)
    - **go-restful** - REST-ful framework (part of k8s)
    - **melrōse** - Music programming
    - **proto** - ProtocolBuffers parser
    - **dot** - Graphviz DOT writer
    - **pgtalk** - Postgres access code generator

---
# Topics

- Apache Beam **for Go**
    - Parquet
- Jupyter Notebook **for Go**
- DuckDB **for Go**
    - Parquet
    - CSV
- Pandas **for Go**

---
# Data Engineering

Data engineering is the practice of building the systems that **collect, clean, store, and move raw data** so people and apps can actually use it.

---
# Parquet : File format

Processing Parquet files to produce a CSV, **what does it look like in Go** ?

---
# Parquet : Sources

![files](./img/parquet-files.png)

---
# Parquet : Schema

![schema](./img/parquet-file-format.png)

---
# Parquet : Output CSV

| english | darija_ltn |
|---------|----------------|
|The car is fixed|tomobil tSawbat|

---
# Parquet : Use Apache Beam for Go

Apache Beam (Batch + strEAM) is an open-source, unified model for defining **batch and streaming** data-parallel processing pipelines.

---
# Parquet : Use Apache Beam for Go

```
// Translation selects only the two columns of interest from the Parquet schema.
// Field names must match the (capitalized) Parquet column names for parquet-go to find them.

type Translation struct {
	Darija_Latn *string `parquet:"name=darija_Latn, type=BYTE_ARRAY, convertedtype=UTF8, repetitiontype=OPTIONAL"`
	English     *string `parquet:"name=english, type=BYTE_ARRAY, convertedtype=UTF8, repetitiontype=OPTIONAL"`
}
```

---
# Parquet : Use Apache Beam for Go
```
// CSV record

func toRecord(t Translation) []string {
	return []string{deref(t.Darija_Latn), deref(t.English)}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
```

---
# Parquet : Use Apache Beam for Go

![height:160px center](./img/beam.png)

---
# Parquet : Use Apache Beam for Go

```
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
```

---
# Parquet : Use Apache Beam for Go

demo

---
# Jupyter Notebook

A Jupyter Notebook is a web-based tool that lets you write and run code in small chunks, while mixing in notes, charts, and results all in one place.

Most books use Python as the language, **what does it look like in Go** ?

--- 
# Jupyter Notebook

demo

---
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

---
# Pandas : Dataframes

Pandas is like a supercharged version of Microsoft Excel built directly into Python, **what does it like in Go ?**

--- 
# Pandas : Dataframes

Extract from the set of Parquet files, all entries for which the english translation includes "he" or "she".

Output JSON lines.

--- 
# Pandas : Dataframes

```
var pronouns = regexp.MustCompile(`(?i)\b(he|she)\b`)
```

--- 
# Pandas : Dataframes

```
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
			row := make(map[string]any, 2)
			for _, name := range []string{"darija_Latn", "english"} {
				row[name] = mustValue(matches.Columns[name].At(i))
			}
			mustSucceed(encoder.Encode(row))
```
--- 
# Pandas : Dataframes

demo

---
# Data Engineering in Go

- **Pandas** and **Jupyter** have Go "look-a-likes" of strong Python solutions
- **Jupyter Book** is nice for runnable tutorials ; Go maybe too verbose syntax
- **DuckDB** and **Apache Beam** are very accessible from Go
    - support for batch Parquet file loading
    - support for batch CSV file loading

---
# thank you


Slide deck (Creative Commons)

**github.com/emicklei/talks**

![height:80px center](./img/emicklei_hackers_logo.png)

