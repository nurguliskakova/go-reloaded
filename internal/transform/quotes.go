package transform

import (
	"go-reloaded/internal/util"
)

// FormatQuotes removes spaces around single-quoted content.
func FormatQuotes(text string) string {
	return util.SingleQuotes.ReplaceAllString(text, "'$1'")
}
