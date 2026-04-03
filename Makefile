.PHONY: help deps run-dev run-prod build test clean fmt lint swagger migrate-up migrate-down migrate-fresh seed migrate-seed docker-build docker-run

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?##/ {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST) | column -t -s ' '

deps: ## Download all dependencies
	go mod download
	go mod tidy

run-dev: ## Run in development mode
	@echo "Running in development mode..."
	APP_ENV=development go run cmd/server/main.go

run-prod: ## Run in production mode
	@echo "Running in production mode..."
	APP_ENV=production go run cmd/server/main.go

build: ## Build application binary
	@echo "Building application..."
	go build -o bin/server cmd/server/main.go

build-linux: ## Build for Linux
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o bin/server-linux cmd/server/main.go

build-mac: ## Build for macOS
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -o bin/server-mac cmd/server/main.go

build-win: ## Build for Windows
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -o bin/server.exe cmd/server/main.go

test: ## Run all tests
	go test -v ./...

test-coverage: ## Run tests with coverage report
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html

fmt: ## Format code
	go fmt ./...

lint: ## Run golangci-lint (requires golangci-lint installed)
	@echo "Running linter..."
	golangci-lint run

check: ## Run all code quality checks (fmt, lint, test)
	@echo "Running code quality checks..."
	@$(MAKE) fmt
	@$(MAKE) lint
	@$(MAKE) test

swagger: ## Generate Swagger documentation
	@echo "Generating Swagger documentation..."
	@APP_ENV=development swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal
	@echo "Swagger documentation generated successfully!"
	@echo "Access it at: http://localhost:5000/swagger/index.html"

install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

env: ## Create .env.development from .env.example
	@echo "Creating .env.development from .env.example..."
	cp .env.example .env.development
	@echo "Please edit .env.development with your configuration"

env-info: ## Show current environment configuration
	@if [ -f .env ]; then \
		echo "Current .env configuration:"; \
		cat .env | grep -v "PASSWORD"; \
	else \
		echo "No .env file found. Run 'make env' to create one."; \
	fi

# Database Commands
# Note: This is a basic implementation. For production, use golang-migrate or similar tools.

migrate-up: ## Run all database migrations
	@echo "Running database migrations..."
	@go run cmd/migrate/main.go -action up

migrate-down: ## Rollback last migration
	@echo "Rolling back last migration..."
	@go run cmd/migrate/main.go -action down

migrate-fresh: ## Drop all tables and run fresh migrations
	@echo "Running fresh migrations..."
	@echo "Warning: This will delete all data!"
	@echo "Rolling back all migrations..."
	@$(MAKE) migrate-down || true
	@$(MAKE) migrate-up

seed: ## Run database seeders
	@echo "Running database seeders..."
	@go run seeders/user_seeder.go

migrate-seed: ## Run migrations AND seeders
	@$(MAKE) migrate-up
	@$(MAKE) seed

# Docker Commands (Optional)

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t wekomerz-backend:latest .

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	docker run -p 8080:8080 --env-file .env wekomerz-backend:latest

docker-compose-up: ## Start Docker Compose
	@echo "Starting Docker Compose..."
	docker-compose up -d

docker-compose-down: ## Stop Docker Compose
	@echo "Stopping Docker Compose..."
	docker-compose down