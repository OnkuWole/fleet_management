.PHONY: help build run test clean install deps

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	@echo "Building application..."
	@go build -o bin/fleet-server cmd/server/main.go
	@echo "Build complete: bin/fleet-server"

run: ## Run the application
	@echo "Starting server..."
	@go run cmd/server/main.go

test: ## Run tests
	@echo "Running tests..."
	@go test ./tests/... -v

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test ./tests/... -cover -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

install: ## Install dependencies
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies installed"

deps: install ## Alias for install

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	@golangci-lint run ./... 2>/dev/null || echo "golangci-lint not installed. Install from: https://golangci-lint.run/usage/install/"

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Format complete"

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...
	@echo "Vet complete"

check: fmt vet test ## Run formatting, vetting, and tests

demo: ## Run API demo script (requires server to be running)
	@bash examples/api_demo.sh

docker-build: ## Build Docker image (future)
	@echo "Docker support coming soon..."

all: clean install build test ## Clean, install deps, build, and test

