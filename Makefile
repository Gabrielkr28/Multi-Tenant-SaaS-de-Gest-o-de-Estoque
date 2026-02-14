.PHONY: help build run test clean docker-up docker-down docker-build dev-up dev-down

# Default target
help:
	@echo "Available commands:"
	@echo "  build      - Build the application"
	@echo "  run        - Run the application locally"
	@echo "  test       - Run tests"
	@echo "  clean      - Clean build artifacts"
	@echo "  docker-up  - Start all services with Docker Compose"
	@echo "  docker-down- Stop all Docker Compose services"
	@echo "  docker-build- Build Docker image"
	@echo "  dev-up     - Start development dependencies (PostgreSQL, Redis)"
	@echo "  dev-down   - Stop development dependencies"

# Build the application
build:
	go build -o bin/server ./cmd/server

# Run the application locally
run:
	go run ./cmd/server

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Start all services with Docker Compose
docker-up:
	docker-compose up -d

# Stop all Docker Compose services
docker-down:
	docker-compose down

# Build Docker image
docker-build:
	docker build -t inventory-management-system .

# Start development dependencies only
dev-up:
	docker-compose -f docker-compose.dev.yml up -d

# Stop development dependencies
dev-down:
	docker-compose -f docker-compose.dev.yml down

# Run with development environment
dev-run: dev-up
	@echo "Waiting for services to be ready..."
	@sleep 5
	@echo "Starting application..."
	go run ./cmd/server

# Install dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Lint code (requires golangci-lint)
lint:
	golangci-lint run

# Generate mocks (requires mockgen)
mocks:
	go generate ./...