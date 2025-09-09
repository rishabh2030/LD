# Chapter 2: Load Balancing Algorithms

## Introduction to Load Balancing Algorithms

Load balancing algorithms are the mathematical and logical rules that determine how incoming requests are distributed across backend servers. The choice of algorithm significantly impacts performance, resource utilization, and user experience.

## Algorithm Selection Criteria

When choosing a load balancing algorithm, consider these factors:

1. **Traffic Pattern**: Is traffic uniform or bursty?
2. **Server Capabilities**: Are all servers equal or do they have different capacities?
3. **Session Requirements**: Do you need session persistence?
4. **Performance Requirements**: What are your latency and throughput needs?
5. **Scalability**: How easily can you add or remove servers?

## Round Robin Algorithm

### How It Works

Round Robin distributes requests sequentially across all available backend servers in a circular manner.

```
Request 1 → Server A
Request 2 → Server B
Request 3 → Server C
Request 4 → Server A (cycle repeats)
```

### Implementation Example

```go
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

### Advantages
- ✅ **Simple and Fair**: Each server gets equal number of requests
- ✅ **Predictable**: Easy to understand and debug
- ✅ **Low Overhead**: Minimal computational cost
- ✅ **Stateless**: No need to track server state

### Disadvantages
- ❌ **Ignores Server Load**: Doesn't consider current server load
- ❌ **Uneven Distribution**: If requests have different processing times
- ❌ **No Health Awareness**: Doesn't skip unhealthy servers (needs additional logic)

### Use Cases
- **Simple Applications**: When all servers have similar capabilities
- **Uniform Traffic**: When request processing times are similar
- **Development/Testing**: Easy to set up and understand

## Least Connections Algorithm

### How It Works

Least Connections routes requests to the backend server with the fewest active connections.

```
Server A: 5 active connections
Server B: 2 active connections ← Selected
Server C: 8 active connections
```

### Implementation Example

```go
type LeastConnections struct {
    backends []*Backend
    mu       sync.RWMutex
}

func (lc *LeastConnections) NextBackend() *Backend {
    lc.mu.RLock()
    defer lc.mu.RUnlock()
    
    var selected *Backend
    minConnections := int64(math.MaxInt64)
    
    for _, backend := range lc.backends {
        if backend.IsHealthy() && backend.CanAcceptConnection() {
            connections := backend.ActiveConnections
            if connections < minConnections {
                minConnections = connections
                selected = backend
            }
        }
    }
    
    return selected
}
```

### Advantages
- ✅ **Load-Aware**: Considers actual server load
- ✅ **Dynamic**: Adapts to changing server conditions
- ✅ **Fair Distribution**: Better for servers with different processing times
- ✅ **Real-time**: Uses current connection counts

### Disadvantages
- ❌ **Higher Overhead**: Need to track connection counts
- ❌ **Complexity**: More complex than Round Robin
- ❌ **Connection Tracking**: Requires accurate connection counting

### Use Cases
- **Variable Processing Times**: When requests have different processing times
- **Server Capacity Differences**: When servers have different capabilities
- **High-Traffic Applications**: Where load distribution is critical

## Weighted Round Robin Algorithm

### How It Works

Weighted Round Robin distributes requests based on server weights. Servers with higher weights receive more requests.

```
Server A (weight 1): 1 request per cycle
Server B (weight 2): 2 requests per cycle
Server C (weight 1): 1 request per cycle

Cycle: A, B, B, C, A, B, B, C, ...
```

### Implementation Example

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
    
    if len(wrr.backends) == 0 {
        return nil
    }
    
    attempts := 0
    for attempts < len(wrr.backends)*2 {
        backend := wrr.backends[wrr.current]
        wrr.weight++
        
        if wrr.weight >= backend.Weight {
            wrr.weight = 0
            wrr.current = (wrr.current + 1) % len(wrr.backends)
        }
        
        if backend.IsHealthy() && backend.CanAcceptConnection() {
            return backend
        }
        
        attempts++
    }
    
    return nil
}
```

### Advantages
- ✅ **Capacity-Aware**: Respects server capabilities
- ✅ **Flexible**: Can handle servers with different capacities
- ✅ **Predictable**: Known distribution pattern
- ✅ **Efficient**: Good resource utilization

### Disadvantages
- ❌ **Static Weights**: Weights must be manually configured
- ❌ **No Dynamic Adjustment**: Doesn't adapt to changing conditions
- ❌ **Configuration Complexity**: Requires weight tuning

