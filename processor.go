package main

import (
	"strings"
)

// Processor handles text transformations
type Processor struct {
	regexes *Regexes
}

// NewProcessor creates a new Processor instance with pre-compiled regexes
func NewProcessor() *Processor {
	return &Processor{
		regexes: NewRegexes(),
	}
}

// Process applies all transformations to the input text
func (p *Processor) Process(text string) string {
	if text == "" {
		return text
	}

	// Extract quoted sections to prevent transformations inside
	quotePlaceholder := "__QUOTE_%d__"
	quotes := make([]string, 0)
	quoteCount := 0

	// Replace quoted sections with placeholders
	text = p.regexes.Quote.ReplaceAllStringFunc(text, func(match string) string {
		quotes = append(quotes, match)
		placeholder := fmt.Sprintf(quotePlaceholder, quoteCount)
		quoteCount++
		return placeholder
	})

	// Apply transformations
	text = p.convertNumbers(text)
	text = p.convertCases(text)
	text = p.formatPunctuation(text)
	text = p.adjustArticles(text)

	// Restore quoted sections
	for i, quote := range quotes {
		placeholder := fmt.Sprintf(quotePlaceholder, i)
		// Apply case transformations inside quotes if specified
		quoteContent := strings.Trim(quote, "'")
		processedQuote := p.convertCases(quoteContent)
		text = strings.ReplaceAll(text, placeholder, fmt.Sprintf("'%s'", processedQuote))
	}

	return text
}
