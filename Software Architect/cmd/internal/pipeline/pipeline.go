package pipeline

import (
	"bufio"
	"os"
	"strings"

	"go-reloaded/internal/transform"
	"go-reloaded/internal/util"
)

// ProcessFile reads the input file, applies transformations, and writes to the output file.
// It validates file extensions and handles errors robustly.
func ProcessFile(inputPath, outputPath string) error {
	// Validate file extensions
	if !util.TxtFileFormat.MatchString(inputPath) || !util.TxtFileFormat.MatchString(outputPath) {
		return util.ErrNotTxtFiles
	}

	// Open input file
	inputFile, err := os.Open(inputPath)
	if err != nil {
		return util.WrapError(util.ErrReadingFile, err)
	}
	defer inputFile.Close()

	// Read lines
	var lines []string
	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return util.WrapError(util.ErrReadingFile, err)
	}
	if len(lines) == 0 {
		return util.ErrEmptyFile
	}

	// Process lines
	processed := make([]string, len(lines))
	for i, line := range lines {
		processed[i] = transform.ProcessLine(line)
	}

	// Create output file
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return util.WrapError(util.ErrCreatingFile, err)
	}
	defer outputFile.Close()

	// Write processed lines
	writer := bufio.NewWriter(outputFile)
	for _, line := range processed {
		if _, err := writer.WriteString(line + "\n"); err != nil {
			return util.WrapError(util.ErrWritingFile, err)
		}
	}
	if err := writer.Flush(); err != nil {
		return util.WrapError(util.ErrWritingFile, err)
	}

	return nil
}
