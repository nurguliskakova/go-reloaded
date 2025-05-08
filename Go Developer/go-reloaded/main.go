package main

import (
	"fmt"
	"go-reloaded/internal/pipeline"
	"os"
)

// main is the entry point for the text processing CLI tool.
// It validates command-line arguments and delegates to the pipeline.
func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <input.txt> <output.txt>\n", os.Args[0])
		os.Exit(1)
	}

	if err := pipeline.ProcessFile(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
