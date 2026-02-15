#!/bin/bash

# Docker build script for the Budget Tracker backend

set -e

echo "Building Docker image for Budget Tracker backend..."

# Get the script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

# Build the Docker image
echo "Building Docker image..."
docker build -t budget-tracker:latest -f deployments/Dockerfile .

echo "Docker image built successfully!"
echo "Image name: budget-tracker:latest"
echo ""
echo "To run the container, use:"
echo "  docker run -p 8080:8080 --env-file .env budget-tracker:latest"
