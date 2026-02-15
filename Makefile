.PHONY: help build run test clean docker-up docker-down docker-logs migrate

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	@echo "Building application..."
	@go build -o bin/api cmd/api/main.go
	@echo "Build complete: bin/api"

run: ## Run the application
	@echo "Running application..."
	@go run cmd/api/main.go

test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

docker-up: ## Start Docker services
	@echo "Starting Docker services..."
	@docker-compose up -d
	@echo "Services started"

docker-down: ## Stop Docker services
	@echo "Stopping Docker services..."
	@docker-compose down
	@echo "Services stopped"

docker-logs: ## Show Docker logs
	@docker-compose logs -f

docker-restart: ## Restart Docker services
	@echo "Restarting Docker services..."
	@docker-compose restart
	@echo "Services restarted"

migrate: ## Run database migrations
	@echo "Running migrations..."
	@docker-compose exec -T postgres psql -U budgettracker -d budgettracker < migrations/001_init_schema.sql
	@echo "Migrations complete"

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Code formatted"

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies downloaded"
