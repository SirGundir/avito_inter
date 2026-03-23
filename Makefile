.PHONY: help up down rebuild logs clean test seed lint fmt test-up test-down test-unit test-integration test-e2e test-load test-load-rps100 test-all swagger-gen

# Default target
.DEFAULT_GOAL := help

ifeq ($(OS),Windows_NT)
INTEGRATION_DB_ENV = set TEST_DB_HOST=localhost&& set TEST_DB_PORT=5433&& set TEST_DB_USER=postgres&& set TEST_DB_PASSWORD=postgres&& set TEST_DB_NAME=room_booking_test&&
E2E_BASE_URL_VALUE = $(if $(E2E_BASE_URL),$(E2E_BASE_URL),http://localhost:8081)
E2E_ENV = set E2E_BASE_URL=$(E2E_BASE_URL_VALUE)&&
endif

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

up: ## Start the application with all dependencies
	docker-compose up --build

down: ## Stop the application
	docker-compose down

rebuild: down up ## Rebuild and restart the application

logs: ## Show application logs
	docker-compose logs -f app

logs-db: ## Show database logs
	docker-compose logs -f postgres

clean: ## Remove all containers, volumes, and images
	docker-compose down -v --rmi all
	rm -f coverage.out

test: ## Run all tests
ifeq ($(OS),Windows_NT)
	@echo "Running tests without -race on Windows (race detector requires CGO)."
	go test ./... -v
else
	go test ./... -v -race
endif

test-coverage: ## Run tests with coverage report
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

test-unit: ## Run only unit tests
	go test ./tests/unit/... -v

test-integration: ## Run integration tests (expects test DB on localhost:5433)
ifeq ($(OS),Windows_NT)
	$(INTEGRATION_DB_ENV) go test ./tests/integrations/... -v
else
	TEST_DB_HOST=localhost TEST_DB_PORT=5433 TEST_DB_USER=postgres TEST_DB_PASSWORD=postgres TEST_DB_NAME=room_booking_test go test ./tests/integrations/... -v
endif

test-e2e: ## Run only E2E tests
ifeq ($(OS),Windows_NT)
	$(E2E_ENV) go test ./tests/e2e/... -v
else
	E2E_BASE_URL=$${E2E_BASE_URL:-http://localhost:8081} go test ./tests/e2e/... -v
endif

test-load: ## Run k6 load tests against test env
	go run ./scripts/load_runner

test-load-rps100: ## Run k6 in constant-arrival mode targeting ~100 RPS
	go run ./scripts/load_runner rps100

test-up: ## Start dedicated test environment from docker-compose.test.yaml
	docker compose -f docker-compose.test.yaml up -d --build

test-down: ## Stop dedicated test environment from docker-compose.test.yaml
	docker compose -f docker-compose.test.yaml down -v

test-all: ## Run unit + integration + e2e suites in dedicated test environment (cross-platform orchestrator)
	go run ./scripts/test_all.go

swagger-gen: ## Generate Swagger/OpenAPI from code annotations into docs/swagger
	go generate ./cmd/api

seed: ## Seed database with test data (requires running app)
	@echo "Seeding database with test data..."
	@./scripts/seed.sh || echo "Run 'make up' first"

lint: ## Run linter
	golangci-lint run

fmt: ## Format code
	gofmt -s -w .
	goimports -w .

mod: ## Download and tidy dependencies
	go mod download
	go mod tidy

build: ## Build the application binary
	go build -o bin/room-booking-service ./cmd/api

run: ## Run the application locally (requires PostgreSQL)
	go run ./cmd/api/main.go

docker-build: ## Build Docker image
	docker build -t room-booking-service:latest .

migrate-up: ## Run database migrations
	@echo "Migrations run automatically on startup"

db-shell: ## Open PostgreSQL shell
	docker-compose exec postgres psql -U postgres -d room_booking

db-reset: ## Reset database (WARNING: deletes all data)
	docker-compose down -v
	docker-compose up -d postgres
	@echo "Waiting for database to be ready..."
	@sleep 5
	docker-compose up -d app
