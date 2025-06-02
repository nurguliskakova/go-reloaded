# Text Processing Tool

A Go-based text processing tool that performs various text transformations on input text files. The program reads text from an input file, applies a series of transformations, and writes the result to an output file.

## Requirements

- Go 1.22 or later
- Text files (.txt) for input and output

## Installation

1. Clone the repository
2. Navigate to the project directory
3. No additional dependencies required

## Usage

Run the program with input and output file names as arguments:

```bash
go run . input.txt output.txt
```

### Important Notes:
- Both input and output files must have `.txt` extension
- Input and output files must be different
- The program will create the output file if it doesn't exist
- If the output file exists, it will be overwritten

## Features

### 1. Number Conversions
- Hexadecimal to decimal: `42 (hex)` → `66`
- Binary to decimal: `10 (bin)` → `2`

### 2. Case Transformations
- Uppercase: `hello (up)` → `HELLO`
- Lowercase: `HELLO (low)` → `hello`
- Capitalize: `hello (cap)` → `Hello`
- Multi-word transformations: `this is test (up, 2)` → `this IS TEST`

### 3. Grammar and Punctuation
- Proper spacing around punctuation: `Hello , world` → `Hello, world`
- Ellipsis formatting: `Test ... yes` → `Test... yes`
- Article correction: `a elephant` → `an elephant`
- Quote handling: `' awesome '` → `'awesome'`

### 4. Advanced Features
- Nested transformations inside quotes: `'Transform inside (up)'` → `'Transform INSIDE'`
- Case-insensitive tags: `(HeX)`, `(UP)`, `(LoW)` all work
- Multiple passes to ensure all transformations are applied

## Project Structure

```
.
├── main.go              # Entry point, handles file I/O
├── utils/
│   ├── pipeline.go      # Main text processing pipeline
│   ├── case.go          # Case transformation logic
│   ├── decim.go         # Number conversion logic
│   ├── grammar.go       # Grammar and punctuation rules
│   └── functions.go     # Helper functions
├── go.mod              # Go module definition
└── README.md           # Project documentation
```

## Examples

### Input (input.txt):
```
it (cap) was the best of times, it was the worst of times (up) ,
Simply add 42 (hex) and 10 (bin) and you will see the result is 68.
Punctuation tests are ... kinda boring ,what do you think ?
There it was. A amazing rock!
```

### Output (output.txt):
```
It was the best of times, it was the worst of TIMES,
Simply add 66 and 2 and you will see the result is 68.
Punctuation tests are... kinda boring, what do you think?
There it was. An amazing rock!
```

## Error Handling

The program includes robust error handling for:
- Missing command line arguments
- Invalid file extensions
- File read/write errors
- Invalid number formats
- Malformed transformation tags

## Contributing

Feel free to submit issues and enhancement requests!



