Go-Reloaded

Overview

go-reloaded is a text processing tool written in Go that performs various transformations on an input text file and writes the modified text to an output file. The tool supports hexadecimal and binary number conversions, case modifications (uppercase, lowercase, capitalized), punctuation spacing adjustments, quotation mark handling, and article corrections ("a" to "an" before vowels or 'h').

The project adheres to Go best practices, includes unit testing recommendations, and is designed for clarity and maintainability.

Objectives

The goal of this project is to create a command-line tool that:





Reads an input text file containing text with specific markers (e.g., (hex), (up), (low)).



Applies transformations based on these markers:





Converts hexadecimal ((hex)) or binary ((bin)) numbers to decimal.



Changes word case: uppercase ((up)), lowercase ((low)), or capitalized ((cap)), optionally for multiple words (e.g., (up, 2)).



Adjusts punctuation spacing (e.g., word , → word,).



Handles quotation marks (e.g., ' word ' → 'word').



Converts "a" to "an" before words starting with a vowel or 'h'.



Writes the processed text to an output file.

Installation





Ensure you have Go installed (version 1.16 or later recommended).



Clone the repository:

git clone https://01.tomorrow-school.ai/git/niskakova/go-reloaded
cd go-reloaded



No external dependencies are required, as only standard Go packages are used.

Usage

Run the program with the following command:

go run . <input_file> <output_file>





<input_file>: Path to the input text file containing the text to process.



<output_file>: Path to the output file where the processed text will be written.

Examples





Case Modifications and Punctuation:

$ cat sample.txt
it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.
$ go run . sample.txt result.txt
$ cat result.txt
It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.



Number Conversions:

$ cat sample.txt
Simply add 42 (hex) and 10 (bin) and you will see the result is 68.
$ go run . sample.txt result.txt
$ cat result.txt
Simply add 66 and 2 and you will see the result is 68.



Article Correction:

$ cat sample.txt
There is no greater agony than bearing a untold story inside you.
$ go run . sample.txt result.txt
$ cat result.txt
There is no greater agony than bearing an untold story inside you.



Punctuation and Quotation Marks:

$ cat sample.txt
Punctuation tests are ... kinda boring ,what do you think ? I said: ' awesome '
$ go run . sample.txt result.txt
$ cat result.txt
Punctuation tests are... kinda boring, what do you think? I said: 'awesome'

Features





Number Conversion:





(hex): Replaces the preceding word (hexadecimal) with its decimal equivalent (e.g., 42 (hex) → 66).



(bin): Replaces the preceding word (binary) with its decimal equivalent (e.g., 10 (bin) → 2).



Case Modification:





(up): Converts the preceding word to uppercase (e.g., go (up) → GO).



(low): Converts the preceding word to lowercase (e.g., SHOUTING (low) → shouting).



(cap): Capitalizes the preceding word (e.g., bridge (cap) → Bridge).



(up, n), (low, n), (cap, n): Applies the case change to the previous n words.



Punctuation:





Ensures single punctuation marks (,, ., !, ?, :, ;) are close to the previous word with a space after (e.g., word , → word,).



Preserves punctuation groups like ... or !? with no space before and a space after.



Quotation Marks:





Places quotation marks directly around the enclosed word(s) (e.g., ' awesome ' → 'awesome').



Article Correction:





Changes "a" to "an" before words starting with a vowel (a, e, i, o, u) or 'h' (e.g., a amazing → an amazing).

Testing

It is recommended to create unit tests for the core functions (e.g., processConversions, processCaseChanges, processPunctuation, processArticles, processQuotes). Place test files in the same directory with the suffix _test.go. Example:

package main

import (
	"testing"
)

func TestProcessConversions(t *testing.T) {
	input := []string{"42", "(hex)", "and", "10", "(bin)"}
	expected := []string{"66", "and", "2"}
	result := processConversions(input)
	for i, v := range expected {
		if result[i] != v {
			t.Errorf("Expected %v, got %v", expected, result)
		}
	}
}

Run tests with:

go test

Notes





The program assumes the input file is well-formed text.



Only standard Go packages are used, ensuring portability.



The code is designed to handle edge cases, such as missing spaces or invalid numbers, gracefully.



Auditors should verify functionality using provided and custom test cases, checking for correct transformations and proper spacing.

Repository

The project is hosted at: https://01.tomorrow-school.ai/git/niskakova/go-reloaded

License

This project is for educational purposes and follows the guidelines provided by the Tomorrow School.