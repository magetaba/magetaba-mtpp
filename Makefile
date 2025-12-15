.PHONY: all build clean install test lint format help

# Build variables
BINARY_NAME=mtpp
BUILD_DIR=bin
INSTALL_DIR=/usr/local/bin
GO=go
GOFLAGS=-v
LDFLAGS=-ldflags="-s -w"

# Version info
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Full LDFLAGS with version info
FULL_LDFLAGS=-ldflags="-s -w -X github.com/magetaba/mtpp/internal/constants.Version=$(VERSION) -X github.com/magetaba/mtpp/internal/constants.BuildTime=$(BUILD_TIME) -X github.com/magetaba/mtpp/internal/constants.GitCommit=$(GIT_COMMIT)"

all: build

## build: Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) $(FULL_LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/mtpp

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@$(GO) clean

## install: Install the binary to system
install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_DIR)..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_DIR)/
	@sudo chmod +x $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "Installation complete! Run '$(BINARY_NAME)' to start."

## uninstall: Uninstall the binary from system
uninstall:
	@echo "Uninstalling $(BINARY_NAME)..."
	@sudo rm -f $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "Uninstallation complete!"

## test: Run tests
test:
	@echo "Running tests..."
	$(GO) test -v ./...

## lint: Run linter
lint:
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Install from https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run

## format: Format code
format:
	@echo "Formatting code..."
	$(GO) fmt ./...
	gofmt -s -w .

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy

## run: Build and run
run: build
	@$(BUILD_DIR)/$(BINARY_NAME)

## help: Show this help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^## //p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

.DEFAULT_GOAL := help

