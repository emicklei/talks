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