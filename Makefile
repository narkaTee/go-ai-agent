.PHONY: build run clean test install cross-compile help

# Default target
all: build

# Build the binary
build:
	@echo "Building agent..."
	go build -ldflags="-s -w" -o agent .
	@echo "✓ Built agent binary"

# Run the agent in development mode
run: build
	@echo "Running agent..."
	go run .

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f agent agent-linux agent-macos agent.exe
	@echo "✓ Cleaned build artifacts"

# Install to GOPATH/bin
install:
	@echo "Installing..."
	go install .
	@echo "✓ Installed to $(shell go env GOPATH)/bin/agent"

# Cross-compile for multiple platforms
cross-compile:
	@echo "Cross-compiling..."
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o agent-linux .
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o agent-macos .
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o agent.exe .
	@echo "✓ Built binaries for Linux, macOS, and Windows"

# Show help
help:
	@echo "Available targets:"
	@echo "  make build          - Build the agent binary"
	@echo "  make run            - Run in development mode"
	@echo "  make test           - Run tests"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make install        - Install to GOPATH/bin"
	@echo "  make cross-compile  - Build for Linux, macOS, and Windows"
	@echo "  make help           - Show this help message"
