# TicketFlow — Ticket Sales & Event Booking System

Event ticketing, point-of-sale (POS), QR gate validation, and double-entry organizer payout platform built with Go, React, TypeScript, PostgreSQL, and Docker.

## Applications

| Path | Stack | Purpose |
|---|---|---|
| `apps/api` | Go, Gin, GORM, PostgreSQL, golang-migrate | Clean-architecture REST API: auth, RBAC, catalog, bookings, payment gateway adapter, POS, QR check-in, double-entry ledger & payouts |
| `apps/web` | React 19, TypeScript, Vite, TanStack Router/Query, Tailwind, shadcn/ui | Public catalog, attendee checkout & QR tickets, POS desk, offline-capable PWA gate scanner, organizer finance, and admin console |
| `compose.yaml` | Docker Compose | PostgreSQL 16, migration runner, API, web (nginx), plus optional MinIO & MailHog profiles |

## Quick Start (Docker Compose)

1. **Clone & configure environment variables:**
   ```bash
   git clone <repo-url>
   cd ticket-sales-and-event-booking-system
   cp .env.example .env
   ```
2. **Start services (PostgreSQL, migration runner, Go API, React/nginx web):**
   ```bash
   docker compose up --build -d
   ```
3. **Apply database migrations** *(runs automatically via `migrate` in Compose, or manually)*:
   ```bash
   docker compose run --rm migrate
   # Local Go alternative: cd apps/api && go run ./cmd/migrate up
   ```
4. **Create an administrator account (CLI only):**
   ```bash
   docker compose exec api /app/admin \
     -email admin@ticketflow.local \
     -password 'Admin123!ChangeMe' \
     -name 'Platform Admin'
   ```
5. **Load idempotent demo data** *(users, ETB/USD events, bookings, payouts, and check-in conflict samples)*:
   ```bash
   docker compose exec api /app/seed
   ```
6. **Access the application & API documentation:**
   - **Web UI:** <http://localhost:3000> (Docker) or <http://localhost:5173> (`npm run dev` in `apps/web`)
   - **API & Swagger UI:** <http://localhost:8080> · Interactive docs at <http://localhost:8080/docs>
   - **Health Checks:** <http://localhost:8080/healthz> · <http://localhost:8080/readyz>

To also start MinIO (object storage), MailHog (local SMTP catcher), or Prometheus + Grafana (observability):

```bash
docker compose --profile storage --profile mail up -d
docker compose --profile observability up -d
```

When the observability profile is running:
- **Grafana Dashboard:** <http://localhost:3001/d/ticketflow-overview> *(anonymous viewer enabled; admin login `admin` / `admin`)*
- **Prometheus:** <http://localhost:9090> · **API Metrics:** <http://localhost:8080/metrics>

## Demo Credentials

Seeded demo accounts share password `Password123!` (except the CLI-created admin):

| Role | Email | Portal & Access |
|---|---|---|
| Admin | `admin@ticketflow.local` | `/admin` — platform KPIs, organizer/payout approvals, users, settings, sales & ledger |
| Organizer | `organizer@ticketflow.local` | `/organizer` — events, ticket types, staff, finance, payouts, POS & gate scanner |
| Attendee | `attendee@ticketflow.local` | `/events`, `/bookings`, `/my-account` — online checkout & QR tickets |
| Attendee 2 | `attendee2@ticketflow.local` | Clean attendee account |
| POS Staff | `pos@ticketflow.local` | `/organizer/pos` — cash sales for assigned events |
| Scanner Staff | `scanner@ticketflow.local` | `/organizer/scan` — camera/manual QR check-in for assigned events |

## Architecture & Core Design

- **Backend Clean Architecture (`apps/api`):**
  - `internal/domain`: Pure entities, financial math (`CalculateFee` in integer minor units), and repository/gateway interfaces.
  - `internal/application`: Use cases enforcing ownership, RBAC, reservation TTLs, idempotency, and double-entry ledger posting.
  - `internal/infrastructure`: PostgreSQL/GORM repositories, `SimulatedGateway` / `HTTPGateway` payment adapters (`PAYMENT_PROVIDER_MODE=simulator|http`), SMTP dispatcher, and background `ExpirationReaper`.
  - `internal/delivery/http`: Gin router, JWT auth & RBAC middleware, structured request logging, OWASP security headers, CORS, and tiered rate limiting.
