#!/bin/bash
# Build script for Story Sammler Go Application

set -e

echo "Building Story Sammler..."

# Build for current platform
go build -ldflags="-s -w" -o storysammler .

echo "Build complete! Binary: ./storysammler"
echo "Size: $(du -h storysammler | cut -f1)"

# Optional: Build for multiple platforms
if [ "$1" == "all" ]; then
    echo "Building for multiple platforms..."

    # Linux AMD64
    GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o storysammler-linux-amd64 .

    # Linux ARM64
    GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o storysammler-linux-arm64 .

    # MacOS AMD64
    GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o storysammler-darwin-amd64 .

    # MacOS ARM64 (Apple Silicon)
    GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o storysammler-darwin-arm64 .

    # Windows AMD64
    GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o storysammler-windows-amd64.exe .

    echo "All platform builds complete!"
    ls -lh storysammler-*
fi
