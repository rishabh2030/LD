package backend

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Backend represents a backend server
type Backend struct {
	Name              string
	URL               string
	Weight            int
	MaxConnections    int
	ActiveConnections int64
	TotalRequests     int64
	Health            int32 // 1 for healthy, 0 for unhealthy
	LastCheck         time.Time
	mu                sync.RWMutex
	client            *http.Client
}

// NewBackend creates a new backend instance
func NewBackend(name, url string, weight, maxConnections int) *Backend {
	return &Backend{
		Name:           name,
		URL:            url,
		Weight:         weight,
		MaxConnections: maxConnections,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// IsHealthy returns true if the backend is healthy
func (b *Backend) IsHealthy() bool {
	return atomic.LoadInt32(&b.Health) == 1
}

// SetHealthy marks the backend as healthy
func (b *Backend) SetHealthy() {
	atomic.StoreInt32(&b.Health, 1)
	b.mu.Lock()
	b.LastCheck = time.Now()
	b.mu.Unlock()
}

// SetUnhealthy marks the backend as unhealthy
func (b *Backend) SetUnhealthy() {
	atomic.StoreInt32(&b.Health, 0)
	b.mu.Lock()
	b.LastCheck = time.Now()
	b.mu.Unlock()
}

// IncrementConnections increments the active connection count
func (b *Backend) IncrementConnections() {
	atomic.AddInt64(&b.ActiveConnections, 1)
}

// DecrementConnections decrements the active connection count
func (b *Backend) DecrementConnections() {
	atomic.AddInt64(&b.ActiveConnections, -1)
}

// IncrementRequests increments the total request count
func (b *Backend) IncrementRequests() {
	atomic.AddInt64(&b.TotalRequests, 1)
}

// CanAcceptConnection checks if the backend can accept a new connection
func (b *Backend) CanAcceptConnection() bool {
	return b.IsHealthy() && atomic.LoadInt64(&b.ActiveConnections) < int64(b.MaxConnections)
}

// GetStats returns backend statistics
func (b *Backend) GetStats() map[string]interface{} {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return map[string]interface{}{
		"name":               b.Name,
		"url":                b.URL,
		"health":             b.IsHealthy(),
		"active_connections": atomic.LoadInt64(&b.ActiveConnections),
		"total_requests":     atomic.LoadInt64(&b.TotalRequests),
		"last_check":         b.LastCheck,
		"weight":             b.Weight,
		"max_connections":    b.MaxConnections,
	}
}

// HealthCheck performs a health check on the backend
func (b *Backend) HealthCheck(path string, timeout time.Duration) error {
	url := fmt.Sprintf("%s%s", b.URL, path)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		b.SetHealthy()
		return nil
	}

	b.SetUnhealthy()
	return fmt.Errorf("unhealthy status code: %d", resp.StatusCode)
}
