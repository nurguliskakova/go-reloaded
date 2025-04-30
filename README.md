Go-Reloaded
A simple text processing tool written in Go that performs various transformations on text files, such as converting numbers, adjusting case, formatting punctuation, and correcting articles.
Project Overview
This project implements a command-line tool that takes an input text file, applies specified transformations, and writes the result to an output file. It is designed for the go-reloaded project, adhering to Go best practices and readability standards.
Features

Convert hexadecimal ((hex)) and binary ((bin)) numbers to decimal.
Transform text case: uppercase ((up)), lowercase ((low)), or capitalize ((cap)), with optional word count.
Format punctuation (e.g., ., ,, !) with proper spacing.
Handle grouped punctuation (e.g., ..., !?).
Adjust quote spacing (e.g., ' awesome ' → 'awesome').
Correct articles (a to an before vowels or h).

Prerequisites

Go 1.21 or higher

Installation

Clone the repository:git clone
cd go-reloaded


Ensure Go is installed:go version



Usage
Run the program with input and output file paths:
go run . sample.txt result.txt

Example
Input (sample.txt):
it (cap) was the best of times, it was the worst of times (up) ,
Simply add 42 (hex) and 10 (bin) and you will see the result is 68.
Punctuation tests are ... kinda boring ,what do you think ?
There is no greater agony than bearing a untold story inside you.

Command:
go run . sample.txt result.txt

Output (result.txt):
It was the best of times, it was the worst of TIMES,
Simply add 66 and 2 and you will see the result is 68.
Punctuation tests are... kinda boring, what do you think?
There is no greater agony than bearing an untold story inside you.

Testing
Run unit tests to verify functionality:
go test -v

The project includes comprehensive unit tests in processor_test.go, covering all transformations and edge cases.
Project Structure

main.go: Entry point and file handling.
processor.go: Text processing logic.
processor_test.go: Unit tests.
sample.txt: Sample input file.
go.mod: Go module definition.
LICENSE: Project license.
.gitignore: Git ignore patterns.

Contributing

Fork the repository.
Create a feature branch (git checkout -b feature-name).
Commit changes (git commit -m "Add feature").
Push to the branch (git push origin feature-name).
Create a pull request.

Please follow the existing code style and include tests for new features.
License
This project is licensed under the MIT License. See the LICENSE file for details.
