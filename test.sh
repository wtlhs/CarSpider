#!/bin/bash

echo "========================================"
echo "CarSpider Test - 2 Pages of Class 23"
echo "========================================"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "ERROR: Go is not installed or not in PATH"
    echo "Please install Go from https://golang.org/dl/"
    exit 1
fi

echo "Go version:"
go version
echo ""

# Initialize dependencies
echo "Step 1: Downloading dependencies..."
go mod download
go get golang.org/x/net/html
go mod tidy
echo ""

# Build test version
echo "Step 2: Building test version..."
go build -o bin/test ./cmd/test
if [ $? -ne 0 ]; then
    echo "Build failed!"
    exit 1
fi
echo "Build successful!"
echo ""

# Run test
echo "Step 3: Running test..."
echo ""
./bin/test
echo ""

echo "========================================"
echo "Test complete!"
echo "Check the 'test_output' directory for results"
echo "========================================"
