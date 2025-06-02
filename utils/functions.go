package utils

import (
	"math/big"
	"strings"
	"unicode"
)

func ToDecimBin(str string) (string, bool) {
	n := new(big.Int)
	_, ok := n.SetString(str, 2)
	if !ok {
		return str, false
	}
	return n.String(), true
}

func ToDecimHex(str string) (string, bool) {
	n := new(big.Int)
	_, ok := n.SetString(str, 16)
	if !ok {
		return str, false
	}
	return n.String(), true
}

func isVowel(r rune) bool {
	r = unicode.ToLower(r)
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' || r == 'h'
}

func toUp(str string) string {
	return strings.ToUpper(str) + " "
}

func toLow(str string) string {
	return strings.ToLower(str) + " "
}

func cap(str string) string {
	if len(str) == 0 {
		return str
	}
	first := string(str[0])
	rest := ""
	if len(str) > 1 {
		rest = strings.ToLower(str[1:])
	}
	switch first {
	case "'", "\"", "(":
		if len(str) > 1 {
			return first + strings.ToUpper(string(str[1])) + rest[1:] + " "
		}
		return first
	default:
		return strings.ToUpper(first) + rest + " "
	}
}
