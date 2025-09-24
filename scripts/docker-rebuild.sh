#!/bin/bash

# =============================================================================
# Docker Rebuild Script for PayBender Backend
# Rebuilds and restarts the development environment
# =============================================================================

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Change to project root
cd "$(dirname "$0")/.."

print_status "Starting Docker rebuild process..."

# Stop existing containers
print_status "Stopping existing containers..."
docker-compose -f deployments/docker/docker-compose.yml down

# Remove existing images (optional, uncomment if needed)
# print_status "Removing existing images..."
# docker-compose -f deployments/docker/docker-compose.yml down --rmi all

# Clean up volumes (optional, uncomment if needed)
# print_warning "Cleaning up volumes..."
# docker volume prune -f

# Rebuild images
print_status "Rebuilding Docker images..."
docker-compose -f deployments/docker/docker-compose.yml build --no-cache paybender-api

# Start services
print_status "Starting services..."
docker-compose -f deployments/docker/docker-compose.yml up -d

# Wait for services to be ready
print_status "Waiting for services to be ready..."
sleep 10

# Check service health
print_status "Checking service health..."
docker-compose -f deployments/docker/docker-compose.yml ps

# Show logs
print_status "Showing recent logs..."
docker-compose -f deployments/docker/docker-compose.yml logs --tail=50 paybender-api

print_success "Docker rebuild completed successfully!"
print_status "API should be available at: http://localhost:8080"
print_status "Swagger UI should be available at: http://localhost:8080/swagger/index.html"
print_status "To follow logs: docker-compose -f deployments/docker/docker-compose.yml logs -f paybender-api"