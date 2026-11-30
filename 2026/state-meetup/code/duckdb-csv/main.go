package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	csvPath := flag.String("csv", "", "path to the directory containing CSV files (required)")
	databasePath := flag.String("db", "output.duckdb", "path to the output DuckDB database")
	flag.Parse()

	if *csvPath == "" || *databasePath == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := loadCSV(*csvPath, *databasePath); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Loaded CSV files from %s into %s\n", *csvPath, *databasePath)
}
