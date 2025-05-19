package processor

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ProcessText applies all transformations to the input text.
func ProcessText(input string) (string, error) {
	lines := strings.Split(input, "\n")
	var result []string

	for _, line := range lines {
		processed, err := processLine(line)
		if err != nil {
			return "", err
		}
		result = append(result, processed)
	}

	return strings.Join(result, "\n"), nil
}

// processLine processes a single line of text with all transformations.
func processLine(line string) (string, error) {
	// Step 1: Handle quotes
	line = handleQuotes(line)

	// Step 2: Handle (hex) and (bin) conversions
	var err error
	line, err = handleNumberConversions(line)
	if err != nil {
		return "", err
	}

	// Step 3: Handle (up), (low), (cap) transformations
	line, err = handleCaseTransformations(line)
	if err != nil {
		return "", err
	}

	// Step 4: Handle punctuation spacing
	line = handlePunctuation(line)

	// Step 5: Handle 'a' to 'an' conversion
	line = handleArticleConversion(line)

	return line, nil
}

// handleQuotes processes single quotes around words.
func handleQuotes(line string) string {
	re := regexp.MustCompile(`'([^']+)'`)
	return re.ReplaceAllStringFunc(line, func(match string) string {
		inner := strings.Trim(match, "'")
		words := strings.Fields(inner)
		if len(words) == 0 {
			return match
		}
		return "'" + strings.Join(words, " ") + "'"
	})
}

// handleNumberConversions processes (hex) and (bin) tags.
func handleNumberConversions(line string) (string, error) {
	// Handle (hex)
	reHex := regexp.MustCompile(`(\w+)\s*\(hex\)`)
	line = reHex.ReplaceAllStringFunc(line, func(match string) string {
		hexNum := strings.TrimSuffix(match, " (hex)")
		dec, err := strconv.ParseInt(hexNum, 16, 64)
		if err != nil {
			return match // Preserve original on error
		}
		return fmt.Sprintf("%d", dec)
	})

	// Handle (bin)
	reBin := regexp.MustCompile(`(\w+)\s*\(bin\)`)
	line = reBin.ReplaceAllStringFunc(line, func(match string) string {
		binNum := strings.TrimSuffix(match, " (bin)")
		dec, err := strconv.ParseInt(binNum, 2, 64)
		if err != nil {
			return match // Preserve original on error
		}
		return fmt.Sprintf("%d", dec)
	})

	return line, nil
}

// handleCaseTransformations processes (up), (low), (cap) tags.
func handleCaseTransformations(line string) (string, error) {
	// Handle (up, <number>), (low, <number>), (cap, <number>)
	reMulti := regexp.MustCompile(`\((up|low|cap),\s*(\d+)\)`)
	line = reMulti.ReplaceAllStringFunc(line, func(match string) string {
		parts := strings.Split(strings.Trim(match, "()"), ",")
		if len(parts) != 2 {
			return match
		}
		op, numStr := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		num, err := strconv.Atoi(numStr)
		if err != nil {
			return match
		}

		// Find the words before the tag
		idx := strings.Index(line, match)
		if idx == -1 {
			return match
		}
		before := line[:idx]
		words := strings.Fields(before)
		if len(words) < num {
			return match // Not enough words
		}

		// Transform the last 'num' words
		for i := len(words) - num; i < len(words); i++ {
			switch op {
			case "up":
				words[i] = strings.ToUpper(words[i])
			case "low":
				words[i] = strings.ToLower(words[i])
			case "cap":
				words[i] = strings.Title(strings.ToLower(words[i]))
			}
		}

		// Reconstruct the line
		newBefore := strings.Join(words, " ") + " "
		line = newBefore + line[idx+len(match):]
		return ""
	})

	// Handle single (up), (low), (cap)
	reSingle := regexp.MustCompile(`(\w+)\s*\((up|low|cap)\)`)
	line = reSingle.ReplaceAllStringFunc(line, func(match string) string {
		re := regexp.MustCompile(`(\w+)\s*\((up|low|cap)\)`)
		matches := re.FindStringSubmatch(match)
		if len(matches) != 3 {
			return match
		}
		word, op := matches[1], matches[2]
		switch op {
		case "up":
			return strings.ToUpper(word)
		case "low":
			return strings.ToLower(word)
		case "cap":
			return strings.Title(strings.ToLower(word))
		}
		return match
	})

	return line, nil
}

// handlePunctuation adjusts spacing around punctuation.
func handlePunctuation(line string) string {
	// Handle grouped punctuation (e.g., ..., !?)
	reGroup := regexp.MustCompile(`(\w+)\s*([.!?]{2,})`)
	line = reGroup.ReplaceAllString(line, "$1$2")

	// Handle single punctuation
	reSingle := regexp.MustCompile(`(\w+)\s*([.,!?:;])\s*`)
	line = reSingle.ReplaceAllString(line, "$1$2 ")

	// Ensure space after punctuation if followed by a word
	reSpace := regexp.MustCompile(`([.,!?:;])(\w)`)
	line = reSpace.ReplaceAllString(line, "$1 $2")

	return line
}

// handleArticleConversion converts 'a' to 'an' before vowels or 'h'.
func handleArticleConversion(line string) string {
	words := strings.Fields(line)
	if len(words) < 2 {
		return line
	}

	var result []string
	for i, word := range words {
		if (strings.ToLower(word) == "a" || strings.ToLower(word) == "A") && i+1 < len(words) {
			nextWord := strings.ToLower(words[i+1])
			if strings.HasPrefix(nextWord, "a") || strings.HasPrefix(nextWord, "e") ||
				strings.HasPrefix(nextWord, "i") || strings.HasPrefix(nextWord, "o") ||
				strings.HasPrefix(nextWord, "u") || strings.HasPrefix(nextWord, "h") {
				if strings.ToLower(word) == "a" {
					result = append(result, "an")
				} else {
					result = append(result, "An")
				}
				continue
			}
		}
		result = append(result, word)
	}

	return strings.Join(result, " ")
}
