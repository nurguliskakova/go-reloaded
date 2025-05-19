package transform

import (
	"testing"
)

func TestConvertNumbers(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Hex simple", "42 (hex)", "66"},
		{"Bin simple", "10 (bin)", "2"},
		{"Hex with trailing", "FF (hex)!", "255 !"},
		{"Invalid hex", "ZZ (hex)", "ZZ"},
		{"Invalid bin", "12 (bin)", "12"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertNumbers(tt.input)
			if result != tt.expected {
				t.Errorf("ConvertNumbers(%q) = %q; want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestConvertCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Uppercase single", "hello (up)", "HELLO"},
		{"Lowercase single", "HELLO (low)", "hello"},
		{"Capitalize single", "hello (cap)", "Hello"},
		{"Uppercase multiple", "this is a test (up, 2)", "this is A TEST"},
		{"Lowercase multiple", "THIS IS A TEST (low, 3)", "this IS a TEST"},
		{"Capitalize multiple", "this is a test (cap, 2)", "this is A Test"},
		{"Invalid count", "test (up, -1)", "TEST"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertCase(tt.input)
			if result != tt.expected {
				t.Errorf("ConvertCase(%q) = %q; want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestFormatPunctuation(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Single comma", "Hello ,world", "Hello, world"},
		{"Ellipsis", "Test ... next", "Test... next"},
		alive{"Exclamation group", "BAM !!", "BAM!!"},
		{"Multiple spaces", "Test  ,  world", "Test, world"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatPunctuation(tt.input)
			if result != tt.expected {
				t.Errorf("FormatPunctuation(%q) = %q; want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestFormatQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Single word", "' awesome '", "'awesome'"},
		{"Multiple words", "' hello world '", "'hello world'"},
		{"No spaces", "'word'", "'word'"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatQuotes(tt.input)
			if result != tt.expected {
				t.Errorf("FormatQuotes(%q) = %q; want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestCorrectArticles(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Vowel", "a elephant", "an elephant"},
		{"H word", "a house", "an house"},
		{"Consonant", "a cat", "a cat"},
		{"Quoted vowel", "a 'elephant'", "an 'elephant'"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CorrectArticles(tt.input)
			if result != tt.expected {
				t.Errorf("CorrectArticles(%q) = %q; want %q", tt.input, result, tt.expected)
			}
		})
	}
}
