.PHONY: help build run test tidy migrate-up migrate-down docker-up docker-down docker-logs

# Default target
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application locally"
	@echo "  test          - Run tests"
	@echo "  tidy          - Tidy go modules"
	@echo "  docker-up     - Start docker compose services"
	@echo "  docker-down   - Stop docker compose services"
	@echo "  docker-logs   - View docker compose logs"
	@echo "  migrate-up    - Run database migrations up"
	@echo "  migrate-down  - Run database migrations down"

# Build the application
build:
	go build -o bin/main ./cmd/app

# Run the application
run:
	go run ./cmd/app

# Run tests
test:
	go test -v ./...

# Tidy go modules
tidy:
	go mod tidy

# Start docker compose services
docker-up:
	docker-compose up -d

# Stop docker compose services
docker-down:
	docker-compose down

# View docker compose logs
docker-logs:
	docker-compose logs -f

# Run database migrations up
migrate-up:
	@echo "Running migrations..."
	# Add migration command here when using a migration tool

# Run database migrations down
migrate-down:
	@echo "Rolling back migrations..."
	# Add migration rollback command here

# Generate mocks (if using mockery)
mocks:
	mockery --all --output internal/mocks

# Lint
lint:
	golangci-lint run

# Format code
fmt:
	go fmt ./...

# Vet code
vet:
	go vet ./...