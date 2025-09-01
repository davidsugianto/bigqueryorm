.PHONY: build test run-demo clean help

# Default target
all: build

# Build the library
build:
	@echo "Building BigQuery ORM library..."
	go build -o bin/bigqueryorm .

# Build the demo application
build-demo:
	@echo "Building demo application..."
	go build -o bin/demo cmd/demo/main.go

# Run the demo application
run-demo: build-demo
	@echo "Running demo application..."
	@echo "Make sure to set BIGQUERY_PROJECT_ID and BIGQUERY_DATASET_ID environment variables"
	./bin/demo

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod tidy
	go mod download

# Generate documentation
docs:
	@echo "Generating documentation..."
	godoc -http=:6060 &
	@echo "Documentation available at http://localhost:6060"
	@echo "Press Ctrl+C to stop"

# Show help
help:
	@echo "Available commands:"
	@echo "  build         - Build the library"
	@echo "  build-demo    - Build the demo application"
	@echo "  run-demo      - Run the demo application"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  fmt           - Format code"
	@echo "  lint          - Run linter"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Install dependencies"
	@echo "  docs          - Generate documentation"
	@echo "  help          - Show this help message"

