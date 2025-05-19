package main

import (
	"fmt"
	"os"

	"textprocessor/processor"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <input_file> <output_file>")
		os.Exit(1)
	}

	inputFile, outputFile := os.Args[1], os.Args[2]

	input, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input file: %v\n", err)
		os.Exit(1)
	}

	processed, err := processor.ProcessText(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error processing text: %v\n", err)
		os.Exit(1)
	}

	err = os.WriteFile(outputFile, []byte(processed), 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
		os.Exit(1)
	}
}
