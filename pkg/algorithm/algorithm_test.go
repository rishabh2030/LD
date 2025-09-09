package algorithm

import (
	"testing"

	"github.com/rishabh2030/loadbalancer/pkg/backend"
)

func createTestBackends() []*backend.Backend {
	return []*backend.Backend{
		backend.NewBackend("backend-1", "http://localhost:8001", 1, 100),
		backend.NewBackend("backend-2", "http://localhost:8002", 2, 100),
		backend.NewBackend("backend-3", "http://localhost:8003", 1, 100),
	}
}

func TestRoundRobin(t *testing.T) {
	rr := NewRoundRobin()
	backends := createTestBackends()

	// Set all backends as healthy
	for _, b := range backends {
		b.SetHealthy()
	}

	rr.SetBackends(backends)

	// Test round-robin distribution
	selected1 := rr.NextBackend()
	selected2 := rr.NextBackend()
	selected3 := rr.NextBackend()
	selected4 := rr.NextBackend()

	if selected1 == nil || selected2 == nil || selected3 == nil || selected4 == nil {
		t.Error("RoundRobin should always return a backend when healthy backends are available")
	}

	// The fourth request should cycle back to the first backend
	if selected4.Name != selected1.Name {
		t.Errorf("Expected round-robin to cycle back to first backend, got %s", selected4.Name)
	}
}

func TestLeastConnections(t *testing.T) {
	lc := NewLeastConnections()
	backends := createTestBackends()

	// Set all backends as healthy
	for _, b := range backends {
		b.SetHealthy()
	}

	lc.SetBackends(backends)

	// Simulate different connection counts
	backends[0].IncrementConnections()
	backends[0].IncrementConnections() // 2 connections
	backends[1].IncrementConnections() // 1 connection
	// backend-3 has 0 connections

	selected := lc.NextBackend()
	if selected == nil {
		t.Error("LeastConnections should return a backend when healthy backends are available")
	}

	// Should select the backend with least connections (backend-3)
	if selected.Name != "backend-3" {
		t.Errorf("Expected backend-3 (least connections), got %s", selected.Name)
	}
}

func TestWeightedRoundRobin(t *testing.T) {
	wrr := NewWeightedRoundRobin()
	backends := createTestBackends()

	// Set all backends as healthy
	for _, b := range backends {
		b.SetHealthy()
	}

	wrr.SetBackends(backends)

	// Test weighted distribution
	// backend-1: weight 1, backend-2: weight 2, backend-3: weight 1
	// Expected pattern: backend-1, backend-2, backend-2, backend-3, backend-1, backend-2, backend-2, backend-3, ...

	selected1 := wrr.NextBackend() // Should be backend-1
	selected2 := wrr.NextBackend() // Should be backend-2
	selected3 := wrr.NextBackend() // Should be backend-2 (weight 2)
	selected4 := wrr.NextBackend() // Should be backend-3

	if selected1 == nil || selected2 == nil || selected3 == nil || selected4 == nil {
		t.Error("WeightedRoundRobin should always return a backend when healthy backends are available")
	}

	if selected1.Name != "backend-1" {
		t.Errorf("Expected backend-1, got %s", selected1.Name)
	}
	if selected2.Name != "backend-2" {
		t.Errorf("Expected backend-2, got %s", selected2.Name)
	}
	if selected3.Name != "backend-2" {
		t.Errorf("Expected backend-2 (weight 2), got %s", selected3.Name)
	}
	if selected4.Name != "backend-3" {
		t.Errorf("Expected backend-3, got %s", selected4.Name)
	}
}

func TestIPHash(t *testing.T) {
	ih := NewIPHash()
	backends := createTestBackends()

	// Set all backends as healthy
	for _, b := range backends {
		b.SetHealthy()
	}

	ih.SetBackends(backends)

	// Test IP hash consistency
	clientIP1 := "192.168.1.100"
	clientIP2 := "192.168.1.101"

	selected1a := ih.NextBackendWithIP(clientIP1)
	selected1b := ih.NextBackendWithIP(clientIP1)
	selected2 := ih.NextBackendWithIP(clientIP2)

	if selected1a == nil || selected1b == nil || selected2 == nil {
		t.Error("IPHash should always return a backend when healthy backends are available")
	}

	// Same IP should always hash to same backend
	if selected1a.Name != selected1b.Name {
		t.Errorf("IPHash should be consistent for same IP, got %s and %s", selected1a.Name, selected1b.Name)
	}
}

func TestRandom(t *testing.T) {
	r := NewRandom()
	backends := createTestBackends()

	// Set all backends as healthy
	for _, b := range backends {
		b.SetHealthy()
	}

	r.SetBackends(backends)

	// Test random selection
	selected1 := r.NextBackend()
	selected2 := r.NextBackend()
	selected3 := r.NextBackend()

	if selected1 == nil || selected2 == nil || selected3 == nil {
		t.Error("Random should always return a backend when healthy backends are available")
	}

	// All selections should be from the available backends
	validBackends := map[string]bool{
		"backend-1": true,
		"backend-2": true,
		"backend-3": true,
	}

	if !validBackends[selected1.Name] {
		t.Errorf("Invalid backend selected: %s", selected1.Name)
	}
	if !validBackends[selected2.Name] {
		t.Errorf("Invalid backend selected: %s", selected2.Name)
	}
	if !validBackends[selected3.Name] {
		t.Errorf("Invalid backend selected: %s", selected3.Name)
	}
}

func TestAlgorithmFactory(t *testing.T) {
	tests := []struct {
		name     string
		algoType string
	}{
		{"round_robin", "round_robin"},
		{"least_connections", "least_connections"},
		{"weighted_round_robin", "weighted_round_robin"},
		{"ip_hash", "ip_hash"},
		{"random", "random"},
		{"unknown", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			algo := AlgorithmFactory(tt.algoType)
			if algo == nil {
				t.Error("AlgorithmFactory should never return nil")
			}
		})
	}
}

func TestUnhealthyBackends(t *testing.T) {
	rr := NewRoundRobin()
	backends := createTestBackends()

	// Set only one backend as healthy
	backends[0].SetHealthy()
	backends[1].SetUnhealthy()
	backends[2].SetUnhealthy()

	rr.SetBackends(backends)

	// Should always return the healthy backend
	for i := 0; i < 5; i++ {
		selected := rr.NextBackend()
		if selected == nil {
			t.Error("Should return healthy backend even when others are unhealthy")
		}
		if selected.Name != "backend-1" {
			t.Errorf("Expected backend-1, got %s", selected.Name)
		}
	}
}

func TestNoHealthyBackends(t *testing.T) {
	rr := NewRoundRobin()
	backends := createTestBackends()

	// Set all backends as unhealthy
	for _, b := range backends {
		b.SetUnhealthy()
	}

	rr.SetBackends(backends)

	// Should return nil when no healthy backends
	selected := rr.NextBackend()
	if selected != nil {
		t.Error("Should return nil when no healthy backends are available")
	}
}
