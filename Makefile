# Makefile for YouTube Project

.PHONY: help build test clean install run-poster run-bot run-distributor run-auth fmt lint

# Default target
help:
	@echo "YouTube Project - Available Commands:"
	@echo ""
	@echo "  make build          - Build all applications"
	@echo "  make test           - Run all tests"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make install        - Install all applications"
	@echo "  make fmt            - Format code"
	@echo "  make lint           - Run linter"
	@echo ""
	@echo "  make run-poster     - Run the comment poster"
	@echo "  make run-bot        - Run the Telegram bot"
	@echo "  make run-distributor- Run the video distributor"
	@echo "  make run-auth       - Run the auth helper"
	@echo ""
	@echo "Examples:"
	@echo "  make run-poster VIDEO_ID=dQw4w9WgXcQ"
	@echo "  make run-poster VIDEO_ID=T1p6BjA_mks CONVERSATION=my_comments.json"
	@echo "  make run-auth EMAIL=your@gmail.com"
	@echo "  make run-bot TELEGRAM_TOKEN=your_token"
	@echo "  make run-distributor"
	@echo "  make test"

# Build all applications
build:
	@echo "Building applications..."
	@go build -o bin/poster ./cmd/poster
	@go build -o bin/bot ./cmd/bot
	@go build -o bin/distributor ./cmd/distributor
	@go build -o bin/auth ./cmd/auth/youtube
	@echo "✅ Build complete. Binaries in ./bin/"

# Install applications to $GOPATH/bin
install:
	@echo "Installing applications..."
	@go install ./cmd/poster
	@go install ./cmd/bot
	@go install ./cmd/distributor
	@go install ./cmd/auth/youtube
	@echo "✅ Installed to $(GOPATH)/bin"

# Run tests
test:
	@echo "Running tests..."
	@go test -v -cover ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report: coverage.html"

# Format code
fmt:
	@echo "Formatting code..."
	@gofmt -s -w .
	@echo "✅ Code formatted"

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "✅ Cleaned"

# Run comment poster
run-poster:
	@if [ -z "$(VIDEO_ID)" ]; then \
		echo "❌ Error: VIDEO_ID not set"; \
		echo "Usage: make run-poster VIDEO_ID=dQw4w9WgXcQ"; \
		echo "  Or: make run-poster VIDEO_ID=dQw4w9WgXcQ CONVERSATION=my_file.json"; \
		exit 1; \
	fi
	@if [ -n "$(CONVERSATION)" ]; then \
		go run ./cmd/poster -conversation $(CONVERSATION) $(VIDEO_ID); \
	else \
		go run ./cmd/poster $(VIDEO_ID); \
	fi

# Run Telegram bot
run-bot:
	@if [ -z "$(TELEGRAM_TOKEN)" ]; then \
		if [ -z "$$TELEGRAM_BOT_TOKEN" ]; then \
			echo "❌ Error: TELEGRAM_TOKEN not set"; \
			echo "Usage: make run-bot TELEGRAM_TOKEN=your_token"; \
			echo "Or: export TELEGRAM_BOT_TOKEN=your_token && make run-bot"; \
			exit 1; \
		fi; \
	else \
		export TELEGRAM_BOT_TOKEN=$(TELEGRAM_TOKEN); \
	fi
	@go run ./cmd/bot

# Run video distributor
run-distributor:
	@go run ./cmd/distributor

# Run auth helper
run-auth:
	@if [ -z "$(EMAIL)" ]; then \
		echo "❌ Error: EMAIL not set"; \
		echo "Usage: make run-auth EMAIL=your@email.com"; \
		exit 1; \
	fi
	@go run ./cmd/auth/youtube $(EMAIL)

# Development helpers
dev-setup:
	@echo "Setting up development environment..."
	@go mod download
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "✅ Development environment ready"

# Create example config files
create-examples:
	@mkdir -p configs
	@echo "Creating example configuration files..."
	@echo "Check configs/ directory for examples"

# Run all checks (format, lint, test)
check: fmt lint test
	@echo "✅ All checks passed"
