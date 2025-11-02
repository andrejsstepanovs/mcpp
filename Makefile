# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOLINT=golangci-lint
BINARY_NAME=mcpp
BINARY_UNIX=$(BINARY_NAME)_unix
TEST_SERVER_BINARY=test-server

# Build flags
BUILD_FLAGS=-v
TEST_FLAGS=-v -race -coverprofile=coverage.out
LINT_FLAGS=run --timeout=5m

.PHONY: all build clean test coverage lint fmt vet deps tidy help test-server

all: test build

## Build the binary
build:
	$(GOBUILD) $(BUILD_FLAGS) -o $(BINARY_NAME) ./...

## Build for Linux
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(BINARY_UNIX) ./...

## Build test server
test-server:
	cd tools && $(GOBUILD) -tags testserver -o $(TEST_SERVER_BINARY) .

## Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)
	rm -f tools/$(TEST_SERVER_BINARY)
	rm -f coverage.out

## Run tests
test:
	$(GOTEST) $(TEST_FLAGS) ./...

## Run tests without race detector (faster)
test-fast:
	$(GOTEST) -v ./...

## Run specific test
test-run:
	$(GOTEST) -v -run $(TEST) ./...

## Generate test coverage report
coverage: test
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

## Run linter
lint:
	$(GOLINT) $(LINT_FLAGS)

## Format code
fmt:
	$(GOCMD) fmt ./...

## Run go vet
vet:
	$(GOCMD) vet ./...

## Download dependencies
deps:
	$(GOGET) -d ./...

## Tidy dependencies
tidy:
	$(GOMOD) tidy

## Update dependencies
update:
	$(GOGET) -u ./...
	$(GOMOD) tidy

## Verify dependencies
verify:
	$(GOMOD) verify

## Run all checks (format, vet, lint, test)
check: fmt vet lint test

## Install development tools
install-tools:
	$(GOGET) github.com/golangci/golangci-lint/cmd/golangci-lint@latest

## Run benchmarks
bench:
	$(GOTEST) -bench=. -benchmem ./...

## Generate documentation
docs:
	$(GOCMD) doc -all ./...

## Show help
help:
	@echo ''
	@echo 'Usage:'
	@echo '  make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} { \
		if (/^[a-zA-Z_-]+:.*?##.*$$/) printf "  %-20s%s\n", $$1, $$2 \
	}' $(MAKEFILE_LIST)

# Default target
.DEFAULT_GOAL := help