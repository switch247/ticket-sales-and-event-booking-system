# TicketFlow — API & Deployment Guide

## OpenAPI Specification
Full endpoint contract: [openapi.yaml](../apps/api/docs/openapi.yaml).

## Environment Configuration
- **Database:** `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`.
- **Security:** `JWT_SECRET` (>= 32 chars), `ENCRYPTION_KEY` (32-byte AES-256-GCM key for payout accounts).
- **Storage (MinIO):** `STORAGE_ENDPOINT`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY`, `STORAGE_BUCKET`, `STORAGE_PUBLIC_URL`.
- **Payment Gateway:**
  - `PAYMENT_PROVIDER_MODE=simulator` (default in-process `SimulatedGateway`).
  - `PAYMENT_PROVIDER_MODE=http` + `PAYMENT_GATEWAY_URL=http://payment-mock:9090` (extractable microservice via `HTTPGateway`).
- **Redis & SMTP:** `REDIS_HOST`, `REDIS_PORT`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM_EMAIL`.

## Local Development vs Docker Compose
```powershell
# Start infrastructure (PostgreSQL, MinIO, MailHog, Redis)
docker compose up -d postgres minio mailhog redis

# Run backend API locally (hot/latest code)
cd apps/api
go run ./cmd/api

# Run frontend locally
cd apps/web
npm run dev
```