- **Staff Membership Model:** `users.organizer_id` links each POS or scanner account to a single organizer, scoping sales and gate validation exclusively to events assigned via `event_assignments`.
- **Real-Time, Offline & Multi-Currency Capabilities:**
  - **Idempotency & Reservation TTLs:** Mutating booking, payment, POS, and payout endpoints accept idempotency keys to prevent duplicate charges on retries; pending bookings reserve inventory with a bounded TTL and the background `ExpirationReaper` automatically releases unpaid holds.
  - **Live Availability & Offline PWA Scanner:** Real-time ticket availability via SSE (`GET /api/v1/events/:id/availability/stream`) plus an installable PWA gate scanner (`/organizer/scan`) with IndexedDB offline check-in queueing, auto-sync on reconnect, and `check_in_conflicts` audit tracking.
  - **Multi-Currency Ledger & Observability:** Per-currency `organizer_balances (organizer_id, currency)` with admin-configurable exchange rates, simulated/async payout disbursement states (`pending → processing → approved | failed`), Prometheus `/metrics`, and OpenTelemetry `X-Trace-Id` correlation.

## Database Design & ERD

```mermaid
erDiagram
    users ||--o| organizer_profiles : "owns"
    users ||--o{ sessions : "has"
    users ||--o{ bookings : "places"
    users ||--o{ event_assignments : "assigned as staff"
    organizer_profiles ||--o{ events : "organizes"
    organizer_profiles ||--o{ organizer_balances : "holds per currency"
    organizer_profiles ||--o{ payout_accounts : "receives via"
    organizer_profiles ||--o{ payout_requests : "requests"
    events ||--o{ ticket_types : "defines"
    events ||--o{ event_assignments : "staffed by"
    events ||--o{ bookings : "receives"
    ticket_types ||--o{ booking_items : "allocated in"
    bookings ||--o{ booking_items : "contains"
    bookings ||--o{ payments : "settled via"
    bookings ||--o{ tickets : "issues"
    tickets ||--o| check_ins : "validated once"
    tickets ||--o{ check_in_conflicts : "logs duplicates"
    payout_accounts ||--o{ payout_requests : "destination"
    ledger_transactions ||--o{ ledger_entries : "balanced lines"
```

### Key Database & Financial Invariants

- **Integer minor units (`BIGINT`):** Prices, fees, balances, and ledger entries are stored in minor units (`100` = `1.00`) to avoid floating-point drift.
- **Concurrency & oversell protection:** `SELECT ... FOR UPDATE` row locks + `CHECK (quantity_sold <= quantity_total)` prevent overselling under concurrent load.
- **Double-entry ledger:** Every paid sale, refund, and approved payout posts balanced `ledger_transactions` + `ledger_entries` (`SUM(amount_minor) = 0`) atomically with `organizer_balances`.
- **Encrypted payout accounts:** Account/wallet numbers are encrypted at rest with AES-256-GCM (`ENCRYPTION_KEY`) and masked to `last4` in API responses.
- **Single-use gate check-in:** Transactional row locking + `UNIQUE (ticket_id)` on `check_ins` ensures a ticket cannot be checked in twice online simultaneously.

## Automated Testing

```bash
# Backend unit tests (in-memory mocks, no DB required)
cd apps/api
go test -count=1 ./tests/unit/...

# Backend PostgreSQL integration & concurrency tests (uses dedicated ticketflow_test_db)
go test -count=1 ./tests/integration/...

# Frontend lint, build, and Vitest suite
cd apps/web
npm run lint
npm run build
npm test
```

> **Note:** Integration tests default to `DB_TEST_NAME=ticketflow_test_db` and truncate tables between tests. Keep `DB_TEST_NAME` separate from your development/demo database (`ticketflow`).

## Application Preview & Observability

### Home & Featured Events
![Home & Featured Events](./docs/screenshots/home-catalog.png)

### Events Catalog & Filters
![Events Catalog & Filters](./docs/screenshots/events-filters.png)

### Admin Dashboard & Analytics
![Admin Dashboard & Analytics](./docs/screenshots/admin-dashboard.png)

### Grafana API & Operations
![Grafana API & Operations](./docs/screenshots/grafana-observability.png)

## Documentation

- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) · [`docs/SPEC.md`](docs/SPEC.md) · [`docs/DATABASE_SCHEMA.md`](docs/DATABASE_SCHEMA.md)
- [`docs/USER_FLOWS.md`](docs/USER_FLOWS.md) · [`docs/DATA_FLOWS.md`](docs/DATA_FLOWS.md) · [`docs/API_GUIDE.md`](docs/API_GUIDE.md)
- [`docs/TESTING_AND_CI.md`](docs/TESTING_AND_CI.md) · [`docs/ADMIN_AND_OPS_RUNBOOK.md`](docs/ADMIN_AND_OPS_RUNBOOK.md) · [`apps/api/docs/openapi.yaml`](apps/api/docs/openapi.yaml)
