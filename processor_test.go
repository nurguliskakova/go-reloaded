package main

import (
	"testing"
)

func TestProcessor_Process(t *testing.T) {
	processor := NewProcessor()
	tests := []struct {
		input    string
		expected string
	}{
		{"echo hello world", "echo hello world"},
		{"I should stop SHOUTING (low)", "I should stop shouting"},
		{
			"it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.",
			"It was the best of times, it填写 was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.",
		},
		{"Simply add 42 (hex) and 10 (bin) and you will see the result is 68.", "Simply add 66 and 2 and you will see the result is 68."},
		{"There is no greater agony than bearing a untold story inside you.", "There is no greater agony than bearing an untold story inside you."},
		{"Punctuation tests are ... kinda boring ,what do you think ?", "Punctuation tests are... kinda boring, what do you think?"},
		{"1E (hex) files were added", "30 files were added"},
		{"It has been 10 (bin) years", "It has been 2 years"},
		{"Ready, set, go (up) !", "Ready, set, GO!"},
		{"I should stop SHOUTING (low)", "I should stop shouting"},
		{"Welcome to the Brooklyn bridge (cap)", "Welcome to the Brooklyn Bridge"},
		{"This is so exciting . (up, 2)", "This is SO EXCITING."},
		{"I was sitting over there ,and then BAMM ! ! ", "I was sitting over there, and then BAMM!!"},
		{"I was thinking . . . You were right", "I was thinking... You were right"},
		{"I am exactly how they describe me: ' awesome '", "I am exactly how they describe me: 'awesome'"},
		{"As Elton John said: ' I am the most well-known homosexual in the world '", "As Elton John said: 'I am the most well-known homosexual in the world'"},
		{"There it was. A amazing rock!", "There it was. An amazing rock!"},
		{
			"If I make you BREAKFAST IN BED (low, 3) just say thank you instead of: how (cap) did you get in my house (up, 2) ?",
			"If I make you breakfast in bed just say thank you instead of: How did you get in MY HOUSE?",
		},
		{"I have to pack 101 (bin) outfits. Packed 1a (hex) just to be sure", "I have to pack 5 outfits. Packed 26 just to be sure"},
		{
			"Don not be sad ,because sad backwards is das . And das not good",
			"Don not be sad, because sad backwards is das. And das not good",
		},
		{
			"harold wilson (cap, 2) : ' I am a optimist ,but a optimist who carries a raincoat . '",
			"Harold Wilson: 'I am an optimist, but an optimist who carries a raincoat.'",
		},
		{"a apple", "an apple"},
		{"A APPLE", "An APPLE"},
		{"A Apple", "An Apple"},
		{"A a apple", "An an apple"},
		{"a A apple", "an An apple"},
		{"a hour", "an hour"},
		{"a a a a a", "an an an an a"},
		{"A A A A A", "An An An An A"},
		{"a or b", "an or b"},
		{"a and the", "an and the"},
		{"I am a optimist, but a optimist", "I am an optimist, but an optimist"},
		{"Good morning, mr harold wilson (cap, 3)", "Good morning, Mr Harold Wilson"},
		{"one(low)two(cap)three(up)", "one Two THREE"},
		{"one (up) two (up) three (cap, 3)", "One Two Three"},
		{"Abc (L(low)O(low)W(low))", "Abc (l o w)"},
		{"hello (up) world (cap)", "HELLO World"},
		{"done             (          up     , 1     )", "DONE"},
		{"one two (cap, a (hex) (bin))", "One Two"},
		{"me (up, 10(bin))", "ME"},
		{"WORD (LOW(low))", "word"},
		{"it (cap) was a 'amazing' (cap) experience   ?!", "It was an 'Amazing' experience?!"},
		{"a 'amazing'", "an 'amazing'"},
		{"a (up) alem (up ,2)", "An ALEM"},
		{"A (low) ALEM (low)", "an alem"},
		{"a alem (up,2)", "AN ALEM"},
		{"A ALEM (low, 2)", "an alem"},
		{"Hello:world.How:are you?", "Hello: world. How: are you?"},
		{"Elton       John", "Elton John"},
		{" wanna      chose", "wanna chose"},
		{
			"word!     !!!!!!!!!!!  ........   ,,,,,,,,,  ??????????     :::::::::;;;;;;;;;;;;;       :",
			"word!!!!!!!!!!!!........,,,,,,,,,??????????:::::::::;;;;;;;;;;;;;:",
		},
		{"18284829229392927abcd17283930 (hex)", "7839508634210545570538414416607536"},
		{"a (hex) (bin)", "2"},
		{"z (hex)", "z"},
		{"AG (hex)", "AG"},
		{"12 (bin)", "12"},
		{"a (hex)", "10"},
		{"AB (Hex)(low)", "171"},
		{"ab (up)(HeX)(low)", "171"},
		{"010101101001000 (bin)", "11080"},
		{"11080 (bin)", "11080"},
		{"7D (hex    )        (hex)     (hex)", "125"},
		{"hi 'hi' hi", "hi 'hi' hi"},
		{"hi' hi' hi", "hi 'hi' hi"},
		{"hi'hi' hi", "hi 'hi' hi"},
		{"hi 'hi ' hi", "hi 'hi' hi"},
		{"hi ' hi ' hi", "hi 'hi' hi"},
		{"hi 'hi", "hi 'hi"},
		{"  ' hi '   hi'", "'hi' hi'"},
		{"one'two' three'", "one 'two' three'"},
		{"one'two' three '    ''four'", "one 'two' three '' 'four'"},
		{"we ' ll i ' m", "we 'll i' m"},
		{
			"'one''two''''four''five''''seven''eight''''ten'",
			"'one' 'two' '' 'four' 'five' '' 'seven' 'eight' '' 'ten'",
		},
		{"' awesome '", "'awesome'"},
		{"'Transform inside (up)'", "'Transform INSIDE'"},
		{"ONE, TWO, THREE... (low, 9999999999999999999)", "one, two, three..."},
	}

	for _, test := range tests {
		result := processor.Process(test.input)
		if result != test.expected {
			t.Errorf("Input: %q\nExpected: %q\nGot: %q", test.input, test.expected, result)
		}
	}
}

