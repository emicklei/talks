Read the Parquet files: match the *.parquet files in the input folder, open each one, and decode its rows into Translation. These four steps are grouped together because parquetio.Read does them internally.
Convert: toRecord turns each row into a CSV record.
Group: AddFixedKey and GroupByKey put every record under one key.
Write: writeCSVFn writes the header and all rows to the single CSV file.


ParDo transforms records in parallel (“fork”).
AddFixedKey assigns every record to one group.
GroupByKey gathers that group into one worker (“join”).
Strictly, Beam calls it a shuffle/aggregation, not a SQL join: it groups records by key rather than matching records from separate datasets. The tradeoff is that all records pass through one worker, creating a scalability bottleneck.