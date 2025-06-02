// Package main is the entry point of the program
package main

// Import necessary packages:
// fmt - for printing messages
// textprocessor/utils - our custom package for text processing
// os - for file operations and command line arguments
// strings - for string manipulation
import (
	"fmt"
	"os"
	"strings"
	"textprocessor/utils"
)

// main is the entry point function of our program
func main() {
	// Check if exactly 2 arguments are provided (input and output file names)
	// os.Args[0] is the program name, so we need total 3 arguments
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . sample.txt output.txt")
		return
	}

	// Get the input and output file names from command line arguments
	inputFile := os.Args[1]  // First argument is the input file
	outputFile := os.Args[2] // Second argument is the output file

	// Verify that the input file has .txt extension
	if !strings.HasSuffix(inputFile, ".txt") {
		fmt.Println("input file is not a .txt file")
		return
	}

	// Verify that the output file has .txt extension
	if !strings.HasSuffix(outputFile, ".txt") {
		fmt.Println("output file is not a .txt file")
		return
	}

	// Make sure input and output files are different
	if inputFile == outputFile {
		fmt.Println("Files cannot be the same")
		return
	}

	// Read the entire content of the input file
	content, err := os.ReadFile(inputFile)
	if err != nil {
		// If there's an error reading the file (e.g., file doesn't exist),
		// print the error and exit
		fmt.Println("Error reading file:", err)
		return
	}

	// Convert the byte slice to string for processing
	text := string(content)
	// Process the text using our custom utils package
	text = utils.Process(text)

	// Write the processed text to the output file
	// 0o666 sets file permissions to read/write for all users
	err = os.WriteFile(outputFile, []byte(text), 0o666)
	if err != nil {
		// If there's an error writing to the file,
		// print the error and exit
		fmt.Println("Error writing file:", err)
		return
	}
}
