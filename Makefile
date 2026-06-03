.PHONY: dev prod build migrate seed clean install help

# Variables
APP_NAME=wecomerz-be
CMD_PATH=cmd/api/main.go
BUILD_DIR=build
BINARY_NAME=$(APP_NAME)

# Environment
ENV_DEV=development
ENV_PROD=production

# Colors for output
BLUE=\033[0;34m
GREEN=\033[0;32m
RED=\033[0;31m
NC=\033[0m # No Color

help: ## Show this help message
	@echo "$(BLUE)Available commands:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2}'

install: ## Install dependencies
	@echo "$(BLUE)Installing dependencies...$(NC)"
	go mod download
	go mod tidy
	@echo "$(GREEN)✓ Dependencies installed$(NC)"

dev: ## Run development server with hot reload (uses .env.development)
	@echo "$(BLUE)Running development server...$(NC)"
	go run $(CMD_PATH) $(ENV_DEV)

prod: ## Run production server (uses .env.production)
	@echo "$(BLUE)Running production server...$(NC)"
	go run $(CMD_PATH) $(ENV_PROD)

build: ## Build the application for production (uses .env.production)
	@echo "$(BLUE)Building application for production...$(NC)"
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags=production -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/api
	@echo "$(GREEN)✓ Build completed: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

build-mac: ## Build the application for macOS
	@echo "$(BLUE)Building application for macOS...$(NC)"
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME)-mac-amd64 $(CMD_PATH)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME)-mac-arm64 $(CMD_PATH)
	@echo "$(GREEN)✓ Build completed for macOS$(NC)"

build-windows: ## Build the application for Windows
	@echo "$(BLUE)Building application for Windows...$(NC)"
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME).exe $(CMD_PATH)
	@echo "$(GREEN)✓ Build completed: $(BUILD_DIR)/$(BINARY_NAME).exe$(NC)"

build-all: build-mac build-windows ## Build for all platforms
	@echo "$(GREEN)✓ All builds completed$(NC)"

migrate: ## Run database migrations
	@echo "$(BLUE)Running database migrations...$(NC)"
	@echo "$(RED)⚠ Migration command not yet implemented$(NC)"
	@echo "Create a migrate command in cmd/migrate/main.go"

migrate-create: ## Create a new migration file
	@echo "$(BLUE)Creating new migration...$(NC)"
	@echo "$(RED)⚠ Migration creation command not yet implemented$(NC)"
	@echo "Install golang-migrate or create custom migration tool"

seed: ## Run database seeders
	@echo "$(BLUE)Running database seeders...$(NC)"
	@echo "$(RED)⚠ Seeder command not yet implemented$(NC)"
	@echo "Create a seed command in cmd/seed/main.go"

migrate-up: migrate ## Alias for migrate
migrate-down: ## Rollback migrations
	@echo "$(BLUE)Rolling back migrations...$(NC)"
	@echo "$(RED)⚠ Migration rollback command not yet implemented$(NC)"

clean: ## Clean build artifacts
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	rm -rf $(BUILD_DIR)
	@echo "$(GREEN)✓ Clean completed$(NC)"

test: ## Run tests
	@echo "$(BLUE)Running tests...$(NC)"
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "$(BLUE)Running tests with coverage...$(NC)"
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ Coverage report generated: coverage.html$(NC)"

lint: ## Run linter
	@echo "$(BLUE)Running linter...$(NC)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "$(RED)⚠ golangci-lint not installed. Install it from https://golangci-lint.run/$(NC)"; \
	fi

fmt: ## Format code
	@echo "$(BLUE)Formatting code...$(NC)"
	go fmt ./...
	@echo "$(GREEN)✓ Code formatted$(NC)"

run: dev ## Alias for dev

.DEFAULT_GOAL := help