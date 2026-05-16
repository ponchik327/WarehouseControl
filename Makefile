SHELL := /bin/bash

.PHONY: help install lint up logs down down-volumes test-unit test-integration mocks

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "%-20s %s\n", $$1, $$2}'

install: ## install dev dependencies (golangci-lint, mockery)
	@command -v golangci-lint >/dev/null 2>&1 || \
		(echo ">> installing golangci-lint"; \
		 go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.61.0)
	@command -v mockery >/dev/null 2>&1 || \
		(echo ">> installing mockery"; \
		 go install github.com/vektra/mockery/v2@v2.46.0)

lint: ## run golangci-lint locally
	golangci-lint run ./...

up: ## start all containers via docker compose
	docker compose --env-file .env up -d --build

logs: ## tail logs of the app container
	docker compose logs -f app

down: ## stop all containers, keep volumes
	docker compose down

down-volumes: ## stop all containers and remove volumes
	docker compose down -v

test-unit: ## run unit tests
	go test ./... -short -count=1

test-integration: ## run integration tests
	go test ./... -tags=integration -count=1 -timeout=10m

mocks: ## regenerate mocks via mockery
	mockery
