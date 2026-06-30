.PHONY: all run-api run-listener run-webhook build test lint migrate dev docker-up docker-down

all: build

# Development
run-api:
	go run ./cmd/api

run-listener:
	go run ./cmd/listener

run-webhook:
	go run ./cmd/webhook

dev:
	@echo "Starting all services..."
	@echo "  API:      go run ./cmd/api"
	@echo "  Listener: go run ./cmd/listener"
	@echo "  Webhook:  go run ./cmd/webhook"

# Build
build:
	go build -o bin/api ./cmd/api
	go build -o bin/listener ./cmd/listener
	go build -o bin/webhook ./cmd/webhook

# Docker
docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-build:
	docker compose build

# Database
migrate:
	psql -h localhost -U cobri -d cobri -f migrations/001_init.sql

migrate-docker:
	docker exec -i $$(docker compose ps -q postgres) psql -U cobri -d cobri < migrations/001_init.sql

# Testing
test:
	go test ./... -v

test-race:
	go test ./... -race -v

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# Code quality
lint:
	go vet ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy
	go mod verify

# Clean
clean:
	rm -rf bin/ coverage.out coverage.html

# Dependencies
deps:
	go get -u ./...

.PHONY: all run-api run-listener run-webhook build test lint migrate dev docker-up docker-down docker-build clean deps tidy fmt test-race test-coverage migrate-docker
