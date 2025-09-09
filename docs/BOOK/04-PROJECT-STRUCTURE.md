# Chapter 4: Project Structure

## Understanding Project Organization

A well-organized project structure is crucial for building maintainable, scalable, and professional load balancer software. In this chapter, we'll explore how to structure our load balancer project following Go best practices and industry standards.

## Project Structure Overview

```
loadbalancer/
├── cmd/                           # Application entry points
│   └── main.go                   # Main application
├── pkg/                          # Reusable packages
│   ├── algorithm/                # Load balancing algorithms
│   ├── backend/                  # Backend server management
│   ├── config/                   # Configuration handling
│   ├── health/                   # Health checking
│   └── loadbalancer/             # Core load balancer logic
├── internal/                     # Private application code
│   ├── server/                   # HTTP server implementation
│   ├── proxy/                    # Reverse proxy logic
│   └── metrics/                  # Metrics collection
├── api/                          # API definitions
│   └── v1/                       # API version 1
├── configs/                      # Configuration files
│   ├── development.yaml
│   ├── production.yaml
│   └── test.yaml
├── scripts/                      # Build and deployment scripts
├── test/                         # Test files and fixtures
├── docs/                         # Documentation
├── deployments/                  # Deployment configurations
│   ├── docker/
│   ├── kubernetes/
│   └── docker-compose/
├── examples/                     # Example configurations
├── tools/                        # Development tools
├── go.mod                        # Go module definition
├── go.sum                        # Go module checksums
├── Makefile                      # Build automation
├── Dockerfile                    # Container definition
├── .gitignore                    # Git ignore rules
├── README.md                     # Project documentation
└── LICENSE                       # License file
```

## Directory Structure Explained

### 1. `cmd/` - Application Entry Points

The `cmd/` directory contains the main applications of your project. Each subdirectory should be named after the executable it builds.

```
cmd/
├── main.go                      # Main load balancer application
├── health-checker/              # Standalone health checker
└── config-validator/            # Configuration validation tool
```

**Example `cmd/main.go`:**
```go
package main

import (
    "flag"
    "log"
    "os"
    "os/signal"
    "syscall"

    "github.com/yourusername/loadbalancer/pkg/config"
    "github.com/yourusername/loadbalancer/pkg/loadbalancer"
)

func main() {
    // Parse command line flags
    configFile := flag.String("config", "config.yaml", "Path to configuration file")
    flag.Parse()

    // Load configuration
    cfg, err := config.LoadConfig(*configFile)
    if err != nil {
        log.Fatalf("Failed to load configuration: %v", err)
    }

    // Create and start load balancer
    lb := loadbalancer.NewLoadBalancer(cfg)
    
    // Handle graceful shutdown
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

    go func() {
        <-sigChan
        log.Println("Shutting down load balancer...")
        lb.Stop()
        os.Exit(0)
    }()

    // Start load balancer
    if err := lb.Start(); err != nil {
        log.Fatalf("Failed to start load balancer: %v", err)
    }
}
```

### 2. `pkg/` - Reusable Packages

The `pkg/` directory contains code that can be used by other applications. These packages should be well-documented and stable.

#### `pkg/algorithm/` - Load Balancing Algorithms

```
pkg/algorithm/
├── algorithm.go                 # Algorithm interface and factory
├── round_robin.go              # Round Robin implementation
├── least_connections.go        # Least Connections implementation
├── weighted_round_robin.go     # Weighted Round Robin implementation
├── ip_hash.go                  # IP Hash implementation
├── random.go                   # Random implementation
└── algorithm_test.go           # Algorithm tests
```

**Key Files:**
- `algorithm.go`: Defines the `Algorithm` interface and factory pattern
- Individual algorithm files: Each algorithm implementation
- `algorithm_test.go`: Comprehensive tests for all algorithms

#### `pkg/backend/` - Backend Management

```
pkg/backend/
├── backend.go                  # Backend server representation
├── pool.go                     # Backend server pool management
├── health.go                   # Backend health management
└── backend_test.go             # Backend tests
```

**Key Features:**
- Backend server representation with health status
- Connection tracking and limits
- Health checking integration
- Thread-safe operations

#### `pkg/config/` - Configuration Management

```
pkg/config/
├── config.go                   # Configuration structures
├── loader.go                   # Configuration loading
├── validator.go                # Configuration validation
├── defaults.go                 # Default values
└── config_test.go              # Configuration tests
```

**Key Features:**
- YAML configuration parsing
- Configuration validation
- Default value management
- Hot reload support

#### `pkg/health/` - Health Checking

```
pkg/health/
├── checker.go                  # Health checker implementation
├── types.go                    # Health check types
├── http.go                     # HTTP health checks
├── tcp.go                      # TCP health checks
└── health_test.go              # Health check tests
```

**Key Features:**
- Multiple health check types (HTTP, TCP, custom)
- Configurable intervals and timeouts
- Concurrent health checking
- Health status aggregation

#### `pkg/loadbalancer/` - Core Load Balancer

