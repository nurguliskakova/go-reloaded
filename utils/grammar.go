package utils

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

func AllGrammar(text string) string {
	text = Quotes(text)
	text = Punctuations(text)
	text = Spaces(text)
	text = Articles(text)
	return strings.TrimSpace(text)
}

func Spaces(text string) string {
	reSpace := regexp.MustCompile(`[ ]{2,}`)
	text = reSpace.ReplaceAllString(text, " ")
	return text
}

func Punctuations(text string) string {
	reSpaceBeforePunc := regexp.MustCompile(`[ ]*([.,!?:;])`)
	text = strings.TrimSpace(text)
	text = reSpaceBeforePunc.ReplaceAllString(text, "$1")

	reSpaceAfterPunc := regexp.MustCompile(`([.,!?:;])([A-Za-z])`)
	text = reSpaceAfterPunc.ReplaceAllString(text, "$1 $2")

	return text
}

func Quotes(text string) string {
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		apandpunc := true
		for _, ch := range line {
			if ch != '\'' && !strings.ContainsRune(".,!?:;", ch) {
				apandpunc = false
				break
			}
		}

		if apandpunc && len(line) > 0 {
			var processed []rune
			count := 0
			for j := 0; j < len(line); j++ {
				if line[j] == '\'' {
					count++
					processed = append(processed, '\'')
					if count == 2 {
						if j+1 < len(line) && line[j+1] == '\'' {
							processed = append(processed, ' ')
						}
						count = 0
					}
				} else {
					count = 0
					processed = append(processed, rune(line[j]))
				}
			}
			line = string(processed)
			line = regexp.MustCompile(`\s+([.,!?:;])`).ReplaceAllString(line, "$1")
			line = regexp.MustCompile(`([.,!?:;])([^.,!?:;'\\s])`).ReplaceAllString(line, "$1 $2")
			lines[i] = line
			continue
		}

		change := fmt.Sprintf("__APOSTROPHE_%d_", time.Now().UnixNano())
		line = regexp.MustCompile(`\b(\w+)'(\w+)\b`).ReplaceAllStringFunc(line, func(match string) string {
			return strings.ReplaceAll(match, "'", change)
		})

		var newline strings.Builder
		count := 0
		for j := 0; j < len(line); j++ {
			if line[j] == '\'' {
				count++
				newline.WriteByte('\'')
				if count == 2 {
					if j+1 < len(line) && line[j+1] == '\'' {
						newline.WriteByte(' ')
					}
					count = 0
				}
			} else {
				count = 0
				newline.WriteByte(line[j])
			}
		}
		line = newline.String()

		// Новая логика обработки кавычек
		reQuotes := regexp.MustCompile(`'\s*([^']+?)\s*'`)
		countRepl := 0
		line = reQuotes.ReplaceAllStringFunc(line, func(match string) string {
			countRepl++
			submatches := reQuotes.FindStringSubmatch(match)
			content := ""
			if len(submatches) == 2 {
				content = submatches[1]
			} else {
				content = match
			}
			return "'" + content + "'"
		})

		line = strings.ReplaceAll(line, change, "'")
		lines[i] = line
	}

	return strings.Join(lines, "\n")
}

func Articles(text string) string {
	re := regexp.MustCompile(`\b([aA])[ ](['"()]?[aeiouhAEIOUH]\w+)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		if len(parts) < 3 {
			return match
		}
		aWord := parts[1]
		Word := parts[2]

		firstRune := []rune(Word)[0]
		if string(firstRune) == "\"" || string(firstRune) == "'" {
			if len(Word) > 1 {
				firstRune = []rune(Word)[1]
			}
		} else if string(firstRune) == "("  {
			if len(Word) > 1 {
				firstRune = []rune(Word)[1]
			}
		}

		if isVowel(firstRune) {
			if aWord == "A" {
				return "An " + Word
			}
			return "an " + Word
		}

		return match
	})
}
