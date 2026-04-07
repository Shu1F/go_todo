APP_NAME := todo-app
OPENAPI_FILE := openAPI/openAPI.yml
GEN_FILE := internal/api/api.gen.go
GEN_PACKAGE := api

.PHONY: help codegen test lint fmt tidy

help:
	@echo "Available commands:"
	@echo "  make codegen  - Generate Go code from OpenAPI"
	@echo "  make test     - Run tests"
	@echo "  make lint     - Run linter"
	@echo "  make fmt      - Format Go code"
	@echo "  make tidy     - Tidy go modules"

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