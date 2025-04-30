# Makefile for go-reloaded project

# Variables
BINARY_NAME=go-reloaded
TEST_FILES=test_*.txt
OUTPUT_FILES=result.txt

# Default target
all: build

# Build the program
build:
	go build -o $(BINARY_NAME)

# Run the program with sample input
run: build
	./$(BINARY_NAME) sample.txt result.txt

# Run tests
test:
	go test -v ./...

# Clean up generated files
clean:
	rm -f $(BINARY_NAME) $(TEST_FILES) $(OUTPUT_FILES)

# Format code
fmt:
	go fmt ./...

# Run go vet for static analysis
vet:
	go vet ./...

# Phony targets
.PHONY: all build run test clean fmt vet