func TestProcessor_ConvertNumbers(t *testing.T) {
	processor := NewProcessor()
	tests := []struct {
		input    string
		expected string
	}{
		{"42 (hex)", "66"},
		{"10 (bin)", "2"},
		{"FF (hex)", "255"},
		{"1010 (bin)", "10"},
		{"ZZ (hex)", "ZZ (hex)"},
		{"12 (bin)", "12 (bin)"},
		{"a (hex)", "10"},
		{"18284829229392927abcd17283930 (hex)", "7839508634210545570538414416607536"},
	}

	for _, test := range tests {
		result := processor.convertNumbers(test.input)
		if result != test.expected {
			t.Errorf("Input: %q\nExpected: %q\nGot: %q", test.input, test.expected, result)
		}
	}
}

func TestProcessor_ConvertCases(t *testing.T) {
	processor := NewProcessor()
	tests := []struct {
		input    string
		expected string
	}{
		{"hello (up)", "HELLO"},
		{"HELLO (low)", "hello"},
		{"hello (cap)", "Hello"},
		{"this is test (up, 2)", "this IS TEST"},
		{"test (up, 0)", "test"},
		{"test (up, invalid)", "test (up, invalid)"},
		{"done             (          up     , 1     )", "DONE"},
	}

	for _, test := range tests {
		result := processor.convertCases(test.input)
		if result != test.expected {
			t.Errorf("Input: %q\nExpected: %q\nGot: %q", test.input, test.expected, result)
		}
	}
}

func TestProcessor_FormatPunctuation(t *testing.T) {
	processor := NewProcessor()
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello , world", "Hello, world"},
		{"Test ... yes", "Test... yes"},
		{"Hello:world", "Hello: world"},
		{"word!     !!!!!!!!!!!", "word!!!!!!!!!!!!"},
	}

	for _, test := range tests {
		result := processor.formatPunctuation(test.input)
		if result != test.expected {
			t.Errorf("Input: %q\nExpected: %q\nGot: %q", test.input, test.expected, result)
		}
	}
}

func TestProcessor_AdjustArticles(t *testing.T) {
	processor := NewProcessor()
	tests := []struct {
		input    string
		expected string
	}{
		{"a elephant", "an elephant"},
		{"a house", "an house"},
		{"a cat", "a cat"},
		{"a 'elephant'", "an 'elephant'"},
		{"a", "a"},
		{"a or b", "an or b"},
	}


	for _, test := range tests {
		result := processor.adjustArticles(test.input)
		if result != test.expected {
			t.Errorf("Input: %q\nExpected: %q\nGot: %q", test.input, test.expected, result)
		}
	}
}
```