.PHONY: help build run test clean migrate-up migrate-down deps docker-up docker-down

# Variables
APP_NAME := goproject
MAIN := cmd/main.go
MIGRATE := cmd/migrator/main.go

# Default target
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development targets
deps: ## Download Go dependencies
	go mod download
	go mod tidy

build: deps ## Build the application
	go build -o bin/server $(MAIN)
	go build -o bin/migrate $(MIGRATE)

run: ## Run the application
	go run $(MAIN) -server

run-migrate: ## Run the application with migrations
	go run $(MAIN) -migrate -server

# Database targets
db-up: ## Run database migrations
	go run $(MIGRATE) up

db-down: ## Rollback last migration
	go run $(MIGRATE) down

db-init: ## Initialize migration tables
	go run $(MIGRATE) init

db-status: ## Show migration status
	go run $(MIGRATE) status

# Docker targets
docker-up: ## Start MySQL container
	docker-compose up -d mysql

docker-down: ## Stop MySQL container
	docker-compose down

docker-logs: ## Show MySQL container logs
	docker-compose logs -f mysql

docker-up-all: ## Start all containers (including phpMyAdmin)
	docker-compose up -d

# Testing targets
test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Utility targets
clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean -cache

lint: ## Run linter
	golangci-lint run

fmt: ## Format code
	go fmt ./...

# Development workflow
dev-setup: ## Setup development environment
	cp .env.example .env
	$(MAKE) deps
	$(MAKE) docker-up
	sleep 10
	$(MAKE) db-init
	$(MAKE) db-up

dev-reset: ## Reset development environment
	$(MAKE) docker-down
	$(MAKE) docker-up
	sleep 10
	$(MAKE) db-init
	$(MAKE) db-up