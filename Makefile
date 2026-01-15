.PHONY: all build build-oauth build-gateway build-webhook run-oauth run-gateway run-webhook clean test lint

# Binary output directory
BIN_DIR := bin

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOTEST := $(GOCMD) test
GOMOD := $(GOCMD) mod

# Build all services
all: build

build: build-oauth build-gateway build-webhook
	@echo "All services built successfully"

build-oauth:
	@echo "Building OAuth service..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) -o $(BIN_DIR)/oauth ./cmd/oauth

build-gateway:
	@echo "Building Gateway service..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) -o $(BIN_DIR)/gateway ./cmd/gateway

build-webhook:
	@echo "Building Webhook service..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) -o $(BIN_DIR)/webhook ./cmd/webhook

# Run services
run-oauth:
	@echo "Starting OAuth service..."
	./$(BIN_DIR)/oauth -config cmd/oauth/config.yaml

run-gateway:
	@echo "Starting Gateway service..."
	./$(BIN_DIR)/gateway -config cmd/gateway/config.yaml

run-webhook:
	@echo "Starting Webhook service..."
	./$(BIN_DIR)/webhook -config cmd/webhook/config.yaml

# Run with environment variables (for local dev)
run-oauth-dev:
	@echo "Starting OAuth service (dev mode)..."
	OAUTH2_TOKEN_HOOK_AUTH_CONFIG_VALUE=your-shared-secret \
	HYDRA_PUBLIC_URL=http://localhost:4444 \
	./$(BIN_DIR)/oauth -config cmd/oauth/config.yaml

run-gateway-dev:
	@echo "Starting Gateway service (dev mode)..."
	./$(BIN_DIR)/gateway -config cmd/gateway/config.yaml

run-webhook-dev:
	@echo "Starting Webhook service (dev mode)..."
	./$(BIN_DIR)/webhook -config cmd/webhook/config.yaml

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Lint code
lint:
	@echo "Linting..."
	golangci-lint run ./...

# Docker commands
docker-up:
	docker-compose -f deployments/docker-compose.yml up -d

docker-down:
	docker-compose -f deployments/docker-compose.yml down

docker-logs:
	docker-compose -f deployments/docker-compose.yml logs -f

docker-build:
	docker-compose -f deployments/docker-compose.yml build

# Help
help:
	@echo "Available targets:"
	@echo "  build           - Build all services"
	@echo "  build-oauth     - Build OAuth service"
	@echo "  build-gateway   - Build Gateway service"
	@echo "  build-webhook   - Build Webhook service"
	@echo "  run-oauth       - Run OAuth service"
	@echo "  run-gateway     - Run Gateway service"
	@echo "  run-webhook     - Run Webhook service"
	@echo "  run-oauth-dev   - Run OAuth service with dev env vars"
	@echo "  clean           - Remove build artifacts"
	@echo "  test            - Run tests"
	@echo "  deps            - Download dependencies"
	@echo "  docker-up       - Start Docker containers"
	@echo "  docker-down     - Stop Docker containers"
