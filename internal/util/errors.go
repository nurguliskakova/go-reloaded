package util

import (
	"errors"
	"fmt"
)

// Error definitions for the text processing tool.
var (
	ErrArgumentCount = errors.New("invalid number of command-line arguments")
	ErrNotTxtFiles   = errors.New("input and output files must have .txt extension")
	ErrReadingFile   = errors.New("failed to read input file")
	ErrEmptyFile     = errors.New("input file is empty")
	ErrCreatingFile  = errors.New("failed to create output file")
	ErrWritingFile   = errors.New("failed to write to output file")
)

// WrapError wraps an error with additional context.
func WrapError(base error, cause error) error {
	return fmt.Errorf("%w: %v", base, cause)
}
