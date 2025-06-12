package utils

import (
	"strconv"
	"strings"
	"unicode"
)

func Case(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = processLine(line)
	}
	return strings.Join(lines, "\n")
}

func processLine(line string) string {
	var result strings.Builder
	var word strings.Builder
	inParen := false
	parenContent := ""
	for idx := 0; idx < len(line); idx++ {
		c := line[idx]
		if inParen {
			if c == ')' {
				// Обработка конструкции
				transformed, skip := applyCase(word.String(), parenContent)
				if skip {
					result.WriteString(word.String())
					result.WriteString("(")
					result.WriteString(parenContent)
					result.WriteByte(')')
				} else {
					result.WriteString(transformed)
				}
				word.Reset()
				inParen = false
				parenContent = ""
				// Добавляем пробел, если следующий символ буква/цифра/(
				if idx+1 < len(line) && (unicode.IsLetter(rune(line[idx+1])) || unicode.IsDigit(rune(line[idx+1])) || line[idx+1] == '(') {
					result.WriteByte(' ')
				}
				continue
			}
			parenContent += string(c)
			continue
		}
		if c == '(' && word.Len() > 0 {
			inParen = true
			continue
		}
		if unicode.IsSpace(rune(c)) || unicode.IsPunct(rune(c)) {
			if word.Len() > 0 {
				result.WriteString(word.String())
				word.Reset()
			}
			result.WriteByte(c)
			continue
		}
		word.WriteByte(c)
	}
	if word.Len() > 0 {
		result.WriteString(word.String())
	}
	return result.String()
}

func applyCase(before, paren string) (string, bool) {
	paren = strings.TrimSpace(paren)
	parenLow := strings.ToLower(paren)

	cmd := ""
	count := ""

	if strings.HasPrefix(parenLow, "up") {
		cmd = "up"
		count = strings.TrimSpace(paren[2:])
	} else if strings.HasPrefix(parenLow, "low") {
		cmd = "low"
		count = strings.TrimSpace(paren[3:])
	} else if strings.HasPrefix(parenLow, "cap") {
		cmd = "cap"
		count = strings.TrimSpace(paren[3:])
	} else {
		return before, true // не конструкция
	}

	words := strings.Fields(before)
	if len(words) == 0 {
		return before, true
	}

	n := 1
	if count != "" {
		count = strings.Trim(count, ", ")
		if count != "" {
			parsed, err := strconv.Atoi(count)
			if err == nil && parsed > 0 {
				n = parsed
			} else if err == nil && parsed <= 0 {
				n = len(words)
			}
		}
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
			words[i] = toUp(strings.TrimSpace(words[i]))
		case "low":
			words[i] = toLow(strings.TrimSpace(words[i]))
		case "cap":
			words[i] = cap(strings.TrimSpace(words[i]))
		}
	}

	// Убираем добавленный пробел из функций toUp, toLow, cap
	for i := range words {
		words[i] = strings.TrimSpace(words[i])
	}

	return strings.Join(words, " "), false
}
