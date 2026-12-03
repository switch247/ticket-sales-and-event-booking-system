# TicketFlow API

Go + Gin REST API for the Ticket Sales & Event Booking System.

## Stack

- Go 1.26, Gin, GORM
- PostgreSQL 16 with `golang-migrate` SQL migrations (embedded in the binary)
- JWT access tokens + hashed refresh-token sessions stored in Postgres
- zerolog structured logging
- MinIO / S3-compatible object storage (optional for local development)
- Rate limiting (in-memory limiter; Redis-ready interface)

## Layout

```text
cmd/
  api/       HTTP server
  migrate/   explicit migration runner
  admin/     administrator provisioning CLI
  seed/      idempotent demo data
internal/
  domain/                  pure business entities + repository contracts
  application/             use cases (auth, upload, later events/sales)
  delivery/http/           Gin router, middleware, handlers, DTOs
  infrastructure/
    persistence/postgres/  GORM repositories + persistence models
    db/                    connection + migration helpers
    jwt/ ratelimit/ storage/
  worker/                  email dispatcher abstraction
migrations/                embed.FS SQL migrations (up + down)
tests/                     unit tests and shared test utilities
```

## Quick start (native)

```bash
cp ../../.env.example ../../.env    # from repository root
go mod download
go run ./cmd/migrate -direction up
go run ./cmd/api
```

Health checks: `GET /healthz`, `GET /readyz`, legacy `GET /health`.

## Commands

```bash
make dev          # Air live reload
make test         # unit tests
make vet          # go vet ./...
make migrate-up   # apply migrations
make migrate-down # roll back one migration
make seed         # demo data (never creates admins)
make admin        # create an administrator
```

### Administrator creation

Public registration is limited to attendees and organizers. Administrators are
created only through the CLI:

```bash
go run ./cmd/admin \
  -email admin@example.com \
  -password 'ChangeMe123!Strong' \
  -name 'Platform Admin'
```

The command is idempotent for an existing administrator email and refuses to
promote an existing non-admin account.

### Demo data

`go run ./cmd/seed` creates organizer/attendee/POS/scanner demo accounts and sample
events. It never creates an administrator. Use `-clean` to truncate domain tables
first and `-force` to allow seeding when `APP_ENV=production`.

## Environment

Configuration is read from environment variables (see root `.env.example`).
Production startup rejects weak JWT secrets and default database passwords.

## Financial model

- All monetary amounts are `int64` minor units (santim); no floats.
- Platform fees use basis points and are snapshotted per booking.
- The ledger is append-only; `organizer_balances` is a transactionally maintained
  snapshot. Payout account fields are schema-driven (`platform_settings.payout_account_schema`).
