#!/bin/bash

# Run script for the Budget Tracker backend

set -e

echo "Running Budget Tracker backend..."

# Get the script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

# Check if binary exists, if not build it
if [ ! -f "bin/budget-tracker" ]; then
    echo "Binary not found. Building..."
    ./scripts/build.sh
fi

# Run the application
echo "Starting application..."
./bin/budget-tracker
