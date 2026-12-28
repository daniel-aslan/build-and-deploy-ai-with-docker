#!/bin/bash

# Build verification script for IT Events Service

set -e

echo "=================================="
echo "IT Events Service - Build Verification"
echo "=================================="
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed"
    echo ""
    echo "Please install Go 1.22 or higher:"
    echo "  macOS: brew install go"
    echo "  Linux: See https://go.dev/dl/"
    echo ""
    exit 1
fi

echo "✓ Go is installed"
go version
echo ""

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.22"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo "⚠️  Warning: Go version should be >= 1.22 (current: $GO_VERSION)"
    echo ""
fi

# Download dependencies
echo "Downloading dependencies..."
go mod download
echo "✓ Dependencies downloaded"
echo ""

# Tidy dependencies
echo "Tidying dependencies..."
go mod tidy
echo "✓ Dependencies tidied"
echo ""

# Verify all packages compile
echo "Verifying compilation..."
go build ./...
echo "✓ All packages compile successfully"
echo ""

# Run tests
echo "Running tests..."
go test -v ./...
echo "✓ All tests passed"
echo ""

# Build binary
echo "Building binary..."
mkdir -p bin
go build -o bin/api cmd/api/main.go
echo "✓ Binary built: bin/api"
echo ""

echo "=================================="
echo "✅ Build verification complete!"
echo "=================================="
echo ""
echo "You can now run the application:"
echo "  ./bin/api"
echo ""
echo "Or run directly:"
echo "  go run cmd/api/main.go"
echo ""
