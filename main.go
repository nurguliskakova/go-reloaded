package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"strconv"
)

func main() {
	// Get file names from command line arguments
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <inputfile> <outputfile>")
		return
	}
	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// Open the input file
	inFile, err := os.Open(inputFile)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer inFile.Close()

	// Read the input file
	scanner := bufio.NewScanner(inFile)
	var inputText string
	for scanner.Scan() {
		inputText += scanner.Text() + "\n"
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	// Process the text
	modifiedText := processText(inputText)

	// Write the result to the output file
	outFile, err := os.Create(outputFile)
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer outFile.Close()

	_, err = outFile.WriteString(modifiedText)
	if err != nil {
		fmt.Println("Error writing to file:", err)
	}
}

func processText(text string) string {
	// Replace (hex), (bin), (up), (low), (cap), (low, <num>) etc.
	text = processHexAndBin(text)
	text = processUpLowCap(text)
	text = processPunctuation(text)
	text = processArticles(text)

	return text
}

func processHexAndBin(text string) string {
	// Replace (hex) with decimal equivalent
	hexRegex := regexp.MustCompile(`(\S+)\s*\(hex\)`)
	text = hexRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := strings.Fields(match)
		if len(parts) < 2 {
			return match
		}
		hexVal := parts[0]
		decVal, err := strconv.ParseInt(hexVal, 16, 64)
		if err != nil {
			return match
		}
		return fmt.Sprintf("%d", decVal)
	})

	// Replace (bin) with decimal equivalent
	binRegex := regexp.MustCompile(`(\S+)\s*\(bin\)`)
	text = binRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := strings.Fields(match)
		if len(parts) < 2 {
			return match
		}
		binVal := parts[0]
		decVal, err := strconv.ParseInt(binVal, 2, 64)
		if err != nil {
			return match
		}
		return fmt.Sprintf("%d", decVal)
	})

	return text
}

func processUpLowCap(text string) string {
	// Process (up), (low), (cap) modifications
	upRegex := regexp.MustCompile(`(\S+)\s*\(up(?:,\s*\d+)?\)`)
	text = upRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := strings.Fields(match)
		if len(parts) < 2 {
			return match
		}
		word := parts[0]
		return strings.ToUpper(word)
	})

	lowRegex := regexp.MustCompile(`(\S+)\s*\(low(?:,\s*\d+)?\)`)
	text = lowRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := strings.Fields(match)
		if len(parts) < 2 {
			return match
		}
		word := parts[0]
		return strings.ToLower(word)
	})

	capRegex := regexp.MustCompile(`(\S+)\s*\(cap(?:,\s*\d+)?\)`)
	text = capRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := strings.Fields(match)
		if len(parts) < 2 {
			return match
		}
		word := parts[0]
		return capitalize(word)
	})

	return text
}

func capitalize(word string) string {
	if len(word) > 0 {
		return strings.ToUpper(word[:1]) + word[1:]
	}
	return word
}

func processPunctuation(text string) string {
	// Process punctuation spacing and special rules like '...', '!?'
	punctuationRegex := regexp.MustCompile(`([.,!?;])\s*`)
	text = punctuationRegex.ReplaceAllString(text, "$1")

	// Handle special punctuation cases
	text = strings.ReplaceAll(text, "...", "...")
	text = strings.ReplaceAll(text, "!?", "!?")
	return text
}

func processArticles(text string) string {
	// Replace 'a' with 'an' when necessary
	articleRegex := regexp.MustCompile(`\ba\s+([aeiouhAEIOUH])`)
	text = articleRegex.ReplaceAllString(text, "an $1")
	return text
}

