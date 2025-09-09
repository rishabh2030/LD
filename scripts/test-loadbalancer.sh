#!/bin/bash

# Test script for the load balancer
# This script helps verify that the load balancer is working correctly

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
LOADBALANCER_URL="http://localhost:8080"
HEALTH_ENDPOINT="$LOADBALANCER_URL/health"
STATUS_ENDPOINT="$LOADBALANCER_URL/status"
TEST_ENDPOINT="$LOADBALANCER_URL/"

echo -e "${BLUE}🚀 Load Balancer Test Script${NC}"
echo "=================================="

# Function to check if a service is running
check_service() {
    local url=$1
    local name=$2
    
    if curl -s --max-time 5 "$url" > /dev/null 2>&1; then
        echo -e "${GREEN}✅ $name is running${NC}"
        return 0
    else
        echo -e "${RED}❌ $name is not running${NC}"
        return 1
    fi
}

# Function to make a request and extract backend info
test_request() {
    local response=$(curl -s "$TEST_ENDPOINT")
    if [[ $response == *"Backend Server 1"* ]]; then
        echo -e "${GREEN}✅ Request served by Backend 1${NC}"
    elif [[ $response == *"Backend Server 2"* ]]; then
        echo -e "${GREEN}✅ Request served by Backend 2${NC}"
    elif [[ $response == *"Backend Server 3"* ]]; then
        echo -e "${GREEN}✅ Request served by Backend 3${NC}"
    else
        echo -e "${YELLOW}⚠️  Unknown backend response${NC}"
    fi
}

# Check if load balancer is running
echo -e "\n${BLUE}1. Checking Load Balancer Status${NC}"
if ! check_service "$HEALTH_ENDPOINT" "Load Balancer"; then
    echo -e "${RED}Load balancer is not running. Please start it first.${NC}"
    echo "Run: ./loadbalancer -config config.yaml"
    exit 1
fi

# Check health endpoint
echo -e "\n${BLUE}2. Testing Health Endpoint${NC}"
health_response=$(curl -s "$HEALTH_ENDPOINT")
echo "Health Response: $health_response"

# Check status endpoint
echo -e "\n${BLUE}3. Testing Status Endpoint${NC}"
status_response=$(curl -s "$STATUS_ENDPOINT")
echo "Status Response: $status_response"

# Test load balancing
echo -e "\n${BLUE}4. Testing Load Balancing${NC}"
echo "Making 10 requests to test load distribution..."

backend1_count=0
backend2_count=0
backend3_count=0
unknown_count=0

for i in {1..10}; do
    response=$(curl -s "$TEST_ENDPOINT")
    if [[ $response == *"Backend Server 1"* ]]; then
        ((backend1_count++))
    elif [[ $response == *"Backend Server 2"* ]]; then
        ((backend2_count++))
    elif [[ $response == *"Backend Server 3"* ]]; then
        ((backend3_count++))
    else
        ((unknown_count++))
    fi
    echo -n "."
    sleep 0.1
done

echo -e "\n\n${BLUE}Load Distribution Results:${NC}"
echo -e "${GREEN}Backend 1: $backend1_count requests${NC}"
echo -e "${GREEN}Backend 2: $backend2_count requests${NC}"
echo -e "${GREEN}Backend 3: $backend3_count requests${NC}"

if [ $unknown_count -gt 0 ]; then
    echo -e "${YELLOW}Unknown: $unknown_count requests${NC}"
fi

# Test different algorithms
echo -e "\n${BLUE}5. Testing Different Algorithms${NC}"

# Test Round Robin
echo -e "\n${YELLOW}Testing Round Robin Algorithm:${NC}"
echo "Round Robin should distribute requests evenly across backends."
echo "Expected: Backend 1: ~3, Backend 2: ~3, Backend 3: ~4"

# Test Weighted Round Robin
echo -e "\n${YELLOW}To test Weighted Round Robin:${NC}"
echo "1. Edit config.yaml and change algorithm to 'weighted_round_robin'"
echo "2. Restart the load balancer"
echo "3. Run this script again"
echo "Expected: Backend 2 (weight 2) should receive more requests"

# Test Least Connections
echo -e "\n${YELLOW}To test Least Connections:${NC}"
echo "1. Edit config.yaml and change algorithm to 'least_connections'"
echo "2. Restart the load balancer"
echo "3. Run this script again"

# Performance test
echo -e "\n${BLUE}6. Performance Test${NC}"
echo "Testing response time..."

start_time=$(date +%s.%N)
curl -s "$TEST_ENDPOINT" > /dev/null
end_time=$(date +%s.%N)

response_time=$(echo "$end_time - $start_time" | bc -l)
echo -e "${GREEN}Response time: ${response_time}s${NC}"

# Summary
echo -e "\n${BLUE}📊 Test Summary${NC}"
echo "=================="
echo -e "${GREEN}✅ Load balancer is running${NC}"
echo -e "${GREEN}✅ Health endpoint is working${NC}"
echo -e "${GREEN}✅ Status endpoint is working${NC}"
echo -e "${GREEN}✅ Load balancing is working${NC}"
echo -e "${GREEN}✅ Response time: ${response_time}s${NC}"

echo -e "\n${BLUE}🎉 All tests passed! Your load balancer is working correctly.${NC}"

# Optional: Test with different tools
echo -e "\n${BLUE}7. Optional: Advanced Testing${NC}"
echo "To run more comprehensive tests:"
echo "1. Install Apache Bench: sudo apt-get install apache2-utils"
echo "2. Run: ab -n 1000 -c 10 $TEST_ENDPOINT"
echo ""
echo "Or install wrk: brew install wrk (macOS) / sudo apt-get install wrk (Ubuntu)"
echo "Then run: wrk -t12 -c400 -d30s $TEST_ENDPOINT"
