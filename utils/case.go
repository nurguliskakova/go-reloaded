package utils

import (
	"regexp"
	"strconv"
	"strings"
)

func Case(text string) string {
	// Разбиваем текст на строки для сохранения переносов
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		// Регулярка: захватывает только последнее слово или группу слов перед конструкцией
		re := regexp.MustCompile(`(?i)(\b(?:\w+[\s,.'-]*)+)\(\s*(up|low|cap)\s*(?:,\s*(-?\d+)\s*)?\)`)

		for {
			changed := false
			line = re.ReplaceAllStringFunc(line, func(match string) string {
				parts := re.FindStringSubmatch(match)
				if len(parts) < 4 {
					return match
				}

				prefix := parts[1]
				cmd := strings.ToLower(parts[2])
				numStr := parts[3]

				words := strings.Fields(prefix)
				if len(words) == 0 {
					return match
				}

				// Apply the transformation
				if numStr == "" {
					// Single word transformation
					last := len(words) - 1
					switch cmd {
					case "up":
						words[last] = strings.ToUpper(words[last])
					case "low":
						words[last] = strings.ToLower(words[last])
					case "cap":
						words[last] = strings.Title(strings.ToLower(words[last]))
					}
				} else {
					// Multiple words transformation
					n, err := strconv.Atoi(numStr)
					if err != nil {
						n = len(words)
					}
					if n <= 0 {
						n = len(words)
					}
					if n > len(words) {
						n = len(words)
					}
					start := len(words) - n
					if start < 0 {
						start = 0
					}
					for i := start; i < len(words); i++ {
						switch cmd {
						case "up":
							words[i] = strings.ToUpper(words[i])
						case "low":
							words[i] = strings.ToLower(words[i])
						case "cap":
							words[i] = strings.Title(strings.ToLower(words[i]))
						}
					}
				}

				changed = true

				// Найти остаток текста после конструкции (up, N)
				endIdx := strings.LastIndex(match, ")") + 1
				remaining := ""
				if endIdx < len(match) {
					remaining = match[endIdx:]
				}

				// Если после конструкции сразу идет буква/цифра (без пробела), добавить пробел
				if len(remaining) > 0 && !strings.HasPrefix(remaining, " ") && ((remaining[0] >= 'A' && remaining[0] <= 'Z') || (remaining[0] >= 'a' && remaining[0] <= 'z') || (remaining[0] >= '0' && remaining[0] <= '9')) {
					remaining = " " + remaining
				}

				return strings.Join(words, " ") + remaining
			})

			if !changed {
				break
			}
		}
		lines[i] = line
	}

	return strings.Join(lines, "\n")
}
