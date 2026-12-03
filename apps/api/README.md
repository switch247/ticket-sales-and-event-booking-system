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

#### Seeded demo accounts

Every demo account uses the password `Password123!`:

| Email | Role | Notes |
|-------|------|-------|
| `organizer@ticketflow.local` | organizer | Approved organizer profile (Abebe Bekele) |
| `attendee@ticketflow.local` | attendee | Demo attendee (Sara Tesfaye) |
| `attendee2@ticketflow.local` | attendee | Second demo attendee |
| `pos@ticketflow.local` | pos | Point-of-sale staff account |
| `scanner@ticketflow.local` | scanner | Ticket scanning staff account |

The administrator is **not** seeded. Create one with `cmd/admin`:

```bash
go run ./cmd/admin \
  -email admin@ticketflow.local \
  -password 'Admin123!ChangeMe' \
  -name 'Platform Admin'
```

Public registration is limited to attendees and organizers. Organizers register with a
`pending` approval profile and cannot publish events until an administrator approves
them.

## Environment

Configuration is read from environment variables (see root `.env.example`).
Production startup rejects weak JWT secrets and default database passwords.

## Financial model

- All monetary amounts are `int64` minor units (santim); no floats.
- Platform fees use basis points and are snapshotted per booking.
- The ledger is append-only; `organizer_balances` is a transactionally maintained
  snapshot. Payout account fields are schema-driven (`platform_settings.payout_account_schema`).

## Authentication & organizer approval (Phase 3)

### Auth endpoints (`POST /api/v1/auth/*`)

| Endpoint | Description | Auth |
|----------|-------------|------|
| `POST /signup` | Register attendee or organizer (organizer → pending profile) | None |
| `POST /login` | Email/password login, issues JWT access token | None |
| `POST /logout` | Revoke current refresh session | Bearer token |
| `POST /refresh` | Rotate refresh token, issue new access token | None |
| `GET /me` | Return authenticated user profile | Bearer token |
| `PUT /me` | Update name and phone | Bearer token |
| `PUT /password` | Change password (current + new) | Bearer token |
| `DELETE /me` | Anonymize and soft-delete account | Bearer token |

### Organizer endpoints

| Endpoint | Description | Auth |
|----------|-------------|------|
| `GET /api/v1/organizers/me` | Return the authenticated organizer's business profile | Bearer token (organizer) |

### Admin organizer endpoints

| Endpoint | Description | Auth |
|----------|-------------|------|
| `GET /api/v1/admin/organizers?status=pending` | List organizer profiles (approval queue) | Bearer token (admin) |
| `POST /api/v1/admin/organizers/{id}/approve` | Approve a pending organizer | Bearer token (admin) |
| `POST /api/v1/admin/organizers/{id}/reject` | Reject a pending organizer (reason required) | Bearer token (admin) |

Roles: `admin`, `organizer`, `attendee`, `pos`, `scanner`. Public signup only allows
`attendee` or `organizer`. Organizers need administrator approval before publishing events.
