#!/bin/bash

# Initialization script for Unix-like systems

set -e

echo "Initializing CarSpider..."

# Initialize Go module
go mod init github.com/wtlhs/CarSpider 2>/dev/null || echo "Module already initialized"

# Download dependencies
echo "Downloading dependencies..."
go get golang.org/x/net/html
go mod tidy

echo ""
echo "Initialization complete!"
echo ""
echo "To build:"
echo "  make build"
echo "  OR"
echo "  go build -o bin/carspider ./cmd/carspider"
echo ""
echo "To run:"
echo "  ./bin/carspider"
