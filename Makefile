# Uptime Kuma Agent Makefile
# ==========================

BINARY_NAME=uptime-kuma-agent
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)"

# Output directory for binaries
DIST_DIR=dist

.PHONY: all build clean install test linux-amd64 linux-arm64 linux-arm release

all: build

# Build for current platform
build:
	go build $(LDFLAGS) -o $(BINARY_NAME) ./cmd/agent

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf $(BINARY_NAME) $(DIST_DIR)

# Install locally
install: build
	sudo cp $(BINARY_NAME) /usr/local/bin/
	@echo "Installed to /usr/local/bin/$(BINARY_NAME)"

# Linux AMD64 (most VPS)
linux-amd64:
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/agent
	@echo "Built: $(DIST_DIR)/$(BINARY_NAME)-linux-amd64"

# Linux ARM64 (Raspberry Pi 4, AWS Graviton, Oracle ARM)
linux-arm64:
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/agent
	@echo "Built: $(DIST_DIR)/$(BINARY_NAME)-linux-arm64"

# Linux ARMv7 (Raspberry Pi 3, older ARM)
linux-arm:
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-armv7 ./cmd/agent
	@echo "Built: $(DIST_DIR)/$(BINARY_NAME)-linux-armv7"

# Build all Linux targets
release: clean linux-amd64 linux-arm64 linux-arm
	@echo ""
	@echo "Release binaries:"
	@ls -lh $(DIST_DIR)/
	@echo ""
	@echo "Upload these to GitHub Releases"

# Development: run locally
run:
	go run ./cmd/agent -config config.yaml

# Development: run with env vars
run-env:
	UPTIME_KUMA_URL="https://example.com/api/push/test" go run ./cmd/agent
