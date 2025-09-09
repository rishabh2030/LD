package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/rishabh2030/loadbalancer/pkg/config"
	"github.com/rishabh2030/loadbalancer/pkg/loadbalancer"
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

	// Create load balancer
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
	log.Printf("Starting load balancer with algorithm: %s", cfg.LoadBalancer.Algorithm)
	if err := lb.Start(); err != nil {
		log.Fatalf("Failed to start load balancer: %v", err)
	}
}
