.PHONY: dev dev-services dev-stop build clean test swagger help

# Development commands
dev: ## Start development server with Air hot-reload
	@echo "🚀 Starting backend with hot-reload..."
	@air

services: ## Start infrastructure services (PostgreSQL + Kafka)
	@echo "🐳 Starting infrastructure services..."
	@cd .. && docker compose up -d

services-stop: ## Stop infrastructure services
	@echo "🛑 Stopping infrastructure services..."
	@cd .. && docker compose down

dev-full: services ## Start services and backend together
	@echo "🚀 Starting full development environment..."
	@echo "⏳ Waiting for services to be ready..."
	@sleep 5
	@air

# Build commands
build: ## Build the application
	@echo "🔨 Building backend..."
	@go build -o bin/backend .

clean: ## Clean build artifacts
	@echo "🧹 Cleaning..."
	@rm -rf bin/ tmp/ *.log

# Testing
test: ## Run tests
	@echo "🧪 Running tests..."
	@go test -v ./...

# Documentation
swagger: ## Generate Swagger documentation
	@echo "📚 Generating Swagger docs..."
	@swag init

# Database
db-migrate: ## Run database migrations (if needed)
	@echo "🗄️ Running database migrations..."
	@go run main.go migrate

# Utility
logs: ## Show service logs
	@cd .. && docker compose logs -f

status: ## Show service status
	@cd .. && docker compose ps

clean-all: clean ## Clean everything including Docker volumes
	@echo "🧹 Cleaning Docker volumes..."
	@cd .. && docker compose down -v

# Help
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'