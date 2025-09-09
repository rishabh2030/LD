# Quick Start Guide

Get your load balancer up and running in minutes!

## Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose (optional, for containerized setup)

## Option 1: Local Development

### 1. Clone and Build

```bash
# Clone the repository
git clone https://github.com/yourusername/loadbalancer.git
cd loadbalancer

# Install dependencies
go mod download

# Build the application
go build -o loadbalancer cmd/main.go
```

### 2. Create Backend Services

You'll need some backend services to test with. Here are simple examples:

**Backend 1 (Port 8001):**
```bash
# Using Python
python3 -m http.server 8001

# Or using Node.js
npx http-server -p 8001

# Or using Go
go run -e 'package main; import "net/http"; func main() { http.ListenAndServe(":8001", http.FileServer(http.Dir("."))) }'
```

**Backend 2 (Port 8002):**
```bash
python3 -m http.server 8002
```

**Backend 3 (Port 8003):**
```bash
python3 -m http.server 8003
```

### 3. Run the Load Balancer

```bash
# Start with default configuration
./loadbalancer

# Or specify a custom config file
./loadbalancer -config config.yaml
```

### 4. Test the Load Balancer

```bash
# Test basic functionality
curl http://localhost:8080/

# Check health status
curl http://localhost:8080/health

# Get detailed status
curl http://localhost:8080/status
```

## Option 2: Docker Setup (Recommended)

### 1. Start Everything with Docker Compose

```bash
# Start all services (load balancer + 3 backend servers)
docker-compose up --build
```

This will start:
- Load balancer on port 8080
- Backend 1 on port 8001
- Backend 2 on port 8002  
- Backend 3 on port 8003

### 2. Test the Setup

```bash
# Test load balancing (refresh multiple times to see different backends)
curl http://localhost:8080/

# Check load balancer health
curl http://localhost:8080/health

# Get detailed status
curl http://localhost:8080/status
```

### 3. Stop Services

```bash
# Stop all services
docker-compose down
```

## Testing Different Algorithms

### 1. Round Robin (Default)

The default configuration uses round-robin. You should see requests distributed evenly across backends.

### 2. Weighted Round Robin

Edit `config.yaml` and change the algorithm:
```yaml
load_balancer:
  algorithm: "weighted_round_robin"
```

Backend 2 has weight 2, so it should receive twice as many requests.

### 3. Least Connections

```yaml
load_balancer:
  algorithm: "least_connections"
```

### 4. IP Hash

```yaml
load_balancer:
  algorithm: "ip_hash"
```

### 5. Random

```yaml
load_balancer:
  algorithm: "random"
```

## Monitoring and Management

### Health Check Endpoint

```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "status": "healthy",
  "healthy_backends": 3,
  "total_backends": 3,
  "uptime": "2m30s"
}
```

### Status Endpoint

```bash
curl http://localhost:8080/status
```

Response:
```json
{
  "status": "running",
  "uptime": "2m30s",
  "total_requests": 150,
  "algorithm": "round_robin",
  "backends": [
    {
      "name": "backend-1",
      "url": "http://localhost:8001",
      "health": true,
      "active_connections": 5,
      "total_requests": 50
    }
  ]
}
```

### Configuration Reload

```bash
# Reload configuration without restart
curl -X POST http://localhost:8080/reload \
  -H "Content-Type: application/json" \
  -d @new-config.json
```

## Troubleshooting

### Common Issues

1. **"No healthy backends available"**
   - Check if backend services are running
   - Verify backend URLs in config.yaml
   - Check health check configuration

2. **Port already in use**
   - Change port in config.yaml
   - Kill existing process using the port

3. **Configuration errors**
   - Validate YAML syntax
   - Check required fields in config.yaml

### Debug Mode

Run with verbose logging:
```bash
# Set log level to debug
export LOG_LEVEL=debug
./loadbalancer
```

### Health Check Issues

If health checks are failing:
1. Ensure backends have `/health` endpoint
2. Check network connectivity
3. Verify health check timeout settings

## Performance Testing

### Load Testing with Apache Bench

```bash
# Test with 1000 requests, 10 concurrent
ab -n 1000 -c 10 http://localhost:8080/

# Test with different algorithms
ab -n 1000 -c 10 http://localhost:8080/
```

### Load Testing with wrk

```bash
# Install wrk
brew install wrk  # macOS
# or
sudo apt-get install wrk  # Ubuntu

# Run load test
wrk -t12 -c400 -d30s http://localhost:8080/
```

## Next Steps

1. **Customize Configuration**: Modify `config.yaml` for your needs
2. **Add More Backends**: Add additional backend servers
3. **Implement Custom Health Checks**: Create custom health check endpoints
4. **Add SSL/TLS**: Configure HTTPS support
5. **Deploy to Production**: Use Docker or systemd for production deployment

## Support

- Check the [README.md](README.md) for detailed documentation
- Review [IMPLEMENTATION.md](IMPLEMENTATION.md) for technical details
- Open an issue on GitHub for bugs or feature requests

---

**Happy Load Balancing! 🚀**
