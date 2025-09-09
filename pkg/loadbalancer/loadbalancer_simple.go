package loadbalancer

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rishabh2030/loadbalancer/pkg/algorithm"
	"github.com/rishabh2030/loadbalancer/pkg/backend"
	"github.com/rishabh2030/loadbalancer/pkg/config"
	"github.com/rishabh2030/loadbalancer/pkg/health"
)

// LoadBalancer represents the main load balancer
type LoadBalancer struct {
	config        *config.Config
	algorithm     algorithm.Algorithm
	healthChecker *health.HealthChecker
	backends      []*backend.Backend
	startTime     time.Time
	totalRequests int64
	mu            sync.RWMutex
}

// NewLoadBalancer creates a new load balancer instance
func NewLoadBalancer(cfg *config.Config) *LoadBalancer {
	lb := &LoadBalancer{
		config:    cfg,
		startTime: time.Now(),
	}

	// Initialize backends
	lb.initializeBackends()

	// Initialize algorithm
	lb.algorithm = algorithm.AlgorithmFactory(cfg.LoadBalancer.Algorithm)
	lb.algorithm.SetBackends(lb.backends)

	// Initialize health checker
	if cfg.LoadBalancer.HealthCheck.Enabled {
		lb.healthChecker = health.NewHealthChecker(
			cfg.LoadBalancer.HealthCheck.Interval,
			cfg.LoadBalancer.HealthCheck.Timeout,
			cfg.LoadBalancer.HealthCheck.Path,
		)
		lb.healthChecker.SetBackends(lb.backends)
	}

	return lb
}

// initializeBackends creates backend instances from configuration
func (lb *LoadBalancer) initializeBackends() {
	lb.backends = make([]*backend.Backend, len(lb.config.Backends))
	for i, backendConfig := range lb.config.Backends {
		lb.backends[i] = backend.NewBackend(
			backendConfig.Name,
			backendConfig.URL,
			backendConfig.Weight,
			backendConfig.MaxConnections,
		)
	}
}

// Start starts the load balancer
func (lb *LoadBalancer) Start() error {
	// Start health checker
	if lb.healthChecker != nil {
		lb.healthChecker.Start()
	}

	// Start main server
	return lb.startServer()
}

// Stop stops the load balancer
func (lb *LoadBalancer) Stop() {
	if lb.healthChecker != nil {
		lb.healthChecker.Stop()
	}
}

// startServer starts the HTTP server
func (lb *LoadBalancer) startServer() error {
	mux := http.NewServeMux()

	// Main load balancer handler
	mux.HandleFunc("/", lb.handleRequest)

	// Management endpoints
	mux.HandleFunc("/health", lb.handleHealth)
	mux.HandleFunc("/status", lb.handleStatus)
	mux.HandleFunc("/reload", lb.handleReload)

	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", lb.config.Server.Host, lb.config.Server.Port),
		Handler: mux,
	}

	log.Printf("Load balancer starting on %s:%d", lb.config.Server.Host, lb.config.Server.Port)
	return server.ListenAndServe()
}

// handleRequest handles incoming HTTP requests
func (lb *LoadBalancer) handleRequest(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	atomic.AddInt64(&lb.totalRequests, 1)

	// Get client IP for IP hash algorithm
	clientIP := lb.getClientIP(r)

	// Select backend
	selectedBackend := lb.selectBackend(clientIP)
	if selectedBackend == nil {
		http.Error(w, "No healthy backends available", http.StatusServiceUnavailable)
		return
	}

	// Increment connection count
	selectedBackend.IncrementConnections()
	defer selectedBackend.DecrementConnections()

	// Increment request count
	selectedBackend.IncrementRequests()

	// Create reverse proxy
	proxy := lb.createReverseProxy(selectedBackend)

	// Serve request
	proxy.ServeHTTP(w, r)

	// Log request duration
	duration := time.Since(start)
	log.Printf("Request to %s completed in %v", selectedBackend.Name, duration)
}

// selectBackend selects a backend using the configured algorithm
func (lb *LoadBalancer) selectBackend(clientIP string) *backend.Backend {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	// For IP hash algorithm, we need the client IP
	if ipHash, ok := lb.algorithm.(*algorithm.IPHash); ok {
		return ipHash.NextBackendWithIP(clientIP)
	}

	return lb.algorithm.NextBackend()
}

// createReverseProxy creates a reverse proxy for the selected backend
func (lb *LoadBalancer) createReverseProxy(backend *backend.Backend) *httputil.ReverseProxy {
	target, _ := url.Parse(backend.URL)

	return &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.Header.Set("X-Forwarded-For", req.RemoteAddr)
			req.Header.Set("X-Forwarded-Host", req.Host)
			req.Header.Set("X-Forwarded-Proto", req.Proto)
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("Proxy error for %s: %v", backend.Name, err)
			http.Error(w, "Backend error", http.StatusBadGateway)
		},
	}
}

// getClientIP extracts the client IP from the request
func (lb *LoadBalancer) getClientIP(r *http.Request) string {
	// Check for X-Forwarded-For header
	if forwardedFor := r.Header.Get("X-Forwarded-For"); forwardedFor != "" {
		ips := strings.Split(forwardedFor, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check for X-Real-IP header
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}

	// Use remote address
	return r.RemoteAddr
}

// handleHealth handles health check requests
func (lb *LoadBalancer) handleHealth(w http.ResponseWriter, r *http.Request) {
	healthyBackends := 0
	lb.mu.RLock()
	for _, backend := range lb.backends {
		if backend.IsHealthy() {
			healthyBackends++
		}
	}
	lb.mu.RUnlock()

	status := "healthy"
	if healthyBackends == 0 {
		status = "unhealthy"
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	response := map[string]interface{}{
		"status":           status,
		"healthy_backends": healthyBackends,
		"total_backends":   len(lb.backends),
		"uptime":           time.Since(lb.startTime).String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleStatus handles status requests
func (lb *LoadBalancer) handleStatus(w http.ResponseWriter, r *http.Request) {
	lb.mu.RLock()
	backendStats := make([]map[string]interface{}, len(lb.backends))
	for i, backend := range lb.backends {
		backendStats[i] = backend.GetStats()
	}
	lb.mu.RUnlock()

	response := map[string]interface{}{
		"status":         "running",
		"uptime":         time.Since(lb.startTime).String(),
		"total_requests": atomic.LoadInt64(&lb.totalRequests),
		"algorithm":      lb.config.LoadBalancer.Algorithm,
		"backends":       backendStats,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleReload handles configuration reload requests
func (lb *LoadBalancer) handleReload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read new configuration from request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	// Parse new configuration
	var newConfig config.Config
	if err := json.Unmarshal(body, &newConfig); err != nil {
		http.Error(w, "Invalid configuration format", http.StatusBadRequest)
		return
	}

	// Validate new configuration
	if err := newConfig.Validate(); err != nil {
		http.Error(w, fmt.Sprintf("Invalid configuration: %v", err), http.StatusBadRequest)
		return
	}

	// Update configuration
	lb.mu.Lock()
	lb.config = &newConfig
	lb.mu.Unlock()

	// Reinitialize backends and algorithm
	lb.initializeBackends()
	lb.algorithm = algorithm.AlgorithmFactory(newConfig.LoadBalancer.Algorithm)
	lb.algorithm.SetBackends(lb.backends)

	if lb.healthChecker != nil {
		lb.healthChecker.SetBackends(lb.backends)
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Configuration reloaded successfully"))
}
