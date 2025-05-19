package processor

import (
	"testing"
)

func TestProcessText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Hex and Bin conversion",
			input:    "Add 42 (hex) and 10 (bin) to get 68.",
			expected: "Add 66 and 2 to get 68.",
		},
		{
			name:     "Case transformations",
			input:    "go (up) stop (low) bridge (cap)",
			expected: "GO stop Bridge",
		},
		{
			name:     "Multi-word case transformation",
			input:    "This is awesome (up, 2)",
			expected: "This IS AWESOME",
		},
		{
			name:     "Punctuation spacing",
			input:    "Hello ,world ! How are you ?",
			expected: "Hello, world! How are you?",
		},
		{
			name:     "Grouped punctuation",
			input:    "Thinking ... Done !?",
			expected: "Thinking... Done!?",
		},
		{
			name:     "Quotes",
			input:    "He said: ' awesome '",
			expected: "He said: 'awesome'",
		},
		{
			name:     "Article conversion",
			input:    "A apple and a house",
			expected: "An apple and an house",
		},
		{
			name:     "Complex example",
			input:    "it (cap) was 1E (hex) times, IT (low) , fool (cap, 2) !",
			expected: "It was 30 times, it, Fool !",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ProcessText(tt.input)
			if err != nil {
				t.Errorf("ProcessText() error: %v", err)
			}
			if result != tt.expected {
				t.Errorf("ProcessText() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestHandleQuotes(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"' awesome '", "'awesome'"},
		{"' hello world '", "'hello world'"},
		{"no quotes", "no quotes"},
	}

	for _, tt := range tests {
		result := handleQuotes(tt.input)
		if result != tt.expected {
			t.Errorf("handleQuotes(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestHandlePunctuation(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello , world", "Hello, world"},
		{"Thinking ... Done", "Thinking... Done"},
		{"What !? OK", "What!? OK"},
	}

	for _, tt := range tests {
		result := handlePunctuation(tt.input)
		if result != tt.expected {
			t.Errorf("handlePunctuation(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestHandleArticleConversion(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"A apple", "An apple"},
		{"A house", "An house"},
		{"A cat", "A cat"},
		{"a elephant", "an elephant"},
	}

	for _, tt := range tests {
		result := handleArticleConversion(tt.input)
		if result != tt.expected {
			t.Errorf("handleArticleConversion(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
