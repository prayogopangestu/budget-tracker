#!/bin/bash

# Test script for the Budget Tracker backend

set -e

echo "Running tests for Budget Tracker backend..."

# Get the script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

# Run unit tests
echo "Running unit tests..."
go test -v ./... -short

# Run integration tests (if any)
echo "Running integration tests..."
go test -v ./tests/integration/... -tags=integration

echo "All tests completed successfully!"
