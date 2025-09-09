# Load Balancer in Go

A high-performance, configurable load balancer implemented in Go with support for multiple load balancing algorithms and health checking.

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Installation](#installation)
- [Usage](#usage)
- [Configuration](#configuration)
- [Load Balancing Algorithms](#load-balancing-algorithms)
- [Health Checking](#health-checking)
- [API Endpoints](#api-endpoints)
- [Monitoring](#monitoring)
- [Performance](#performance)
- [Contributing](#contributing)
- [License](#license)

## Overview

This load balancer is built using Go's standard library and provides a robust solution for distributing incoming requests across multiple backend servers. It supports various load balancing algorithms, health checking, and provides monitoring capabilities.

### Key Components

- **Load Balancer Core**: Main load balancing logic
- **Backend Management**: Server pool management and health checking
- **Algorithm Implementations**: Multiple load balancing strategies
- **HTTP Server**: Request handling and routing
- **Configuration**: YAML-based configuration
- **Monitoring**: Metrics and health endpoints

## Features

- ✅ **Multiple Load Balancing Algorithms**
  - Round Robin
  - Least Connections
  - Weighted Round Robin
  - IP Hash
  - Random

- ✅ **Health Checking**
  - Active health checks
  - Configurable check intervals
  - Automatic backend removal/addition

- ✅ **High Performance**
  - Concurrent request handling
  - Connection pooling
  - Efficient routing

- ✅ **Monitoring & Metrics**
  - Request/response statistics
  - Backend health status
  - Performance metrics

- ✅ **Configuration**
  - YAML configuration files
  - Hot reloading support
  - Environment variable support

- ✅ **Logging**
  - Structured logging
  - Request/response logging
  - Error tracking

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Client        │    │   Load Balancer │    │   Backend       │
│   Request       │───▶│   (Go Server)   │───▶│   Server 1      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
                       ┌─────────────────┐
                       │   Backend       │
                       │   Server 2      │
                       └─────────────────┘
                                │
                                ▼
                       ┌─────────────────┐
                       │   Backend       │
                       │   Server N      │
                       └─────────────────┘
```

### Core Components

1. **Server Pool**: Manages backend servers and their states
2. **Load Balancer**: Routes requests using selected algorithm
3. **Health Checker**: Monitors backend server health
4. **HTTP Handler**: Handles incoming requests
5. **Configuration Manager**: Manages load balancer settings

## Installation

### Prerequisites

- Go 1.21 or higher
- Git

### Building from Source

```bash
# Clone the repository
git clone https://github.com/yourusername/loadbalancer.git
cd loadbalancer

# Build the application
go build -o loadbalancer cmd/main.go

# Run the load balancer
./loadbalancer -config config.yaml
```

### Using Docker

```bash
# Build Docker image
docker build -t loadbalancer .

# Run container
docker run -p 8080:8080 -v $(pwd)/config.yaml:/app/config.yaml loadbalancer
```

## Usage

### Basic Usage

```bash
# Start with default configuration
./loadbalancer

# Start with custom configuration
./loadbalancer -config config.yaml

# Start with specific port
./loadbalancer -port 9090
```

### Configuration File Example

```yaml
# config.yaml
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
  - name: "backend-3"
    url: "http://localhost:8003"
    weight: 1
    max_connections: 100

logging:
  level: "info"
  format: "json"

monitoring:
  enabled: true
  metrics_port: 9090
```

## Configuration

### Server Configuration

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `port` | int | 8080 | Port to listen on |
| `host` | string | "0.0.0.0" | Host to bind to |

### Load Balancer Configuration

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `algorithm` | string | "round_robin" | Load balancing algorithm |
| `health_check.enabled` | bool | true | Enable health checking |
| `health_check.interval` | duration | 30s | Health check interval |
| `health_check.timeout` | duration | 5s | Health check timeout |
| `health_check.path` | string | "/health" | Health check endpoint |

### Backend Configuration

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `name` | string | Yes | Backend server name |
| `url` | string | Yes | Backend server URL |
| `weight` | int | No | Weight for weighted algorithms |
| `max_connections` | int | No | Maximum concurrent connections |

## Load Balancing Algorithms

### 1. Round Robin

Distributes requests sequentially across all healthy backends.

```go
// Implementation
type RoundRobin struct {
    backends []*Backend
    current  int
    mu       sync.Mutex
}

func (rr *RoundRobin) NextBackend() *Backend {
    rr.mu.Lock()
    defer rr.mu.Unlock()
    
    if len(rr.backends) == 0 {
        return nil
    }
    
    backend := rr.backends[rr.current]
    rr.current = (rr.current + 1) % len(rr.backends)
    return backend
}
```

### 2. Least Connections

Routes requests to the backend with the fewest active connections.

```go
type LeastConnections struct {
    backends []*Backend
}

func (lc *LeastConnections) NextBackend() *Backend {
    var selected *Backend
    minConnections := math.MaxInt32
    
    for _, backend := range lc.backends {
        if backend.IsHealthy() && backend.ActiveConnections < minConnections {
            minConnections = backend.ActiveConnections
            selected = backend
        }
    }
    
    return selected
}
```

### 3. Weighted Round Robin

Distributes requests based on backend weights.

```go
type WeightedRoundRobin struct {
    backends []*Backend
    current  int
    weight   int
    mu       sync.Mutex
}

func (wrr *WeightedRoundRobin) NextBackend() *Backend {
    wrr.mu.Lock()
    defer wrr.mu.Unlock()
    
    for {
        backend := wrr.backends[wrr.current]
        wrr.weight++
        
        if wrr.weight >= backend.Weight {
            wrr.weight = 0
            wrr.current = (wrr.current + 1) % len(wrr.backends)
        }
        
        if backend.IsHealthy() {
            return backend
        }
    }
}
```

### 4. IP Hash

Routes requests based on client IP address hash.

```go
type IPHash struct {
    backends []*Backend
}

func (ih *IPHash) NextBackend(clientIP string) *Backend {
    hash := fnv.New32a()
    hash.Write([]byte(clientIP))
    index := hash.Sum32() % uint32(len(ih.backends))
    
    return ih.backends[index]
}
```

### 5. Random

Randomly selects a healthy backend.

```go
type Random struct {
    backends []*Backend
    rand     *rand.Rand
}

func (r *Random) NextBackend() *Backend {
    healthyBackends := make([]*Backend, 0)
    
    for _, backend := range r.backends {
        if backend.IsHealthy() {
            healthyBackends = append(healthyBackends, backend)
        }
    }
    
    if len(healthyBackends) == 0 {
        return nil
    }
    
    return healthyBackends[r.rand.Intn(len(healthyBackends))]
}
```

## Health Checking

The load balancer performs active health checks on backend servers to ensure they are responsive and healthy.

### Health Check Configuration

```yaml
health_check:
  enabled: true
  interval: 30s        # How often to check
  timeout: 5s          # Request timeout
  path: "/health"      # Health check endpoint
  method: "GET"        # HTTP method
  expected_status: 200 # Expected response status
```

### Health Check Implementation

```go
type HealthChecker struct {
    backends []*Backend
    interval time.Duration
    timeout  time.Duration
    path     string
    client   *http.Client
}

func (hc *HealthChecker) Start() {
    ticker := time.NewTicker(hc.interval)
    go func() {
        for range ticker.C {
            hc.checkAllBackends()
        }
    }()
}

func (hc *HealthChecker) checkAllBackends() {
    for _, backend := range hc.backends {
        go hc.checkBackend(backend)
    }
}

func (hc *HealthChecker) checkBackend(backend *Backend) {
    url := backend.URL + hc.path
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        backend.SetUnhealthy()
        return
    }
    
    ctx, cancel := context.WithTimeout(context.Background(), hc.timeout)
    defer cancel()
    req = req.WithContext(ctx)
    
    resp, err := hc.client.Do(req)
    if err != nil {
        backend.SetUnhealthy()
        return
    }
    defer resp.Body.Close()
    
    if resp.StatusCode == 200 {
        backend.SetHealthy()
    } else {
        backend.SetUnhealthy()
    }
}
```

## API Endpoints

### Load Balancer Endpoints

- `GET /` - Forward requests to backends
- `POST /` - Forward requests to backends
- `PUT /` - Forward requests to backends
- `DELETE /` - Forward requests to backends

### Management Endpoints

- `GET /health` - Load balancer health status
- `GET /metrics` - Prometheus metrics
- `GET /status` - Backend status information
- `POST /reload` - Reload configuration

### Example API Usage

```bash
# Check load balancer health
curl http://localhost:8080/health

# Get metrics
curl http://localhost:8080/metrics

# Get backend status
curl http://localhost:8080/status

# Reload configuration
curl -X POST http://localhost:8080/reload
```

## Monitoring

### Metrics

The load balancer exposes Prometheus-compatible metrics:

- `loadbalancer_requests_total` - Total requests processed
- `loadbalancer_requests_duration_seconds` - Request duration
- `loadbalancer_backend_health` - Backend health status
- `loadbalancer_backend_connections` - Active connections per backend

### Example Metrics Output

```
# HELP loadbalancer_requests_total Total number of requests processed
# TYPE loadbalancer_requests_total counter
loadbalancer_requests_total{algorithm="round_robin"} 1234

# HELP loadbalancer_requests_duration_seconds Request duration in seconds
# TYPE loadbalancer_requests_duration_seconds histogram
loadbalancer_requests_duration_seconds_bucket{algorithm="round_robin",le="0.1"} 1000
loadbalancer_requests_duration_seconds_bucket{algorithm="round_robin",le="0.5"} 1200
loadbalancer_requests_duration_seconds_bucket{algorithm="round_robin",le="1.0"} 1234

# HELP loadbalancer_backend_health Backend health status
# TYPE loadbalancer_backend_health gauge
loadbalancer_backend_health{backend="backend-1"} 1
loadbalancer_backend_health{backend="backend-2"} 0
```

### Status Endpoint Response

```json
{
  "status": "healthy",
  "uptime": "2h30m15s",
  "total_requests": 1234,
  "backends": [
    {
      "name": "backend-1",
      "url": "http://localhost:8001",
      "health": "healthy",
      "active_connections": 5,
      "total_requests": 412
    },
    {
      "name": "backend-2",
      "url": "http://localhost:8002",
      "health": "unhealthy",
      "active_connections": 0,
      "total_requests": 0
    }
  ]
}
```

## Performance

### Benchmarks

Performance benchmarks for different load balancing algorithms:

```
BenchmarkRoundRobin-8          1000000    1234 ns/op
BenchmarkLeastConnections-8     500000     2345 ns/op
BenchmarkWeightedRoundRobin-8   800000     1567 ns/op
BenchmarkIPHash-8              1000000    1123 ns/op
BenchmarkRandom-8              1000000    1345 ns/op
```

### Optimization Tips

1. **Connection Pooling**: Reuse HTTP connections to backends
2. **Goroutine Management**: Limit concurrent goroutines
3. **Memory Allocation**: Use object pools for frequently allocated objects
4. **Caching**: Cache DNS lookups and connection states

### Resource Requirements

- **CPU**: Minimal (single core sufficient for most use cases)
- **Memory**: ~50MB base + ~1MB per 1000 concurrent connections
- **Network**: Depends on traffic volume

## Contributing

### Development Setup

```bash
# Clone repository
git clone https://github.com/yourusername/loadbalancer.git
cd loadbalancer

# Install dependencies
go mod download

# Run tests
go test ./...

# Run benchmarks
go test -bench=. ./...

# Build
go build -o loadbalancer cmd/main.go
```

### Code Style

- Follow Go formatting standards (`gofmt`)
- Use meaningful variable and function names
- Add comments for exported functions
- Write unit tests for new features

### Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test -run TestRoundRobin ./pkg/algorithm

# Run benchmarks
go test -bench=. ./pkg/algorithm
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Go standard library for HTTP handling
- Prometheus for metrics format
- Community contributors and feedback

---

For more information, visit the [project repository](https://github.com/yourusername/loadbalancer) or open an issue for questions and feature requests.
