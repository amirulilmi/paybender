# =============================================================================
# Golang DevLab Boilerplate - Production-Grade Makefile
# =============================================================================

# Project Configuration
PROJECT_NAME := golang-devlab-boilerplate
APP_NAME := golang-devlab-app
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "v0.1.0")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
GIT_BRANCH := $(shell git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "unknown")

# Go Configuration
GO_VERSION := 1.21
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)
GO_BUILD_FLAGS := -ldflags="-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT) -X main.GitBranch=$(GIT_BRANCH) -w -s"
GO_TEST_FLAGS := -v -race -coverprofile=coverage.out -covermode=atomic

# Directories
BIN_DIR := bin
BUILD_DIR := build
CMD_DIR := cmd
INTERNAL_DIR := internal
PKG_DIR := pkg
TEST_DIR := tests
MIGRATION_DIR := migrations
DOCS_DIR := docs
SCRIPTS_DIR := scripts

# Docker Configuration
DOCKER_REGISTRY := docker.io
DOCKER_NAMESPACE := golang-devlab
DOCKER_IMAGE := $(DOCKER_REGISTRY)/$(DOCKER_NAMESPACE)/$(APP_NAME)
DOCKER_TAG := $(VERSION)
DOCKER_LATEST_TAG := latest
DOCKERFILE := Dockerfile
DOCKER_COMPOSE_FILE := docker-compose.yml
DOCKER_COMPOSE_DEV_FILE := docker-compose.dev.yml

# Database Configuration
DB_HOST := localhost
DB_PORT := 5432
DB_NAME := paybender_dev
DB_USER := paybender
DB_PASSWORD := paybender_secret
DB_SSL_MODE := disable
DB_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL_MODE)

# Test Database Configuration
TEST_DB_NAME := golang_devlab_test_db
TEST_DB_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(TEST_DB_NAME)?sslmode=$(DB_SSL_MODE)

# Tools
GOLANGCI_LINT_VERSION := v1.55.2
MIGRATE_VERSION := v4.16.2
WIRE_VERSION := v0.5.0
MOCKERY_VERSION := v2.36.1
SWAG_VERSION := v1.16.2

