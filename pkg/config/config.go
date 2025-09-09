package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the load balancer configuration
type Config struct {
	Server       ServerConfig       `yaml:"server"`
	LoadBalancer LoadBalancerConfig `yaml:"load_balancer"`
	Backends     []BackendConfig    `yaml:"backends"`
	Logging      LoggingConfig      `yaml:"logging"`
	Monitoring   MonitoringConfig   `yaml:"monitoring"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

// LoadBalancerConfig represents load balancer configuration
type LoadBalancerConfig struct {
	Algorithm   string            `yaml:"algorithm"`
	HealthCheck HealthCheckConfig `yaml:"health_check"`
}

// HealthCheckConfig represents health check configuration
type HealthCheckConfig struct {
	Enabled        bool          `yaml:"enabled"`
	Interval       time.Duration `yaml:"interval"`
	Timeout        time.Duration `yaml:"timeout"`
	Path           string        `yaml:"path"`
	Method         string        `yaml:"method"`
	ExpectedStatus int           `yaml:"expected_status"`
}

// BackendConfig represents backend server configuration
type BackendConfig struct {
	Name           string `yaml:"name"`
	URL            string `yaml:"url"`
	Weight         int    `yaml:"weight"`
	MaxConnections int    `yaml:"max_connections"`
}

// LoggingConfig represents logging configuration
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

// MonitoringConfig represents monitoring configuration
type MonitoringConfig struct {
	Enabled     bool `yaml:"enabled"`
	MetricsPort int  `yaml:"metrics_port"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Set defaults
	config.setDefaults()

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// setDefaults sets default values for configuration
func (c *Config) setDefaults() {
	// Server defaults
	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}
	if c.Server.Host == "" {
		c.Server.Host = "0.0.0.0"
	}

	// Load balancer defaults
	if c.LoadBalancer.Algorithm == "" {
		c.LoadBalancer.Algorithm = "round_robin"
	}

	// Health check defaults
	if c.LoadBalancer.HealthCheck.Interval == 0 {
		c.LoadBalancer.HealthCheck.Interval = 30 * time.Second
	}
	if c.LoadBalancer.HealthCheck.Timeout == 0 {
		c.LoadBalancer.HealthCheck.Timeout = 5 * time.Second
	}
	if c.LoadBalancer.HealthCheck.Path == "" {
		c.LoadBalancer.HealthCheck.Path = "/health"
	}
	if c.LoadBalancer.HealthCheck.Method == "" {
		c.LoadBalancer.HealthCheck.Method = "GET"
	}
	if c.LoadBalancer.HealthCheck.ExpectedStatus == 0 {
		c.LoadBalancer.HealthCheck.ExpectedStatus = 200
	}

	// Backend defaults
	for i := range c.Backends {
		if c.Backends[i].Weight == 0 {
			c.Backends[i].Weight = 1
		}
		if c.Backends[i].MaxConnections == 0 {
			c.Backends[i].MaxConnections = 100
		}
	}

	// Logging defaults
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "json"
	}

	// Monitoring defaults
	if c.Monitoring.MetricsPort == 0 {
		c.Monitoring.MetricsPort = 9090
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// Validate server configuration
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	// Validate load balancer algorithm
	validAlgorithms := map[string]bool{
		"round_robin":          true,
		"least_connections":    true,
		"weighted_round_robin": true,
		"ip_hash":              true,
		"random":               true,
	}
	if !validAlgorithms[c.LoadBalancer.Algorithm] {
		return fmt.Errorf("invalid load balancing algorithm: %s", c.LoadBalancer.Algorithm)
	}

	// Validate backends
	if len(c.Backends) == 0 {
		return fmt.Errorf("no backends configured")
	}

	for i, backend := range c.Backends {
		if backend.Name == "" {
			return fmt.Errorf("backend %d: name is required", i)
		}
		if backend.URL == "" {
			return fmt.Errorf("backend %d: URL is required", i)
		}
		if backend.Weight < 1 {
			return fmt.Errorf("backend %d: weight must be at least 1", i)
		}
		if backend.MaxConnections < 1 {
			return fmt.Errorf("backend %d: max_connections must be at least 1", i)
		}
	}

	// Validate health check configuration
	if c.LoadBalancer.HealthCheck.Interval < time.Second {
		return fmt.Errorf("health check interval must be at least 1 second")
	}
	if c.LoadBalancer.HealthCheck.Timeout < time.Millisecond {
		return fmt.Errorf("health check timeout must be at least 1 millisecond")
	}

	return nil
}

// GetBackendURLs returns a slice of backend URLs
func (c *Config) GetBackendURLs() []string {
	urls := make([]string, len(c.Backends))
	for i, backend := range c.Backends {
		urls[i] = backend.URL
	}
	return urls
}

// GetBackendNames returns a slice of backend names
func (c *Config) GetBackendNames() []string {
	names := make([]string, len(c.Backends))
	for i, backend := range c.Backends {
		names[i] = backend.Name
	}
	return names
}