```
pkg/loadbalancer/
├── loadbalancer.go             # Main load balancer implementation
├── server.go                   # HTTP server setup
├── proxy.go                    # Reverse proxy logic
├── metrics.go                  # Metrics collection
└── loadbalancer_test.go        # Load balancer tests
```

**Key Features:**
- Main load balancer orchestration
- HTTP server management
- Reverse proxy implementation
- Metrics and monitoring

### 3. `internal/` - Private Application Code

The `internal/` directory contains code that is specific to your application and should not be imported by other projects.

```
internal/
├── server/                     # HTTP server implementation
│   ├── server.go              # Server setup and configuration
│   ├── handlers.go            # HTTP request handlers
│   ├── middleware.go          # HTTP middleware
│   └── server_test.go         # Server tests
├── proxy/                      # Reverse proxy implementation
│   ├── proxy.go               # Proxy logic
│   ├── director.go            # Request director
│   ├── transport.go           # Transport configuration
│   └── proxy_test.go          # Proxy tests
└── metrics/                    # Metrics collection
    ├── collector.go           # Metrics collector
    ├── prometheus.go          # Prometheus integration
    └── metrics_test.go        # Metrics tests
```

### 4. `configs/` - Configuration Files

```
configs/
├── development.yaml            # Development configuration
├── production.yaml             # Production configuration
├── test.yaml                   # Test configuration
└── examples/                   # Example configurations
    ├── simple.yaml
    ├── advanced.yaml
    └── kubernetes.yaml
```

**Example `configs/development.yaml`:**
```yaml
server:
  port: 8080
  host: "0.0.0.0"

load_balancer:
  algorithm: "round_robin"
  health_check:
    enabled: true
    interval: 30s
    timeout: 5s
    path: "/health"

backends:
  - name: "backend-1"
    url: "http://localhost:8001"
    weight: 1
    max_connections: 100
  - name: "backend-2"
    url: "http://localhost:8002"
    weight: 2
    max_connections: 100

logging:
  level: "debug"
  format: "json"

monitoring:
  enabled: true
  metrics_port: 9090
```

### 5. `scripts/` - Build and Deployment Scripts

```
scripts/
├── build.sh                    # Build script
├── test.sh                     # Test runner
├── deploy.sh                   # Deployment script
├── docker-build.sh             # Docker build script
├── health-check.sh             # Health check script
└── benchmark.sh                # Performance benchmark script
```

**Example `scripts/build.sh`:**
```bash
#!/bin/bash

set -e

echo "Building load balancer..."

# Build the application
go build -o bin/loadbalancer cmd/main.go

# Run tests
go test ./...

# Run linting
golangci-lint run

echo "Build completed successfully!"
```

### 6. `test/` - Test Files and Fixtures

```
test/
├── fixtures/                   # Test data and fixtures
│   ├── configs/               # Test configuration files
│   ├── backends/              # Test backend responses
│   └── scenarios/             # Test scenarios
├── integration/                # Integration tests
│   ├── load_balancing_test.go
│   ├── health_check_test.go
│   └── performance_test.go
└── e2e/                        # End-to-end tests
    ├── basic_functionality_test.go
    ├── failover_test.go
    └── scaling_test.go
```

### 7. `docs/` - Documentation

```
docs/
├── README.md                   # Project documentation
├── API.md                      # API documentation
├── DEPLOYMENT.md               # Deployment guide
├── TROUBLESHOOTING.md          # Troubleshooting guide
├── CONTRIBUTING.md             # Contribution guidelines
└── examples/                   # Documentation examples
    ├── basic-setup.md
    ├── advanced-configuration.md
    └── monitoring-setup.md
```

### 8. `deployments/` - Deployment Configurations

```
deployments/
├── docker/                     # Docker configurations
│   ├── Dockerfile
│   ├── docker-compose.yml
│   └── docker-compose.prod.yml
├── kubernetes/                 # Kubernetes configurations
│   ├── deployment.yaml
│   ├── service.yaml
│   ├── configmap.yaml
│   └── ingress.yaml
└── docker-compose/             # Docker Compose configurations
    ├── development.yml
    ├── production.yml
    └── testing.yml
```

## Go Module Structure

### `go.mod` - Module Definition

```go
module github.com/yourusername/loadbalancer

go 1.21

require (
    github.com/prometheus/client_golang v1.17.0
    gopkg.in/yaml.v3 v3.0.1
)

require (
    github.com/beorn7/perks v1.0.1 // indirect
    github.com/cespare/xxhash/v2 v2.2.0 // indirect
    github.com/golang/protobuf v1.5.3 // indirect
    github.com/matttproud/golang_protobuf_extensions v1.0.4 // indirect
    github.com/prometheus/client_model v0.4.1-0.20230718164431-9a2bf3000d16 // indirect
    github.com/prometheus/common v0.44.0 // indirect
    github.com/prometheus/procfs v0.11.1 // indirect
)
```

### Package Naming Conventions

1. **Use descriptive names**: `algorithm`, `backend`, `health`
2. **Keep it simple**: Avoid abbreviations unless widely understood
3. **Be consistent**: Use the same naming pattern throughout
4. **Follow Go conventions**: Use lowercase, no underscores

