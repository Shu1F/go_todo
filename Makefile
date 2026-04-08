APP_NAME := todo-app
OPENAPI_FILE := openAPI/openAPI.yml
GEN_FILE := internal/api/api.gen.go
GEN_PACKAGE := api

.PHONY: help codegen test lint fmt tidy up down run

help:
	@echo "Available commands:"
	@echo "  make codegen  - Generate Go code from OpenAPI"
	@echo "  make test     - Run tests"
	@echo "  make lint     - Run linter"
	@echo "  make fmt      - Format Go code"
	@echo "  make tidy     - Tidy go modules"
	@echo "  make up       - Start Docker containers"
	@echo "  make down     - Stop Docker containers"
	@echo "  make run      - Run the server"

codegen:
	oapi-codegen -generate types,server -package $(GEN_PACKAGE) $(OPENAPI_FILE) > $(GEN_FILE)

test:
	go test ./...

lint:
	golangci-lint run

fmt:
	go fmt ./...

tidy:
	go mod tidy

up:
	docker compose up -d

down:
	docker compose down

run:
	go run ./cmd/server/