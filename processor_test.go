package main

import (
	"io/ioutil"
	"os"
	"regexp"
	"testing"
)

// TestProcessFile tests file processing with valid input
func TestProcessFile(t *testing.T) {
	inputContent := "Test 1E (hex) and go (up)!"
	expected := "Test 30 and GO!"
	inputFile := "test_input.txt"
	outputFile := "test_output.txt"

	err := ioutil.WriteFile(inputFile, []byte(inputContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test input file: %v", err)
	}
	defer os.Remove(inputFile)

	err = processFile(inputFile, outputFile)
	if err != nil {
		t.Errorf("processFile failed: %v", err)
	}

	result, err := ioutil.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	defer os.Remove(outputFile)

	if string(result) != expected {
		t.Errorf("processFile(%q) = %q, want %q", inputFile, result, expected)
	}
}

// TestConvertHex tests hexadecimal to decimal conversion
func TestConvertHex(t *testing.T) {
	input := "Add 42 (hex) to get result"
	expected := regexp.MustCompile(`Add 66 to get result`)
	result := processText(input)
	if !expected.MatchString(result) {
		t.Errorf(`processText("%s") = %q, want match for %#q`, input, result, expected)
	}
}

// TestConvertBin tests binary to decimal conversion
func TestConvertBin(t *testing.T) {
	input := "It has been 1010 (bin) years"
	expected := regexp.MustCompile(`It has been 10 years`)
	result := processText(input)
	if !expected.MatchString(result) {
		t.Errorf(`processText("%s") = %q, want match for %#q`, input, result, expected)
	}
}

// TestUpperCase tests uppercase conversion with number
func TestUpperCase(t *testing.T) {
	input := "This is fun (up, 2)"
	expected := regexp.MustCompile(`This IS FUN`)
	result := processText(input)
	if !expected.MatchString(result) {
		t.Errorf(`processText("%s") = %q, want match for %#q`, input, result, expected)
	}
}

// TestLowerCase tests lowercase conversion
func TestLowerCase(t *testing.T) {
	input := "SHOUTING is bad (low)"
	expected := regexp.MustCompile(`shouting is bad`)
	result := processText(input)
	if !expected.MatchString(result) {
		t.Errorf(`processText("%s") = %q, want match for %#q`, input, result, expected)
	}
}

// TestCapitalize tests capitalize conversion
func TestCapitalize(t *testing.T) {
	input := "brooklyn bridge (cap)"
	expected := regexp.MustCompile(`Brooklyn Bridge`)
	result := processText(input)
	if !expected.MatchString(result) {
		t.Errorf(`processText("%s") = %q, want match for %#q`, input, result, expected)
	}
}

// TestPunctuation tests punctuation spacing
func TestPunctuation(t *testing.T) {
	input := "Hello ,world !!"
	expected := regexp.MustCompile(`Hello, world!!`)
	result := processText(input)
	if !expected.MatchString(result) {
		t.Errorf(`processText("%s") = %q, want match for %#q`, input, result, expected)
	}
}

// TestQuotes tests quote placement
func TestQuotes(t *testing.T) {
	input := "He said ' awesome ' job"
	expected := regexp.MustCompile(`He said 'awesome' job`)
	result := processText(input)
	if !expected.MatchString(result) {
		t.Errorf(`processText("%s") = %q, want match for %#q`, input, result, expected)
	}
}

// TestArticles tests a/an conversion
func TestArticles(t *testing.T) {
	input := "A elephant and a house"
	expected := regexp.MustCompile(`An elephant and an house`)
	result := processText(input)
	if !expected.MatchString(result) {
		t.Errorf(`processText("%s") = %q, want match for %#q`, input, result, expected)
	}
}

// TestInvalidHex tests handling of invalid hex input
func TestInvalidHex(t *testing.T) {
	input := "Add ZZ (hex) to get result"
	expected := regexp.MustCompile(`Add ZZ to get result`)
	result := processText(input)
	if !expected.MatchString(result) {
		t.Errorf(`processText("%s") = %q, want match for %#q`, input, result, expected)
	}
}
