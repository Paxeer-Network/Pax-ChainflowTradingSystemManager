.PHONY: help build test clean run migrate-up migrate-down docker-build docker-run proto lint

# Variables
APP_NAME=systemmanager
GRPC_PORT=9000
REST_PORT=8000
POSTGRES_URL=postgresql://postgres:postgres@localhost:5432/chainflow_system_manager?sslmode=disable
REDIS_URL=redis://localhost:6379/0

help: ## Display this help message
	@echo "ChainFlow-v2 SystemManager - Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the gRPC and REST servers
	@echo "Building SystemManager..."
	@mkdir -p build
	@go build -o build/grpc-server ./cmd/grpc
	@go build -o build/rest-server ./cmd/rest
	@go build -o build/migrate ./cmd/migrate
	@echo "✅ Build complete:"
	@echo "   - build/grpc-server"
	@echo "   - build/rest-server"
	@echo "   - build/migrate"

build-grpc: ## Build only the gRPC server
	@echo "Building gRPC server..."
	@mkdir -p build
	@go build -o build/grpc-server ./cmd/grpc
	@echo "✅ build/grpc-server"

build-rest: ## Build only the REST server
	@echo "Building REST server..."
	@mkdir -p build
	@go build -o build/rest-server ./cmd/rest
	@echo "✅ build/rest-server"

test: ## Run all tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-integration: ## Run integration tests only
	@echo "Running integration tests..."
	@go test -v -tags=integration ./test/integration/...

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf build/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

run-grpc: ## Run the gRPC server
	@echo "Starting gRPC server on :$(GRPC_PORT)..."
	@go run ./cmd/grpc

run-rest: ## Run the REST API server
	@echo "Starting REST API server on :$(REST_PORT)..."
	@go run ./cmd/rest

migrate-up: ## Run database migrations up
	@echo "Running migrations up..."
	@./scripts/migrate.sh up

migrate-down: ## Rollback last migration
	@echo "Rolling back migration..."
	@./scripts/migrate.sh down

migrate-reset: ## Drop all tables and re-run migrations
	@./scripts/migrate.sh reset

migrate-status: ## Show database migration status
	@./scripts/migrate.sh status

migrate-create: ## Create a new migration (usage: make migrate-create name=add_users_table)
	@if [ -z "$(name)" ]; then \
		echo "Error: name parameter required. Usage: make migrate-create name=your_migration_name"; \
		exit 1; \
	fi
	@migrate create -ext sql -dir migrations -seq $(name)
	@echo "Migration created in migrations/"

proto: ## Generate gRPC code from proto files
	@echo "Generating protobuf code..."
	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/*.proto
	@echo "Protobuf generation complete"

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run ./...

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@goimports -w .

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

docker-build: ## Build Docker images
	@echo "Building Docker images..."
	@docker build -t chainflow/systemmanager-grpc:latest -f deployments/grpc.Dockerfile .
	@docker build -t chainflow/systemmanager-rest:latest -f deployments/rest.Dockerfile .

docker-run: ## Run with Docker Compose
	@echo "Starting services with Docker Compose..."
	@docker-compose -f deployments/docker-compose.yml up -d

docker-stop: ## Stop Docker Compose services
	@echo "Stopping services..."
	@docker-compose -f deployments/docker-compose.yml down

.DEFAULT_GOAL := help