### Use Cases
- **Heterogeneous Servers**: When servers have different capacities
- **Resource Allocation**: When you want to control traffic distribution
- **Cost Optimization**: When some servers are more expensive

## IP Hash Algorithm

### How It Works

IP Hash uses a hash function on the client's IP address to determine which backend server to use. This ensures session persistence for the same client.

```
Client IP: 192.168.1.100
Hash(192.168.1.100) = 0x7A3B2C1D
Server Index = 0x7A3B2C1D % 3 = 1
Selected Server: Server B
```

### Implementation Example

```go
type IPHash struct {
    backends []*Backend
    mu       sync.RWMutex
}

func (ih *IPHash) NextBackendWithIP(clientIP string) *Backend {
    ih.mu.RLock()
    defer ih.mu.RUnlock()
    
    if len(ih.backends) == 0 {
        return nil
    }
    
    hash := fnv.New32a()
    hash.Write([]byte(clientIP))
    index := hash.Sum32() % uint32(len(ih.backends))
    
    backend := ih.backends[index]
    if backend.IsHealthy() && backend.CanAcceptConnection() {
        return backend
    }
    
    // If selected backend is unhealthy, find next healthy one
    for i := 1; i < len(ih.backends); i++ {
        nextIndex := (index + uint32(i)) % uint32(len(ih.backends))
        backend := ih.backends[nextIndex]
        if backend.IsHealthy() && backend.CanAcceptConnection() {
            return backend
        }
    }
    
    return nil
}
```

### Advantages
- ✅ **Session Persistence**: Same client always goes to same server
- ✅ **Deterministic**: Predictable routing for each client
- ✅ **Efficient**: O(1) lookup time
- ✅ **Stateless**: No need to track client-server mappings

### Disadvantages
- ❌ **Uneven Distribution**: Hash distribution might not be perfectly even
- ❌ **No Load Awareness**: Doesn't consider server load
- ❌ **IP Dependency**: Relies on client IP stability

### Use Cases
- **Session-Based Applications**: When session persistence is required
- **Stateful Applications**: Applications that maintain state on servers
- **Caching**: When client-specific caching is important

## Random Algorithm

### How It Works

Random algorithm randomly selects a backend server from the pool of healthy servers.

```
Random Selection:
Request 1 → Server B (random)
Request 2 → Server A (random)
Request 3 → Server C (random)
Request 4 → Server A (random)
```

### Implementation Example

```go
type Random struct {
    backends []*Backend
    rand     *rand.Rand
    mu       sync.RWMutex
}

func (r *Random) NextBackend() *Backend {
    r.mu.RLock()
    defer r.mu.RUnlock()
    
    healthyBackends := make([]*Backend, 0)
    for _, backend := range r.backends {
        if backend.IsHealthy() && backend.CanAcceptConnection() {
            healthyBackends = append(healthyBackends, backend)
        }
    }
    
    if len(healthyBackends) == 0 {
        return nil
    }
    
    return healthyBackends[r.rand.Intn(len(healthyBackends))]
}
```

### Advantages
- ✅ **Simple**: Easy to implement and understand
- ✅ **No Bias**: No inherent preference for any server
- ✅ **Fast**: Very low computational overhead
- ✅ **Stateless**: No state to maintain

### Disadvantages
- ❌ **Unpredictable**: Distribution can be uneven
- ❌ **No Load Awareness**: Doesn't consider server load
- ❌ **No Session Persistence**: Clients may switch servers

### Use Cases
- **Simple Applications**: When basic load distribution is sufficient
- **Testing**: For load testing and development
- **Stateless Applications**: When session persistence isn't needed

## Advanced Algorithms

### 1. Least Response Time

Routes requests to the server with the lowest average response time.

```go
func (lrt *LeastResponseTime) NextBackend() *Backend {
    var selected *Backend
    minResponseTime := time.Duration(math.MaxInt64)
    
    for _, backend := range lrt.backends {
        if backend.IsHealthy() {
            avgResponseTime := backend.GetAverageResponseTime()
            if avgResponseTime < minResponseTime {
                minResponseTime = avgResponseTime
                selected = backend
            }
        }
    }
    
    return selected
}
```

### 2. Resource-Based Load Balancing

Routes requests based on server resource utilization (CPU, memory, etc.).

