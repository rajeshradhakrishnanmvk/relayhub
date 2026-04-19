# Makefile for RelayHub development tasks

.PHONY: all build test lint run docker docker-up docker-down clean sdk-build sdk-test help

# Variables
BINARY_NAME := relayhub
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags="-w -s -X main.Version=$(VERSION)"

## help: Show this help
help:
	@echo "RelayHub Development Targets:"
	@echo ""
	@grep -E '^## ' Makefile | sed 's/^## /  /'
	@echo ""

## build: Build the server binary
build:
	CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/relayhub

## test: Run all Go tests
test:
	go test -race -v ./...

## test-cover: Run tests with coverage report
test-cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## lint: Run linters
lint:
	go vet ./...
	@which staticcheck > /dev/null 2>&1 && staticcheck ./... || echo "Install staticcheck: go install honnef.co/go/tools/cmd/staticcheck@latest"

## run: Run the server locally (no Redis required)
run: build
	./bin/$(BINARY_NAME) --config config.yaml

## docker: Build Docker image
docker:
	docker build -t relayhub:$(VERSION) -t relayhub:latest .

## docker-up: Start all services with Docker Compose
docker-up:
	docker compose up --build -d

## docker-down: Stop all Docker Compose services
docker-down:
	docker compose down

## docker-logs: Follow Docker Compose logs
docker-logs:
	docker compose logs -f

## sdk-build: Build the TypeScript client SDK
sdk-build:
	cd sdk/typescript && npm ci && npm run build

## sdk-test: Run TypeScript client SDK tests
sdk-test:
	cd sdk/typescript && npm ci && npm test

## loadtest: Run the load test tool
loadtest:
	go run ./tools/loadtest --server ws://localhost:8080/ws --connections 100 --duration 30

## helm-lint: Lint the Helm chart
helm-lint:
	helm lint deploy/helm/relayhub

## helm-template: Render Helm templates locally
helm-template:
	helm template relayhub deploy/helm/relayhub

## clean: Remove build artifacts
clean:
	rm -rf bin/ coverage.out coverage.html
	cd sdk/typescript && rm -rf dist/ node_modules/

## all: Build everything
all: lint test build sdk-build
