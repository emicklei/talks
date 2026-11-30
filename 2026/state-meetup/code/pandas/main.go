package main

import (
	"flag"
	"log"
	"os"
)

func main() {
	folder := flag.String("parquet", "", "path to the directory containing Parquet files (required)")
	flag.Parse()
	if *folder == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := queryFolder(*folder, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
