package test

import (
	"go-reloaded/internal/pipeline"
	"go-reloaded/internal/util"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProcessFile(t *testing.T) {
	tempDir := t.TempDir()

	tests := []struct {
		name           string
		inputContent   string
		expectedOutput string
		inputFile      string
		outputFile     string
		shouldFail     bool
		expectedError  error
	}{
		{
			name:           "Basic transformations",
			inputContent:   "Simply add 42 (hex) and 10 (bin)\nPunctuation tests are ... kinda boring ,what do you think ?",
			expectedOutput: "Simply add 66 and 2\nPunctuation tests are... kinda boring, what do you think?\n",
			inputFile:      filepath.Join(tempDir, "input1.txt"),
			outputFile:     filepath.Join(tempDir, "output1.txt"),
			shouldFail:     false,
		},
		{
			name:           "Complex case transformations",
			inputContent:   "it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6)",
			expectedOutput: "It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness\n",
			inputFile:      filepath.Join(tempDir, "input2.txt"),
			outputFile:     filepath.Join(tempDir, "output2.txt"),
			shouldFail:     false,
		},
		{
			name:          "Empty file",
			inputContent:  "",
			inputFile:     filepath.Join(tempDir, "empty.txt"),
			outputFile:    filepath.Join(tempDir, "output3.txt"),
			shouldFail:    true,
			expectedError: util.ErrEmptyFile,
		},
		{
			name:          "Invalid extension",
			inputContent:  "test",
			inputFile:     filepath.Join(tempDir, "input.doc"),
			outputFile:    filepath.Join(tempDir, "output4.txt"),
			shouldFail:    true,
			expectedError: util.ErrNotTxtFiles,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(tt.inputFile, []byte(tt.inputContent), 0o644); err != nil {
				t.Fatalf("Failed to write input file: %v", err)
			}

			err := pipeline.ProcessFile(tt.inputFile, tt.outputFile)

			if tt.shouldFail {
				if err != tt.expectedError {
					t.Errorf("Expected error %v, got %v", tt.expectedError, err)
				}
				return
			}

			if err != nil {
				t.Errorf("ProcessFile failed: %v", err)
				return
			}

			outputContent, err := os.ReadFile(tt.outputFile)
			if err != nil {
				t.Fatalf("Failed to read output file: %v", err)
			}

			if strings.TrimSpace(string(outputContent)) != strings.TrimSpace(tt.expectedOutput) {
				t.Errorf("Output mismatch:\nExpected: %q\nGot: %q", tt.expectedOutput, string(outputContent))
			}
		})
	}
}
