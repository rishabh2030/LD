.PHONY: build test run clean docker-build docker-run docker-stop help

# Default target
help:
	@echo "Available commands:"
	@echo "  build        - Build the load balancer binary"
	@echo "  test         - Run all tests"
	@echo "  test-race    - Run tests with race detection"
	@echo "  run          - Run the load balancer"
	@echo "  clean        - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run with Docker Compose"
	@echo "  docker-stop  - Stop Docker Compose services"
	@echo "  bench        - Run benchmarks"

# Build the application
build:
	@echo "Building load balancer..."
	go build -o loadbalancer cmd/main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with race detection
test-race:
	@echo "Running tests with race detection..."
	go test -race -v ./...

# Run the application
run: build
	@echo "Starting load balancer..."
	./loadbalancer -config config.yaml

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f loadbalancer
	go clean

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t loadbalancer .

# Run with Docker Compose
docker-run:
	@echo "Starting services with Docker Compose..."
	docker-compose up --build

# Stop Docker Compose services
docker-stop:
	@echo "Stopping Docker Compose services..."
	docker-compose down

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	go test -bench=. ./pkg/algorithm/

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Generate coverage report
coverage:
	@echo "Generating coverage report..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Check for security vulnerabilities
security:
	@echo "Checking for security vulnerabilities..."
	gosec ./...

# All-in-one development setup
dev: deps fmt lint test build
	@echo "Development setup complete!"
