# ---------------------------------------------------------------------------
# TicketFlow API - local development commands
# Run this Makefile from apps/api.
# ---------------------------------------------------------------------------

.PHONY: help dev run build test test-race vet fmt lint tidy migrate-up migrate-down admin seed docker-build clean

help: ## Display available commands
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

dev: ## Run the API with Air live reload
	go run github.com/air-verse/air@v1.67.4 -c .air.toml

run: ## Run the API directly
	go run ./cmd/api

build: ## Compile the API binary
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/api ./cmd/api

test: ## Run unit tests
	go test ./...

test-race: ## Run tests with the race detector
	go test -race ./...

vet: ## Run static analysis
	go vet ./...

fmt: ## Format all Go source files
	gofmt -w ./cmd ./internal ./pkg ./tests ./migrations

lint: ## Run golangci-lint (must be installed)
	golangci-lint run --timeout 5m ./...

tidy: ## Synchronize go.mod/go.sum
	go mod tidy

migrate-up: ## Apply all pending migrations
	go run ./cmd/migrate -direction up

migrate-down: ## Roll back one migration
	go run ./cmd/migrate -direction down -steps 1

admin: ## Create an administrator (uses ADMIN_* env vars or -flags)
	go run ./cmd/admin

seed: ## Load idempotent demo data (never creates administrators)
	go run ./cmd/seed

docker-build: ## Build the production API image
	docker build -t ticketflow/api:local .

clean: ## Remove local build output
	rm -rf bin tmp coverage.out coverage.html