# Colors for output
RED := \033[31m
GREEN := \033[32m
YELLOW := \033[33m
BLUE := \033[34m
MAGENTA := \033[35m
CYAN := \033[36m
WHITE := \033[37m
RESET := \033[0m

# Default target
.DEFAULT_GOAL := help

# =============================================================================
# HELP
# =============================================================================

.PHONY: help
help: ## Display this help message
	@echo "$(CYAN)$(PROJECT_NAME) - Available Commands:$(RESET)"
	@echo ""
	@echo "$(YELLOW)Development:$(RESET)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-20s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST) | grep -E "(run|dev|watch|hot)"
	@echo ""
	@echo "$(YELLOW)Build & Test:$(RESET)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-20s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST) | grep -E "(build|test|cover|bench)"
	@echo ""
	@echo "$(YELLOW)Code Quality:$(RESET)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-20s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST) | grep -E "(lint|fmt|vet|sec)"
	@echo ""
	@echo "$(YELLOW)Database:$(RESET)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-20s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST) | grep -E "(migrate|db|seed)"
	@echo ""
	@echo "$(YELLOW)Docker:$(RESET)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-20s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST) | grep -E "(docker|compose)"
	@echo ""
	@echo "$(YELLOW)Utilities:$(RESET)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-20s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST) | grep -E "(clean|install|tools|gen|mock|swagger)"

# =============================================================================
# DEVELOPMENT
# =============================================================================

.PHONY: run
run: ## Run the application
	@echo "$(BLUE)Running application...$(RESET)"
	@go run $(CMD_DIR)/api/main.go

.PHONY: dev
dev: ## Run the application in development mode with hot reload
	@echo "$(BLUE)Starting development server with hot reload...$(RESET)"
	@air -c .air.toml

.PHONY: watch
watch: dev ## Alias for dev command

.PHONY: hot
hot: dev ## Alias for dev command

# =============================================================================
# BUILD & COMPILE
# =============================================================================

.PHONY: build
build: clean ## Build the application binary
	@echo "$(BLUE)Building application...$(RESET)"
	@mkdir -p $(BIN_DIR)
	@CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build $(GO_BUILD_FLAGS) -o $(BIN_DIR)/$(APP_NAME) $(CMD_DIR)/api/main.go
	@echo "$(GREEN)Build completed: $(BIN_DIR)/$(APP_NAME)$(RESET)"

.PHONY: build-all
build-all: clean ## Build for all platforms
	@echo "$(BLUE)Building for all platforms...$(RESET)"
	@mkdir -p $(BUILD_DIR)
	@for os in linux darwin windows; do \
		for arch in amd64 arm64; do \
			if [ "$$os" = "windows" ]; then \
				ext=".exe"; \
			else \
				ext=""; \
			fi; \
			echo "Building $$os/$$arch..."; \
			CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build $(GO_BUILD_FLAGS) -o $(BUILD_DIR)/$(APP_NAME)-$$os-$$arch$$ext $(CMD_DIR)/api/main.go; \
		done; \
	done
	@echo "$(GREEN)Multi-platform build completed$(RESET)"

.PHONY: build-linux
build-linux: clean ## Build for Linux
	@echo "$(BLUE)Building for Linux...$(RESET)"
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(GO_BUILD_FLAGS) -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 $(CMD_DIR)/api/main.go
	@echo "$(GREEN)Linux build completed$(RESET)"

# =============================================================================
# TESTING
# =============================================================================

.PHONY: test
test: ## Run all tests
	@echo "$(BLUE)Running tests...$(RESET)"
	@go test $(GO_TEST_FLAGS) ./...

.PHONY: test-unit
test-unit: ## Run unit tests only
	@echo "$(BLUE)Running unit tests...$(RESET)"
	@go test $(GO_TEST_FLAGS) -short ./...

.PHONY: test-integration
test-integration: ## Run integration tests
	@echo "$(BLUE)Running integration tests...$(RESET)"
	@go test $(GO_TEST_FLAGS) -tags=integration ./$(TEST_DIR)/integration/...

.PHONY: test-e2e
test-e2e: ## Run end-to-end tests
	@echo "$(BLUE)Running e2e tests...$(RESET)"
	@go test $(GO_TEST_FLAGS) -tags=e2e ./$(TEST_DIR)/e2e/...

.PHONY: test-watch
test-watch: ## Run tests in watch mode
	@echo "$(BLUE)Running tests in watch mode...$(RESET)"
	@find . -name '*.go' | entr -c go test $(GO_TEST_FLAGS) ./...

.PHONY: coverage
coverage: test ## Generate test coverage report
	@echo "$(BLUE)Generating coverage report...$(RESET)"
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report generated: coverage.html$(RESET)"

.PHONY: coverage-func
coverage-func: test ## Show test coverage by function
	@go tool cover -func=coverage.out

.PHONY: benchmark
benchmark: ## Run benchmarks
	@echo "$(BLUE)Running benchmarks...$(RESET)"
	@go test -bench=. -benchmem ./...

# =============================================================================
# CODE QUALITY
# =============================================================================

.PHONY: lint
lint: ## Run linter
	@echo "$(BLUE)Running linter...$(RESET)"
	@golangci-lint run --config .golangci.yml

.PHONY: lint-fix
lint-fix: ## Run linter with auto-fix
	@echo "$(BLUE)Running linter with auto-fix...$(RESET)"
	@golangci-lint run --config .golangci.yml --fix

.PHONY: fmt
fmt: ## Format code
	@echo "$(BLUE)Formatting code...$(RESET)"
	@go fmt ./...
	@goimports -w .

.PHONY: vet
vet: ## Run go vet
	@echo "$(BLUE)Running go vet...$(RESET)"
	@go vet ./...

.PHONY: sec
sec: ## Run security scanner
	@echo "$(BLUE)Running security scanner...$(RESET)"
	@gosec ./...

.PHONY: check
check: fmt vet lint sec test ## Run all code quality checks

# =============================================================================
# DATABASE OPERATIONS
# =============================================================================

.PHONY: migrate-up
migrate-up: ## Run database migrations up
	@echo "$(BLUE)Running database migrations up...$(RESET)"
	@migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" up

.PHONY: migrate-down
migrate-down: ## Run database migrations down
	@echo "$(BLUE)Running database migrations down...$(RESET)"
	@migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" down

.PHONY: migrate-force
migrate-force: ## Force migration version
	@echo "$(BLUE)Forcing migration version...$(RESET)"
	@read -p "Enter version: " version; migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" force $$version

.PHONY: migrate-version
migrate-version: ## Show current migration version
	@migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" version

.PHONY: migrate-create
migrate-create: ## Create new migration file
	@echo "$(BLUE)Creating new migration...$(RESET)"
	@read -p "Enter migration name: " name; migrate create -ext sql -dir $(MIGRATION_DIR) -seq $$name

.PHONY: db-reset
db-reset: ## Reset database (drop and recreate)
	@echo "$(YELLOW)Resetting database...$(RESET)"
	@dropdb --if-exists $(DB_NAME)
	@createdb $(DB_NAME)
	@$(MAKE) migrate-up

.PHONY: db-seed
db-seed: ## Seed database with test data
	@echo "$(BLUE)Seeding database...$(RESET)"
	@go run $(SCRIPTS_DIR)/seed/main.go

.PHONY: db-dump
db-dump: ## Create database dump
	@echo "$(BLUE)Creating database dump...$(RESET)"
	@pg_dump $(DB_URL) > backup_$(shell date +%Y%m%d_%H%M%S).sql

# =============================================================================
# DOCKER OPERATIONS
# =============================================================================

.PHONY: docker-build
docker-build: ## Build Docker image
	@echo "$(BLUE)Building Docker image...$(RESET)"
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) -t $(DOCKER_IMAGE):$(DOCKER_LATEST_TAG) -f $(DOCKERFILE) .
	@echo "$(GREEN)Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)$(RESET)"

.PHONY: docker-push
docker-push: docker-build ## Push Docker image to registry
	@echo "$(BLUE)Pushing Docker image...$(RESET)"
	@docker push $(DOCKER_IMAGE):$(DOCKER_TAG)
	@docker push $(DOCKER_IMAGE):$(DOCKER_LATEST_TAG)

.PHONY: docker-run
docker-run: ## Run Docker container
	@echo "$(BLUE)Running Docker container...$(RESET)"
	@docker run --rm -p 8080:8080 --env-file .env $(DOCKER_IMAGE):$(DOCKER_TAG)

.PHONY: compose-up
compose-up: ## Start services with docker-compose
	@echo "$(BLUE)Starting services with docker-compose...$(RESET)"
	@docker-compose -f $(DOCKER_COMPOSE_FILE) up -d

.PHONY: compose-down
compose-down: ## Stop services with docker-compose
	@echo "$(BLUE)Stopping services with docker-compose...$(RESET)"
	@docker-compose -f $(DOCKER_COMPOSE_FILE) down

.PHONY: compose-dev
compose-dev: ## Start development environment
	@echo "$(BLUE)Starting development environment...$(RESET)"
	@docker-compose -f $(DOCKER_COMPOSE_DEV_FILE) up -d

.PHONY: compose-logs
compose-logs: ## Show docker-compose logs
	@docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f

# =============================================================================
# CODE GENERATION
# =============================================================================

.PHONY: generate
generate: ## Run go generate
	@echo "$(BLUE)Running go generate...$(RESET)"
	@go generate ./...

.PHONY: wire
wire: ## Generate dependency injection code with Wire
	@echo "$(BLUE)Generating Wire code...$(RESET)"
	@wire ./...

.PHONY: mock
mock: ## Generate mocks
	@echo "$(BLUE)Generating mocks...$(RESET)"
	@mockery --all --output=mocks --case=underscore

.PHONY: swagger
swagger: ## Generate Swagger documentation
	@echo "$(BLUE)Generating Swagger documentation...$(RESET)"
	@swag init -g $(CMD_DIR)/api/main.go -o $(DOCS_DIR)/swagger

# =============================================================================
# TOOLS INSTALLATION
# =============================================================================

.PHONY: install-tools
install-tools: ## Install development tools
	@echo "$(BLUE)Installing development tools...$(RESET)"
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@$(MIGRATE_VERSION)
	@go install github.com/google/wire/cmd/wire@$(WIRE_VERSION)
	@go install github.com/vektra/mockery/v2@$(MOCKERY_VERSION)
	@go install github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION)
	@go install github.com/cosmtrek/air@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	@echo "$(GREEN)Development tools installed$(RESET)"

.PHONY: install-deps
install-deps: ## Install project dependencies
	@echo "$(BLUE)Installing dependencies...$(RESET)"
	@go mod download
	@go mod tidy

.PHONY: install
install: install-deps install-tools ## Install dependencies and tools

# =============================================================================
# UTILITIES
# =============================================================================

.PHONY: clean
clean: ## Clean build artifacts
	@echo "$(BLUE)Cleaning build artifacts...$(RESET)"
	@rm -rf $(BIN_DIR) $(BUILD_DIR) coverage.out coverage.html
	@go clean -cache -testcache -modcache

.PHONY: deps
deps: ## Show dependency graph
	@go mod graph

.PHONY: outdated
outdated: ## Check for outdated dependencies
	@go list -u -m all

.PHONY: update
update: ## Update dependencies
	@echo "$(BLUE)Updating dependencies...$(RESET)"
	@go get -u ./...
	@go mod tidy

.PHONY: vendor
vendor: ## Create vendor directory
	@echo "$(BLUE)Creating vendor directory...$(RESET)"
	@go mod vendor

.PHONY: info
info: ## Show project information
	@echo "$(CYAN)Project Information:$(RESET)"
	@echo "  Name: $(PROJECT_NAME)"
	@echo "  Version: $(VERSION)"
	@echo "  Build Time: $(BUILD_TIME)"
	@echo "  Git Commit: $(GIT_COMMIT)"
	@echo "  Git Branch: $(GIT_BRANCH)"
	@echo "  Go Version: $(shell go version)"
	@echo "  OS/Arch: $(GOOS)/$(GOARCH)"

.PHONY: env
env: ## Show environment variables
	@echo "$(CYAN)Environment Variables:$(RESET)"
	@env | grep -E '^(GO|CGO|GOOS|GOARCH|GOPATH|GOROOT)' | sort

# =============================================================================
# CI/CD TARGETS
# =============================================================================

.PHONY: ci
ci: install-deps check test build ## Run CI pipeline

.PHONY: cd
cd: ci docker-build docker-push ## Run CD pipeline

# =============================================================================
# MAINTENANCE
# =============================================================================

.PHONY: setup
setup: install migrate-up db-seed ## Setup development environment
	@echo "$(GREEN)Development environment setup completed$(RESET)"

.PHONY: teardown
teardown: compose-down clean ## Teardown development environment
	@echo "$(GREEN)Development environment teardown completed$(RESET)"

.PHONY: reset
reset: teardown setup ## Reset development environment

# =============================================================================
# PHONY TARGETS
# =============================================================================

.PHONY: all
all: clean install check test build ## Run all main targets