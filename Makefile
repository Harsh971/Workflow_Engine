.PHONY: help build run stop clean migrate-up migrate-down test docker-build docker-up docker-down

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	go build -o bin/api cmd/api/main.go

run: ## Run the application locally
	go run cmd/api/main.go

stop: ## Stop running containers
	docker-compose down

clean: ## Clean up binaries and volumes
	rm -rf bin/
	docker-compose down -v

migrate-up: ## Run database migrations up
	docker-compose exec postgres psql -U workflow_user -d workflow_engine -f /docker-entrypoint-initdb.d/001_init.up.sql

migrate-down: ## Run database migrations down
	docker-compose exec postgres psql -U workflow_user -d workflow_engine -f /docker-entrypoint-initdb.d/001_init.down.sql

test: ## Run tests
	go test -v -cover ./...

docker-build: ## Build Docker image
	docker-compose build

docker-up: ## Start all services with Docker Compose
	docker-compose up -d
	@echo "Waiting for services to be ready..."
	@sleep 5
	@echo "Services are running!"
	@echo "API: http://localhost:8080"
	@echo "Health: http://localhost:8080/api/v1/health"

docker-down: ## Stop all Docker services
	docker-compose down

docker-logs: ## Show Docker logs
	docker-compose logs -f app

docker-restart: docker-down docker-up ## Restart all Docker services

install-deps: ## Install Go dependencies
	go mod download
	go mod tidy

fmt: ## Format code
	go fmt ./...

lint: ## Run linter
	golangci-lint run

.DEFAULT_GOAL := help
