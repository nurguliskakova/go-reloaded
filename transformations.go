package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

// convertNumbers replaces hexadecimal and binary numbers with their decimal equivalents
func (p *Processor) convertNumbers(text string) string {
	// Handle hexadecimal (e.g., "42 (hex)" → "66")
	text = p.regexes.Hex.ReplaceAllStringFunc(text, func(match string) string {
		submatches := p.regexes.Hex.FindStringSubmatch(match)
		if len(submatches) > 1 {
			if num, err := strconv.ParseInt(submatches[1], 16, 64); err == nil {
				return fmt.Sprintf("%d", num)
			}
			log.Printf("Invalid hex number: %s", submatches[1])
		}
		return match
	})

	// Handle binary (e.g., "10 (bin)" → "2")
	text = p.regexes.Bin.ReplaceAllStringFunc(text, func(match string) string {
		submatches := p.regexes.Bin.FindStringSubmatch(match)
		if len(submatches) > 1 {
			if num, err := strconv.ParseInt(submatches[1], 2, 64); err == nil {
				return fmt.Sprintf("%d", num)
			}
			log.Printf("Invalid binary number: %s", submatches[1])
		}
		return match
	})

	return text
}

// convertCases handles case conversions (up, low, cap) for single or multiple words
func (p *Processor) convertCases(text string) string {
	// Handle multiple words (e.g., "this is test (up, 2)" → "this IS TEST")
	text = p.regexes.CaseNumber.ReplaceAllStringFunc(text, func(match string) string {
		submatches := p.regexes.CaseNumber.FindStringSubmatch(match)
		if len(submatches) < 4 {
			return match
		}
		words := strings.Fields(submatches[1])
		count, err := strconv.Atoi(submatches[3])
		if err != nil {
			log.Printf("Invalid number in case conversion: %s", submatches[3])
			return match
		}
		if count > len(words) {
			count = len(words)
		}
		targetWords := words[len(words)-count:]
		modified := make([]string, len(targetWords))
		for i, word := range targetWords {
			switch strings.ToLower(submatches[2]) {
			case "up":
				modified[i] = strings.ToUpper(word)
			case "low":
				modified[i] = strings.ToLower(word)
			case "cap":
				modified[i] = strings.Title(strings.ToLower(word))
			}
		}
		return strings.Join(append(words[:len(words)-count], modified...), " ")
	})

	// Handle single word (e.g., "hello (up)" → "HELLO")
	text = p.regexes.CaseSingle.ReplaceAllStringFunc(text, func(match string) string {
		submatches := p.regexes.CaseSingle.FindStringSubmatch(match)
		if len(submatches) < 3 {
			return match
		}
		switch strings.ToLower(submatches[2]) {
		case "up":
			return strings.ToUpper(submatches[1])
		case "low":
			return strings.ToLower(submatches[1])
		case "cap":
			return strings.Title(strings.ToLower(submatches[1]))
		}
		return match
	})

	return text
}

// formatPunctuation adjusts spacing around punctuation and quotes
func (p *Processor) formatPunctuation(text string) string {
	// Handle single punctuation marks (e.g., "Hello , world" → "Hello, world")
	text = p.regexes.SinglePunc.ReplaceAllString(text, "$1$2 ")

	// Handle groups of punctuation (e.g., "Test ... yes" → "Test... yes")
	text = p.regexes.GroupPunc.ReplaceAllString(text, "$1$2 ")

	// Normalize multiple spaces
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")

	return strings.TrimSpace(text)
}

// adjustArticles converts "a" to "an" before vowels or 'h'
func (p *Processor) adjustArticles(text string) que {
	words := strings.Fields(text)
	for i := 0; i < len(words)-1; i++ {
		if strings.ToLower(words[i]) == "a" {
			nextWord := strings.ToLower(words[i+1])
			if len(nextWord) > 0 && strings.ContainsAny(nextWord[0:1], "aeiouh") {
				words[i] = "an"
			}
		}
	}
	return strings.Join(words, " ")
}
```