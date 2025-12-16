.PHONY: help build run test clean docker-up docker-down migrate-up migrate-down sqlc

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	go build -o bin/server ./cmd/server

run: ## Run the application
	go run ./cmd/server/main.go

test: ## Run tests
	go test -v -cover ./...

clean: ## Clean build artifacts
	rm -rf bin/
	go clean

deps: ## Download dependencies
	go mod download
	go mod tidy

sqlc: ## Generate SQLC code
	sqlc generate

docker-up: ## Start Docker containers
	docker-compose up -d

docker-down: ## Stop Docker containers
	docker-compose down

docker-logs: ## View Docker logs
	docker-compose logs -f

docker-rebuild: ## Rebuild and restart Docker containers
	docker-compose up -d --build

db-shell: ## Connect to PostgreSQL shell
	docker exec -it user_api_postgres psql -U postgres -d userdb

migrate-up: ## Run database migrations
	@echo "Running migrations..."
	@docker exec -i user_api_postgres psql -U postgres -d userdb < db/migrations/001_create_users_table.up.sql
	@echo "Migrations completed"

migrate-down: ## Rollback database migrations
	@echo "Rolling back migrations..."
	@docker exec -i user_api_postgres psql -U postgres -d userdb < db/migrations/001_create_users_table.down.sql
	@echo "Rollback completed"

dev: docker-up ## Start development environment
	@echo "Waiting for database to be ready..."
	@sleep 3
	@make migrate-up
	@echo "Development environment ready!"
	@make run

lint: ## Run linter
	golangci-lint run

fmt: ## Format code
	go fmt ./...
	goimports -w .
