# ---------------------------------------------------------------------------
# TicketFlow — Root Monorepo Makefile
# ---------------------------------------------------------------------------

.PHONY: help up down up-all up-obs ps logs \
        migrate-up migrate-down admin seed seed-clean init-test-db \
        api-dev api-run api-build api-vet api-fmt api-lint \
        web-dev web-build web-lint web-test \
        test-unit test-integration test-all k6-smoke k6-stress

help: ## Display available commands
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

# --- Docker Compose ---
up: ## Start core stack (postgres, migrate, api, web)
	docker compose up --build -d

down: ## Stop all Compose services
	docker compose --profile storage --profile mail --profile cache --profile observability down

up-all: ## Start full stack including storage, mail, cache, and observability
	docker compose --profile storage --profile mail --profile cache --profile observability up --build -d

up-obs: ## Start Prometheus (:9090) and Grafana (:3001)
	docker compose --profile observability up -d

ps: ## Show running Compose services
	docker compose ps

logs: ## Tail Compose logs
	docker compose logs -f

# --- Database & Seed ---
migrate-up: ## Apply all pending SQL migrations
	cd apps/api && go run ./cmd/migrate -direction up

migrate-down: ## Roll back one SQL migration
	cd apps/api && go run ./cmd/migrate -direction down -steps 1

admin: ## Create an administrator account
	cd apps/api && go run ./cmd/admin

seed: ## Load idempotent demo data
	cd apps/api && go run ./cmd/seed

seed-clean: ## Truncate domain tables and re-seed demo data
	cd apps/api && go run ./cmd/seed -clean

init-test-db: ## Provision isolated ticketflow_test_db on local Postgres container
	docker compose exec -T postgres sh -c 'psql -U "$$POSTGRES_USER" -d postgres' < infra/postgres/init-test-db.sql

# --- Backend (Go) ---
api-dev: ## Run API with Air live reload
	cd apps/api && go run github.com/air-verse/air@v1.67.4 -c .air.toml

api-run: ## Run Go API on :8080
	cd apps/api && go run ./cmd/api

api-build: ## Compile Go API binary
	cd apps/api && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/api ./cmd/api

api-vet: ## Run go vet
	cd apps/api && go vet ./...

api-fmt: ## Format Go files
	cd apps/api && gofmt -w ./cmd ./internal ./pkg ./tests ./migrations

api-lint: ## Run golangci-lint
	cd apps/api && golangci-lint run --timeout 5m ./...

# --- Frontend (React/Vite) ---
web-dev: ## Run Vite dev server
	cd apps/web && npm run dev

web-build: ## Type-check and build frontend
	cd apps/web && npm run build

web-lint: ## Run ESLint with zero warnings
	cd apps/web && npm run lint

web-test: ## Run Vitest frontend tests
	cd apps/web && npm test

# --- Automated & Load Testing ---
test-unit: ## Run Go unit tests (mocked, no DB)
	cd apps/api && go test -count=1 ./tests/unit/...

test-integration: ## Run Go PostgreSQL integration & concurrency tests with explicit summary
	cd apps/api && go test -v -count=1 ./tests/integration/... | awk '/^--- PASS:/{p++} /^--- FAIL:/{f++} {print} END{printf "\nIntegration Summary: %d passed, %d failed\n", p+0, f+0; if (f>0) exit 1}'

test-all: test-unit test-integration web-lint web-build web-test ## Run all backend + frontend checks

k6-smoke: ## Run k6 public catalog smoke test
	k6 run tests/k6/smoke.js

k6-stress: ## Run k6 concurrent booking oversell stress test
	k6 run tests/k6/concurrent_booking.js
