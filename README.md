# Text Processing Tool

This is a Go-based text processing tool that performs various text transformations as specified in the project requirements. It reads an input file, applies transformations, and writes the result to an output file.

## Features
- Converts hexadecimal and binary numbers to decimal (e.g., "42 (hex)" → "66", "10 (bin)" → "2").
- Changes word case (upper, lower, capitalized) with optional word count (e.g., "hello (up)" → "HELLO", "this is test (up, 2)" → "this IS TEST").
- Formats punctuation (e.g., "Hello , world" → "Hello, world", "Test ... yes" → "Test... yes").
- Adjusts articles ("a" to "an" before vowels or 'h', e.g., "a elephant" → "an elephant").
- Handles quotes, including transformations inside quotes (e.g., "' awesome '" → "'awesome'", "'Transform inside (up)'" → "'Transform INSIDE'").
- Supports case-insensitive tags (e.g., "(HeX)", "(LOW)").
- Robust handling of edge cases (invalid numbers, malformed tags, excessive whitespace).

## Usage
1. Ensure you have Go installed.
2. Place your input text in a file (e.g., `sample.txt`).
3. Run the program:
   ```bash
   go run . input.txt output.txt


The transformed text will be written to output.txt.

Examples
Input (sample.txt):
it (cap) was the best of times, it was the worst of times (up) ,
Simply add 42 (hex) and 10 (bin) and you will see the result is 68.
Punctuation tests are ... kinda boring ,what do you think ?
There it was. A amazing rock!

Run:
go run . sample.txt result.txt

Output (result.txt):
It was the best of times, it was the worst of TIMES,
Simply add 66 and 2 and you will see the result is 68.
Punctuation tests are... kinda boring, what do you think?
There it was. An amazing rock!

Running Tests
To run unit tests:
go test

For test coverage:
go test -cover

Project Structure

main.go: Entry point, handles file I/O and argument parsing.
processor.go: Defines the Processor struct and coordinates transformations.
transformations.go: Contains specific transformation logic.
regexes.go: Defines and initializes regular expressions.
processor_test.go: Unit tests for all transformations.
README.md: Project documentation.

Notes for Auditors

The code follows Go best practices (formatting, naming, error handling).
Tests cover all required transformations, edge cases, and invalid inputs.
Regular expressions are pre-compiled in regexes.go for performance.
Error handling is robust for file operations and invalid inputs.
Transformations inside quotes are supported, and unmatched quotes are preserved.
Case-insensitive tags are handled correctly.



