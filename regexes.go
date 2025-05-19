package main

import "regexp"

// Regexes holds compiled regular expressions for text processing
type Regexes struct {
	Hex        *regexp.Regexp // Matches hexadecimal numbers, e.g., "42 (hex)"
	Bin        *regexp.Regexp // Matches binary numbers, e.g., "10 (bin)"
	CaseNumber *regexp.Regexp // Matches case conversions with word count, e.g., "(up, 2)"
	CaseSingle *regexp.Regexp // Matches single word case conversions, e.g., "(up)"
	SinglePunc *regexp.Regexp // Matches single punctuation marks, e.g., "Hello , world"
	GroupPunc  *regexp.Regexp // Matches punctuation groups, e.g., "Test ..."
	Quote      *regexp.Regexp // Matches quoted text, e.g., "' awesome '"
}

// NewRegexes initializes and returns a Regexes instance with compiled regex patterns
func NewRegexes() *Regexes {
	return &Regexes{
		Hex:        regexp.MustCompile(`(\w+)\s*\([hH][eE][xX]\)`),
		Bin:        regexp.MustCompile(`(\w+)\s*\([bB][iI][nN]\)`),
		CaseNumber: regexp.MustCompile(`(\S+(?:\s+\S+)*)\s*\(([uU][pP]|[lL][oO][wW]|[cC][aA][pP]),\s*(\d+)\)`),
		CaseSingle: regexp.MustCompile(`(\S+)\s*\(([uU][pP]|[lL][oO][wW]|[cC][aA][pP])\)`),
		SinglePunc: regexp.MustCompile(`(\S)\s*([.,!?:;])\s*`),
		GroupPunc:  regexp.MustCompile(`(\S)\s*([.!?]{2,})\s*`),
		Quote:      regexp.MustCompile(`'([^']*)'`), // Simplified to capture content between single quotes
	}
}