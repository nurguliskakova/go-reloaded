// Package utils contains text processing utilities
package utils

// Process takes a string input and applies a series of text transformations
// It keeps processing the text until no more changes are made
func Process(str string) string {
	for {
		// Store the current state of the text
		prev := str

		// Apply a series of transformations:
		str = AllGrammar(str) // Apply grammar rules
		str = Case(str)       // Apply case transformations
		str = CmdDecim(str)   // Apply decimal formatting

		// If no changes were made in this iteration, we're done
		if str == prev {
			break
		}
	}
	return str
}
