BINARY_NAME=api
MIGRATIONS_PATH=./cmd/migrations

# Load environment variables from .env file
include .env
export

# Build database URL from environment variables
DATABASE_URL=postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

.PHONY: help build run clean test migration-create migration-up migration-down migration-force

build:
	@echo "Building..."
	go build -o bin/$(BINARY_NAME) ./cmd/api

run:
	@echo "Running..."
	go run ./cmd/api/*.go

clean:
	@echo "Cleaning..."
	rm -rf bin/

test:
	@echo "Running tests..."
	go test -v ./...

migration-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $$name

migration-up:
	@echo "Running migrations..."
	migrate -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" up

migration-down:
	@echo "Rolling back last migration..."
	migrate -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" down 1

migration-force:
	@read -p "Enter version to force: " version; \
	migrate -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" force $$version