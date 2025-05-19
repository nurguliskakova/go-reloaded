package transform

import (
	"go-reloaded/internal/util"
)

// CorrectArticles converts "a" to "an" before vowels or 'h'.
func CorrectArticles(text string) string {
	return util.AnReplaceACap.ReplaceAllString(text, "$1an$3$4")
}
