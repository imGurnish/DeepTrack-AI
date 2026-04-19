.PHONY: help build run clean test lint fmt

# Variables
BINARY_CLI=crawler
BINARY_SERVER=crawler-server
GO_CMD=go
GO_BUILD=$(GO_CMD) build
GO_TEST=$(GO_CMD) test
GO_CLEAN=$(GO_CMD) clean

help:
	@echo "DeepTrack Crawler - Available commands:"
	@echo ""
	@echo "Build:"
	@echo "  make build-cli         Build CLI binary"
	@echo "  make build-server      Build HTTP server binary"
	@echo "  make build-all         Build all binaries"
	@echo ""
	@echo "Run:"
	@echo "  make run-cli           Run CLI tool"
	@echo "  make run-server        Run HTTP server"
	@echo "  make crawl-youtube     Run YouTube crawl (requires YOUTUBE_API_KEY)"
	@echo "  make process-video     Process a sample video"
	@echo "  make search            Run similarity search"
	@echo ""
	@echo "Development:"
	@echo "  make test              Run tests"
	@echo "  make lint              Run linter"
	@echo "  make fmt               Format code"
	@echo "  make clean             Clean build artifacts"
	@echo ""
	@echo "Setup:"
	@echo "  make setup             Run setup script"
	@echo "  make mod-download      Download Go modules"

# Build targets
build-cli:
	@echo "Building CLI binary..."
	$(GO_BUILD) -o $(BINARY_CLI) ./cmd/crawler
	@echo "✓ Built: $(BINARY_CLI)"

build-server:
	@echo "Building server binary..."
	$(GO_BUILD) -o $(BINARY_SERVER) ./cmd/server
	@echo "✓ Built: $(BINARY_SERVER)"

build-all: build-cli build-server
	@echo "✓ All binaries built"

# Run targets
run-cli: build-cli
	./$(BINARY_CLI) --help

run-server: build-server
	./$(BINARY_SERVER) --config config.yaml --port 8080

crawl-youtube: build-cli
	@if [ -z "$(YOUTUBE_API_KEY)" ]; then \
		echo "Error: YOUTUBE_API_KEY not set"; \
		exit 1; \
	fi
	./$(BINARY_CLI) crawl --platform youtube --query "sports highlights" --limit 10

crawl-twitter: build-cli
	@if [ -z "$(TWITTER_BEARER_TOKEN)" ]; then \
		echo "Error: TWITTER_BEARER_TOKEN not set"; \
		exit 1; \
	fi
	./$(BINARY_CLI) crawl --platform twitter --query "sports" --limit 10

process-video: build-cli
	@if [ ! -f "sample.mp4" ]; then \
		echo "Error: sample.mp4 not found"; \
		exit 1; \
	fi
	./$(BINARY_CLI) process --video sample.mp4 --output ./segments

search: build-cli
	./$(BINARY_CLI) search --top-k 10

# Development targets
test:
	@echo "Running tests..."
	$(GO_TEST) -v ./...

lint:
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not found"; exit 1)
	golangci-lint run ./...

fmt:
	@echo "Formatting code..."
	$(GO_CMD) fmt ./...

vet:
	@echo "Running vet..."
	$(GO_CMD) vet ./...

# Cleanup
clean:
	@echo "Cleaning..."
	$(GO_CLEAN)
	rm -f $(BINARY_CLI) $(BINARY_SERVER)
	rm -rf work/ segments/
	@echo "✓ Cleaned"

clean-all: clean
	rm -rf storage/ .env

# Setup
setup:
	@chmod +x setup.sh
	./setup.sh

mod-download:
	@echo "Downloading modules..."
	$(GO_CMD) mod download
	@echo "✓ Modules downloaded"

mod-tidy:
	@echo "Tidying modules..."
	$(GO_CMD) mod tidy
	@echo "✓ Modules tidied"

# Docker targets (optional)
docker-build:
	@echo "Building Docker image..."
	docker build -t deeptrack-crawler:latest .
	@echo "✓ Docker image built"

docker-run:
	docker run --rm -v $(PWD)/config.yaml:/app/config.yaml \
		-e YOUTUBE_API_KEY=$(YOUTUBE_API_KEY) \
		deeptrack-crawler:latest

# CI/CD targets
ci: lint test
	@echo "✓ CI checks passed"

# Install development tools
install-tools:
	@echo "Installing development tools..."
	$(GO_CMD) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "✓ Tools installed"
