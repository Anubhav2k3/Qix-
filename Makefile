.PHONY: build install clean run test help build-all

# Binary name
BINARY_NAME=qix
VERSION=1.0.0

# Build the binary
build:
	@echo "🔨 Building $(BINARY_NAME) v$(VERSION)..."
	@go build -ldflags="-s -w" -o $(BINARY_NAME) .
	@echo "✅ Build complete: ./$(BINARY_NAME)"
	@echo ""
	@echo "Try it out:"
	@echo "  ./$(BINARY_NAME) share README.md"

# Install to /usr/local/bin (requires sudo)
install: build
	@echo "📦 Installing $(BINARY_NAME) to /usr/local/bin..."
	@sudo mv $(BINARY_NAME) /usr/local/bin/
	@echo "✅ Installed successfully!"
	@echo ""
	@echo "You can now run from anywhere:"
	@echo "  qix share <file>"

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	@rm -f $(BINARY_NAME)
	@rm -f qix-*
	@echo "✅ Clean complete"

# Run example
run: build
	@echo "🚀 Running example..."
	@./$(BINARY_NAME) share README.md

# Run tests
test:
	@echo "🧪 Running tests..."
	@go test -v ./...

# Build for all platforms
build-all:
	@echo "🔨 Building $(BINARY_NAME) for all platforms..."
	@echo ""
	@echo "Building for Linux (amd64)..."
	@GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o $(BINARY_NAME)-linux-amd64 .
	@echo "✅ $(BINARY_NAME)-linux-amd64"
	@echo ""
	@echo "Building for macOS (amd64 - Intel)..."
	@GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o $(BINARY_NAME)-darwin-amd64 .
	@echo "✅ $(BINARY_NAME)-darwin-amd64"
	@echo ""
	@echo "Building for macOS (arm64 - Apple Silicon)..."
	@GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o $(BINARY_NAME)-darwin-arm64 .
	@echo "✅ $(BINARY_NAME)-darwin-arm64"
	@echo ""
	@echo "Building for Windows (amd64)..."
	@GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o $(BINARY_NAME)-windows-amd64.exe .
	@echo "✅ $(BINARY_NAME)-windows-amd64.exe"
	@echo ""
	@echo "🎉 All builds complete!"
	@ls -lh qix-*

# Format code
fmt:
	@echo "🎨 Formatting code..."
	@go fmt ./...
	@echo "✅ Format complete"

# Lint code
lint:
	@echo "🔍 Linting code..."
	@golangci-lint run ./...
	@echo "✅ Lint complete"

# Show help
help:
	@echo "╔════════════════════════════════════════════════════════════╗"
	@echo "║                    Qix - Makefile Help                     ║"
	@echo "╚════════════════════════════════════════════════════════════╝"
	@echo ""
	@echo "Available commands:"
	@echo ""
	@echo "  make build       - Build the binary for current platform"
	@echo "  make install     - Build and install to /usr/local/bin"
	@echo "  make clean       - Remove build artifacts"
	@echo "  make run         - Build and run with example file"
	@echo "  make test        - Run tests"
	@echo "  make build-all   - Build for all platforms"
	@echo "  make fmt         - Format code"
	@echo "  make lint        - Lint code (requires golangci-lint)"
	@echo "  make help        - Show this help message"
	@echo ""
	@echo "After installation:"
	@echo "  qix share <file-path>"
	@echo "  qix share <file-path> -port 9000"
	@echo "  qix version"
	@echo "  qix help"
	@echo ""

# Default target
.DEFAULT_GOAL := help
