package util

import (
	"regexp"
)

// Regular expressions for text transformations.
var (
	TxtFileFormat          = regexp.MustCompile(`^[a-zA-Z0-9_\.-]+\.txt$`)
	MoreThanOneWhitespace  = regexp.MustCompile(` {2,}`)
	PunctuationWhitespaces = regexp.MustCompile(`\s(?P<punct>[.,;:!?])`)
	NoWhitespaceAfter      = regexp.MustCompile(`([.,!?:;])([a-zA-Z0-9"])`)
	SingleQuotes           = regexp.MustCompile(`\s*'\s*(.*?)\s*'\s*`)
	AnReplaceACap          = regexp.MustCompile(`(?i)(\s|^|[^a-z0-9])(a)\s*('{0,1}|"{0,1})\s*(a|e|i|o|u|h)`)
	HexRe                  = regexp.MustCompile(`(\w+)\s*\(hex\)(\w|\d)?`)
	BinRe                  = regexp.MustCompile(`(\w+)\s*\(bin\)(\w|\d)?`)
	ClearCapitalize        = regexp.MustCompile(`[a-zA-Z0-9]+`)
)

// CompileSubpatternsWithNumbers compiles regex for case transformations with optional counts.
func CompileSubpatternsWithNumbers(subpattern string) *regexp.Regexp {
	return regexp.MustCompile(`^(.*?)\s*\(\s*(?i)` + subpattern + `(,\s*(-?\d+)\s*)?\)(\w|\d)?`)
}
