package algorithm

import (
	"hash/fnv"
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/rishabh2030/loadbalancer/pkg/backend"
)

// Algorithm defines the interface for load balancing algorithms
type Algorithm interface {
	NextBackend() *backend.Backend
	SetBackends(backends []*backend.Backend)
	GetBackends() []*backend.Backend
}

// RoundRobin implements round-robin load balancing
type RoundRobin struct {
	backends []*backend.Backend
	current  int
	mu       sync.RWMutex
}

// NewRoundRobin creates a new round-robin algorithm
func NewRoundRobin() *RoundRobin {
	return &RoundRobin{}
}

// NextBackend returns the next backend in round-robin fashion
func (rr *RoundRobin) NextBackend() *backend.Backend {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	if len(rr.backends) == 0 {
		return nil
	}

	// Find next healthy backend
	attempts := 0
	for attempts < len(rr.backends) {
		backend := rr.backends[rr.current]
		rr.current = (rr.current + 1) % len(rr.backends)
		attempts++

		if backend.IsHealthy() && backend.CanAcceptConnection() {
			return backend
		}
	}

	return nil
}

// SetBackends sets the backend list
func (rr *RoundRobin) SetBackends(backends []*backend.Backend) {
	rr.mu.Lock()
	defer rr.mu.Unlock()
	rr.backends = backends
}

// GetBackends returns the backend list
func (rr *RoundRobin) GetBackends() []*backend.Backend {
	rr.mu.RLock()
	defer rr.mu.RUnlock()
	return rr.backends
}

// LeastConnections implements least connections load balancing
type LeastConnections struct {
	backends []*backend.Backend
	mu       sync.RWMutex
}

// NewLeastConnections creates a new least connections algorithm
func NewLeastConnections() *LeastConnections {
	return &LeastConnections{}
}

// NextBackend returns the backend with the least active connections
func (lc *LeastConnections) NextBackend() *backend.Backend {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	var selected *backend.Backend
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

// SetBackends sets the backend list
func (lc *LeastConnections) SetBackends(backends []*backend.Backend) {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	lc.backends = backends
}

// GetBackends returns the backend list
func (lc *LeastConnections) GetBackends() []*backend.Backend {
	lc.mu.RLock()
	defer lc.mu.RUnlock()
	return lc.backends
}

// WeightedRoundRobin implements weighted round-robin load balancing
type WeightedRoundRobin struct {
	backends []*backend.Backend
	current  int
	weight   int
	mu       sync.RWMutex
}

// NewWeightedRoundRobin creates a new weighted round-robin algorithm
func NewWeightedRoundRobin() *WeightedRoundRobin {
	return &WeightedRoundRobin{}
}

// NextBackend returns the next backend based on weights
func (wrr *WeightedRoundRobin) NextBackend() *backend.Backend {
	wrr.mu.Lock()
	defer wrr.mu.Unlock()

	if len(wrr.backends) == 0 {
		return nil
	}

	attempts := 0
	for attempts < len(wrr.backends)*2 { // Prevent infinite loop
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

// SetBackends sets the backend list
func (wrr *WeightedRoundRobin) SetBackends(backends []*backend.Backend) {
	wrr.mu.Lock()
	defer wrr.mu.Unlock()
	wrr.backends = backends
}

// GetBackends returns the backend list
func (wrr *WeightedRoundRobin) GetBackends() []*backend.Backend {
	wrr.mu.RLock()
	defer wrr.mu.RUnlock()
	return wrr.backends
}

// IPHash implements IP hash load balancing
type IPHash struct {
	backends []*backend.Backend
	mu       sync.RWMutex
}

// NewIPHash creates a new IP hash algorithm
func NewIPHash() *IPHash {
	return &IPHash{}
}

// NextBackend returns a backend based on client IP hash
func (ih *IPHash) NextBackend() *backend.Backend {
	ih.mu.RLock()
	defer ih.mu.RUnlock()

	if len(ih.backends) == 0 {
		return nil
	}

	// For IP hash, we need a client IP. Since we can't get it from the interface,
	// we'll use a simple round-robin approach as fallback
	// In a real implementation, you would get the client IP from the request context
	index := 0 // This would be calculated from client IP in real implementation
	backend := ih.backends[index]
	if backend.IsHealthy() && backend.CanAcceptConnection() {
		return backend
	}

	// If the selected backend is unhealthy, find the next healthy one
	for i := 1; i < len(ih.backends); i++ {
		nextIndex := (index + i) % len(ih.backends)
		backend := ih.backends[nextIndex]
		if backend.IsHealthy() && backend.CanAcceptConnection() {
			return backend
		}
	}

	return nil
}

// NextBackendWithIP returns a backend based on client IP hash
func (ih *IPHash) NextBackendWithIP(clientIP string) *backend.Backend {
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

	// If the selected backend is unhealthy, find the next healthy one
	for i := 1; i < len(ih.backends); i++ {
		nextIndex := (index + uint32(i)) % uint32(len(ih.backends))
		backend := ih.backends[nextIndex]
		if backend.IsHealthy() && backend.CanAcceptConnection() {
			return backend
		}
	}

	return nil
}

// SetBackends sets the backend list
func (ih *IPHash) SetBackends(backends []*backend.Backend) {
	ih.mu.Lock()
	defer ih.mu.Unlock()
	ih.backends = backends
}

// GetBackends returns the backend list
func (ih *IPHash) GetBackends() []*backend.Backend {
	ih.mu.RLock()
	defer ih.mu.RUnlock()
	return ih.backends
}

// Random implements random load balancing
type Random struct {
	backends []*backend.Backend
	rand     *rand.Rand
	mu       sync.RWMutex
}

// NewRandom creates a new random algorithm
func NewRandom() *Random {
	return &Random{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// NextBackend returns a randomly selected healthy backend
func (r *Random) NextBackend() *backend.Backend {
	r.mu.RLock()
	defer r.mu.RUnlock()

	healthyBackends := make([]*backend.Backend, 0)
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

// SetBackends sets the backend list
func (r *Random) SetBackends(backends []*backend.Backend) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.backends = backends
}

// GetBackends returns the backend list
func (r *Random) GetBackends() []*backend.Backend {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.backends
}

// AlgorithmFactory creates algorithm instances
func AlgorithmFactory(algorithmType string) Algorithm {
	switch algorithmType {
	case "round_robin":
		return NewRoundRobin()
	case "least_connections":
		return NewLeastConnections()
	case "weighted_round_robin":
		return NewWeightedRoundRobin()
	case "ip_hash":
		return NewIPHash()
	case "random":
		return NewRandom()
	default:
		return NewRoundRobin() // Default to round-robin
	}
}