## Build and Development Tools

### `Makefile` - Build Automation

```makefile
.PHONY: build test run clean docker-build docker-run docker-stop help

# Default target
help:
	@echo "Available commands:"
	@echo "  build        - Build the load balancer binary"
	@echo "  test         - Run all tests"
	@echo "  run          - Run the load balancer"
	@echo "  clean        - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run with Docker Compose"

# Build the application
build:
	@echo "Building load balancer..."
	go build -o bin/loadbalancer cmd/main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run the application
run: build
	@echo "Starting load balancer..."
	./bin/loadbalancer -config configs/development.yaml

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t loadbalancer .

# Run with Docker Compose
docker-run:
	@echo "Starting services with Docker Compose..."
	docker-compose up --build
```

### `.gitignore` - Git Ignore Rules

```gitignore
# Binaries
bin/
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary, built with `go test -c`
*.test

# Output of the go coverage tool
*.out

# Dependency directories
vendor/

# Go workspace file
go.work

# IDE files
.vscode/
.idea/
*.swp
*.swo

# OS generated files
.DS_Store
.DS_Store?
._*
.Spotlight-V100
.Trashes
ehthumbs.db
Thumbs.db

# Logs
*.log

# Configuration files with secrets
configs/*.secret.yaml
```

## Development Workflow

### 1. Setting Up the Project

```bash
# Clone the repository
git clone https://github.com/yourusername/loadbalancer.git
cd loadbalancer

# Install dependencies
go mod download

# Run tests
make test

# Build the application
make build
```

### 2. Development Process

```bash
# Start development server
make run

# Run tests
make test

# Check code quality
golangci-lint run

# Format code
go fmt ./...

# Update dependencies
go mod tidy
```

### 3. Testing Strategy

```bash
# Run unit tests
go test ./pkg/...

# Run integration tests
go test ./test/integration/...

# Run end-to-end tests
go test ./test/e2e/...

# Run benchmarks
go test -bench=. ./pkg/algorithm/
```

## Best Practices

### 1. Package Organization

- **Single Responsibility**: Each package should have one clear purpose
- **Loose Coupling**: Minimize dependencies between packages
- **High Cohesion**: Related functionality should be in the same package
- **Clear Interfaces**: Define clear interfaces for package boundaries

### 2. Error Handling

```go
// Good: Return errors with context
func LoadConfig(filename string) (*Config, error) {
    data, err := os.ReadFile(filename)
    if err != nil {
        return nil, fmt.Errorf("failed to read config file: %w", err)
    }
    
    var config Config
    if err := yaml.Unmarshal(data, &config); err != nil {
        return nil, fmt.Errorf("failed to parse config file: %w", err)
    }
    
    return &config, nil
}
```

### 3. Configuration Management

```go
// Good: Use environment variables for configuration
type Config struct {
    Server struct {
        Port int    `yaml:"port" env:"SERVER_PORT" env-default:"8080"`
        Host string `yaml:"host" env:"SERVER_HOST" env-default:"0.0.0.0"`
    } `yaml:"server"`
}
```

### 4. Testing Structure

```go
// Good: Use table-driven tests
func TestRoundRobin(t *testing.T) {
    tests := []struct {
        name     string
        backends []*Backend
        expected []string
    }{
        {
            name: "basic round robin",
            backends: []*Backend{
                {Name: "server1"},
                {Name: "server2"},
            },
            expected: []string{"server1", "server2", "server1"},
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            rr := NewRoundRobin()
            rr.SetBackends(tt.backends)
            
            for i, expected := range tt.expected {
                backend := rr.NextBackend()
                if backend.Name != expected {
                    t.Errorf("request %d: expected %s, got %s", i, expected, backend.Name)
                }
            }
        })
    }
}
```

## Chapter Summary

In this chapter, we've covered:

✅ **Project structure** and organization principles
✅ **Go module** and package conventions
✅ **Directory organization** and naming
✅ **Build tools** and automation
✅ **Development workflow** and best practices
✅ **Testing strategy** and organization
✅ **Configuration management** approaches

## Exercises

### Exercise 1: Project Setup
Create a new load balancer project following the structure outlined in this chapter:
1. Set up the directory structure
2. Create the basic Go module
3. Implement a simple "Hello World" main function
4. Add basic configuration loading

### Exercise 2: Package Organization
Organize the following functionality into appropriate packages:
- Load balancing algorithms
- Backend server management
- Health checking
- Configuration handling
- HTTP server setup

### Exercise 3: Build Automation
Create a comprehensive Makefile that includes:
- Building the application
- Running tests
- Code formatting and linting
- Docker operations
- Documentation generation

### Exercise 4: Testing Structure
Design a testing strategy for your load balancer that includes:
- Unit tests for each package
- Integration tests for component interaction
- End-to-end tests for complete functionality
- Performance benchmarks

## Next Steps

In the next chapter, we'll dive into backend management, understanding how to represent and manage backend servers in our load balancer.

**Next Chapter**: [Chapter 5: Backend Management](05-BACKEND-MANAGEMENT.md)
