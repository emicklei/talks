package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	parquetPath := flag.String("parquet", "", "path to the directory containing Parquet files (required)")
	databasePath := flag.String("db", "output.duckdb", "path to the output DuckDB database")
	flag.Parse()

	if *parquetPath == "" || *databasePath == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := loadParquet(*parquetPath, *databasePath); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Loaded Parquet files from %s into %s\n", *parquetPath, *databasePath)
}
