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