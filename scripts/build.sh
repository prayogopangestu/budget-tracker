#!/bin/bash

# Build script for the Budget Tracker backend

set -e

echo "Building Budget Tracker backend..."

# Get the script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

# Build the application
echo "Building application..."
go build -o bin/budget-tracker ./cmd/api

echo "Build completed successfully!"
echo "Binary location: bin/budget-tracker"