```go
func (rbl *ResourceBased) NextBackend() *Backend {
    var selected *Backend
    minUtilization := 1.0
    
    for _, backend := range rbl.backends {
        if backend.IsHealthy() {
            utilization := backend.GetResourceUtilization()
            if utilization < minUtilization {
                minUtilization = utilization
                selected = backend
            }
        }
    }
    
    return selected
}
```

### 3. Geographic Load Balancing

Routes requests based on geographic proximity to reduce latency.

```go
func (glb *Geographic) NextBackend(clientLocation string) *Backend {
    var selected *Backend
    minDistance := math.MaxFloat64
    
    for _, backend := range glb.backends {
        if backend.IsHealthy() {
            distance := glb.calculateDistance(clientLocation, backend.Location)
            if distance < minDistance {
                minDistance = distance
                selected = backend
            }
        }
    }
    
    return selected
}
```

## Algorithm Comparison

| Algorithm | Complexity | Load Aware | Session Persistence | Fairness | Overhead |
|-----------|------------|------------|-------------------|----------|----------|
| Round Robin | O(1) | ❌ | ❌ | ✅ | Low |
| Least Connections | O(n) | ✅ | ❌ | ✅ | Medium |
| Weighted Round Robin | O(1) | ❌ | ❌ | ✅ | Low |
| IP Hash | O(1) | ❌ | ✅ | ❌ | Low |
| Random | O(1) | ❌ | ❌ | ❌ | Very Low |
| Least Response Time | O(n) | ✅ | ❌ | ✅ | High |
| Resource-Based | O(n) | ✅ | ❌ | ✅ | High |

## Algorithm Selection Guide

### Choose Round Robin When:
- All servers have similar capabilities
- Request processing times are uniform
- You need simple, predictable distribution
- Development or testing environments

### Choose Least Connections When:
- Servers have different processing capabilities
- Request processing times vary significantly
- You need dynamic load distribution
- High-traffic applications

### Choose Weighted Round Robin When:
- Servers have different capacities
- You want to control traffic distribution
- You need predictable patterns
- Resource allocation is important

### Choose IP Hash When:
- Session persistence is required
- Applications maintain state on servers
- Client-specific caching is important
- You need deterministic routing

### Choose Random When:
- Simple load distribution is sufficient
- Session persistence isn't needed
- You want minimal overhead
- Testing or development environments

## Performance Considerations

### Algorithm Performance Impact

1. **Round Robin**: Minimal impact, constant time
2. **Least Connections**: Linear time, scales with server count
3. **Weighted Round Robin**: Constant time, but more complex logic
4. **IP Hash**: Constant time, hash computation overhead
5. **Random**: Constant time, random number generation overhead

### Optimization Strategies

1. **Caching**: Cache algorithm results for repeated requests
2. **Pre-computation**: Pre-compute server selections where possible
3. **Lazy Evaluation**: Only compute when needed
4. **Parallel Processing**: Use multiple goroutines for complex algorithms

## Chapter Summary

In this chapter, we've covered:

✅ **Load balancing algorithms** and their characteristics
✅ **Implementation examples** in Go
✅ **Algorithm comparison** and selection criteria
✅ **Performance considerations** and optimization
✅ **Real-world use cases** for each algorithm
✅ **Advanced algorithms** for specialized scenarios

## Exercises

### Exercise 1: Algorithm Implementation
Implement all five basic algorithms (Round Robin, Least Connections, Weighted Round Robin, IP Hash, Random) in your preferred programming language.

### Exercise 2: Algorithm Analysis
Create a simulation that compares the distribution patterns of different algorithms:
1. Generate 1000 requests
2. Apply each algorithm
3. Analyze the distribution fairness
4. Measure performance overhead

### Exercise 3: Custom Algorithm
Design and implement a custom load balancing algorithm that:
- Considers both server load and response time
- Provides session persistence for VIP clients
- Adapts weights dynamically based on server performance

### Exercise 4: Algorithm Selection
For each of these scenarios, choose the best algorithm and justify your choice:
1. A stateless REST API with uniform request processing
2. A stateful web application requiring session persistence
3. A file upload service with variable processing times
4. A real-time gaming server with global users

## Next Steps

In the next chapter, we'll explore the system architecture of load balancers, understanding how all the components work together to create a robust, scalable system.

**Next Chapter**: [Chapter 3: System Architecture](03-SYSTEM-ARCHITECTURE.md)
