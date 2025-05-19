package transform

import (
	"fmt"
	"go-reloaded/internal/util"
	"strconv"
	"strings"
)

// ConvertNumbers transforms hexadecimal and binary numbers to decimal.
// It handles (hex) and (bin) tags, preserving trailing characters if present.
func ConvertNumbers(text string) string {
	// Handle (hex)
	text = util.HexRe.ReplaceAllStringFunc(text, func(match string) string {
		matches := util.HexRe.FindStringSubmatch(match)
		num, err := strconv.ParseInt(matches[1], 16, 64)
		if err != nil {
			return strings.Replace(match, "(hex)", "", 1)
		}
		if matches[2] != "" {
			return fmt.Sprintf("%d %s", num, matches[2])
		}
		return fmt.Sprintf("%d", num)
	})

	// Handle (bin)
	text = util.BinRe.ReplaceAllStringFunc(text, func(match string) string {
		matches := util.BinRe.FindStringSubmatch(match)
		num, err := strconv.ParseInt(matches[1], 2, 64)
		if err != nil {
			return strings.Replace(match, "(bin)", "", 1)
		}
		if matches[2] != "" {
			return fmt.Sprintf("%d %s", num, matches[2])
		}
		return fmt.Sprintf("%d", num)
	})

	return text
}
