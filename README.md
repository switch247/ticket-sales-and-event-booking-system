# Ticket Sales & Event Booking System

Production-oriented monorepo for an Ethiopian ticket sales and event booking platform.

## Applications

| Path | Stack | Purpose |
|---|---|---|
| `apps/api` | Go, Gin, GORM, PostgreSQL, golang-migrate | REST API, auth, events, sales, tickets, finance |
| `apps/web` | React, TypeScript, Vite, TanStack Router/Query, Tailwind, shadcn/ui | Public catalog and role dashboards |
| `compose.yaml` | Docker Compose | PostgreSQL, API, migrations, web, optional MinIO/MailHog |

There is no Nx workspace. Each deployable has its own package/build tooling.

## Quick start

```bash
cp .env.example .env
docker compose up --build
```

- Web: <http://localhost:3000>
- API: <http://localhost:8080>
- Health: <http://localhost:8080/healthz>, readiness: <http://localhost:8080/readyz>

Create an administrator (never through public registration):

```bash
docker compose run --rm api /app/admin \
  -email admin@ticketflow.local \
  -password 'Admin123!ChangeMe' \
  -name 'Platform Admin'
```

Load demo organizer/attendee/POS/scanner data:

```bash
docker compose run --rm api /app/seed
```

Optional services:

```bash
docker compose --profile storage --profile mail up -d
```

## Local development

### API

```bash
cd apps/api
go mod download
go run ./cmd/migrate -direction up
go run ./cmd/api
```

See `apps/api/README.md`.

### Web

```bash
cd apps/web
npm install
npm run dev
```

## Roles

`admin`, `organizer`, `attendee`, `pos`, `scanner`.

- Public registration: attendee and organizer only.
- Administrators: `cmd/admin`.
- POS/scanner staff accounts: created by organizers in a later phase.
- Organizers require approval before publishing events.

## Security and repository guardrails

- Requirement documents stay in git-ignored `.vscode/`.
- Agent notes, plans, and scripts stay in git-ignored `.agents/`.
- Secret scanning runs through `.gitleaks.toml`.
- CI exists for both GitHub Actions (`.github/workflows/ci.yml`) and GitLab CI (`.gitlab-ci.yml`).
- Money is stored as integer minor units; no floating point currency.
- Payment, inventory, check-in, and payout invariants are enforced by database constraints
  in addition to application logic.

## Documentation

- API OpenAPI skeleton: `apps/api/docs/openapi.yaml`
- Database schema: `apps/api/migrations/`
- Saved plan and agent memory: local `.agents/` (git-ignored)
