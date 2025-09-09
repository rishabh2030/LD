package health

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/rishabh2030/loadbalancer/pkg/backend"
)

// HealthChecker manages health checks for backend servers
type HealthChecker struct {
	backends []*backend.Backend
	interval time.Duration
	timeout  time.Duration
	path     string
	client   *http.Client
	stopChan chan struct{}
	wg       sync.WaitGroup
	mu       sync.RWMutex
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(interval, timeout time.Duration, path string) *HealthChecker {
	return &HealthChecker{
		interval: interval,
		timeout:  timeout,
		path:     path,
		client: &http.Client{
			Timeout: timeout,
		},
		stopChan: make(chan struct{}),
	}
}

// SetBackends sets the backends to monitor
func (hc *HealthChecker) SetBackends(backends []*backend.Backend) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	hc.backends = backends
}

// Start begins health checking
func (hc *HealthChecker) Start() {
	hc.wg.Add(1)
	go func() {
		defer hc.wg.Done()
		ticker := time.NewTicker(hc.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				hc.checkAllBackends()
			case <-hc.stopChan:
				return
			}
		}
	}()
}

// Stop stops health checking
func (hc *HealthChecker) Stop() {
	close(hc.stopChan)
	hc.wg.Wait()
}

// checkAllBackends performs health checks on all backends
func (hc *HealthChecker) checkAllBackends() {
	hc.mu.RLock()
	backends := make([]*backend.Backend, len(hc.backends))
	copy(backends, hc.backends)
	hc.mu.RUnlock()

	for _, backend := range backends {
		go hc.checkBackend(backend)
	}
}

// checkBackend performs a health check on a single backend
func (hc *HealthChecker) checkBackend(backend *backend.Backend) {
	err := backend.HealthCheck(hc.path, hc.timeout)
	if err != nil {
		log.Printf("Health check failed for %s (%s): %v", backend.Name, backend.URL, err)
	} else {
		log.Printf("Health check passed for %s (%s)", backend.Name, backend.URL)
	}
}

// GetHealthyBackends returns only healthy backends
func (hc *HealthChecker) GetHealthyBackends() []*backend.Backend {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	var healthyBackends []*backend.Backend
	for _, backend := range hc.backends {
		if backend.IsHealthy() {
			healthyBackends = append(healthyBackends, backend)
		}
	}
	return healthyBackends
}

// GetBackendStats returns statistics for all backends
func (hc *HealthChecker) GetBackendStats() []map[string]interface{} {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	var stats []map[string]interface{}
	for _, backend := range hc.backends {
		stats = append(stats, backend.GetStats())
	}
	return stats
}
