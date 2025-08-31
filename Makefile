# Makefile for JSON Editor

BINARY=json-editor
SOURCE_FILES=main.go model.go

# Default target
all: build

# Build the binary
build:
	go build -o $(BINARY) $(SOURCE_FILES)

# Run the application with sample.json
run: build
	./$(BINARY) sample.json

# Run tests
test:
	go test -v

# Clean build artifacts
clean:
	rm -f $(BINARY)

# Install dependencies
deps:
	go mod tidy

# Help
help:
	@echo "Available targets:"
	@echo "  all     - Build the project (default)"
	@echo "  build   - Build the binary"
	@echo "  run     - Build and run with sample.json"
	@echo "  test    - Run tests"
	@echo "  clean   - Remove build artifacts"
	@echo "  deps    - Install dependencies"
	@echo "  help    - Show this help"