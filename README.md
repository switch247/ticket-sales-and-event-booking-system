# TicketFlow — Ticket Sales & Event Booking System

Full-stack monorepo for an Ethiopian ticket sales, event booking, point-of-sale (POS), QR gate check-in, and double-entry organizer payout platform.

## Architecture

| Component | Stack | Purpose |
|---|---|---|
| `apps/api` | Go, Gin, GORM, PostgreSQL, golang-migrate | Clean-architecture REST API (`domain`, `application`, `infrastructure`, `delivery`) |
| `apps/web` | React 19, TypeScript, Vite, TanStack Router/Query, Tailwind, shadcn/ui | Public catalog, attendee checkout/QR tickets, POS desk, gate scanner (PWA), organizer finance, and admin console |
| `compose.yaml` | Docker Compose | PostgreSQL 16, migration runner, API, web (nginx), optional MinIO & MailHog profiles |

### Key Capabilities
- **Multi-role RBAC:** Backend-enforced access for `admin`, `organizer`, `pos`, `scanner`, and `attendee` (`users.organizer_id` scopes POS/scanner staff to a single organizer and their assigned events).
- **Real-time & Offline Gate Ops:** Live ticket availability via SSE (`/events/:id/availability/stream`), `html5-qrcode` camera + manual QR validation, and an IndexedDB offline check-in queue with server-side conflict tracking (`check_in_conflicts`).
- **Multi-Currency & Double-Entry Ledger:** Integer minor-unit accounting (`BIGINT`), per-currency `organizer_balances (organizer_id, currency)`, admin-configurable `exchange_rates`, `SELECT ... FOR UPDATE` inventory & balance locks, and balanced `ledger_transactions` / `ledger_entries`.
- **Simulated Payments & Payouts:** Pluggable `PaymentGateway` (`SimulatedGateway` in-process or `HTTPGateway` external service), reservation TTL reaper, refund simulation, and two-step payout disbursement (`pending → processing → approved / failed`).
- **Reporting & Notifications:** Admin sales CSV export (`/admin/reports/sales.csv`) and async SMTP email notifications (MailHog in dev).

---

## Setup Instructions (Docker Compose)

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
   *(Optional profiles for MinIO object storage and MailHog: `docker compose --profile storage --profile mail up -d`)*
3. **Apply database migrations** *(runs automatically via the `migrate` service in Compose, or manually)*:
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
5. **Load idempotent sample data** *(events, ticket types, sales, multi-currency balances, payouts, and check-in conflicts)*:
   ```bash
   docker compose exec api /app/seed
   ```
6. **Access the application & API docs:**
   - **Web UI:** <http://localhost:3000> (Docker) or <http://localhost:5173> (`npm run dev` in `apps/web`)
   - **API & Swagger UI:** <http://localhost:8080> · <http://localhost:8080/docs> ([`openapi.yaml`](apps/api/docs/openapi.yaml))
   - **Health:** <http://localhost:8080/healthz> · <http://localhost:8080/readyz>

### Demo Credentials

All seeded accounts share password `Password123!` (except the CLI-created admin):

| Role | Email | Portal |
|---|---|---|
| Admin | `admin@ticketflow.local` | `/admin` (`Admin123!ChangeMe`) |
| Organizer | `organizer@ticketflow.local` | `/organizer` |
| Attendee | `attendee@ticketflow.local` | `/my-account`, `/bookings` |
| POS Staff | `pos@ticketflow.local` | `/organizer/pos` |
| Scanner Staff | `scanner@ticketflow.local` | `/organizer/scan` |

---

## Database Design

PostgreSQL 16 is the source of truth for inventory, bookings, check-ins, and financial balances. All monetary columns use `BIGINT` minor units (`100` = `1.00`), and payout account numbers are encrypted at rest with AES-256-GCM (`ENCRYPTION_KEY`).

```mermaid
erDiagram
    users ||--o| organizer_profiles : "owns"
    users ||--o{ sessions : "authenticates"
    users ||--o{ bookings : "books online"
    users ||--o{ event_assignments : "assigned staff"

    organizer_profiles ||--o{ events : "organizes"
    organizer_profiles ||--o{ organizer_balances : "per currency"
    organizer_profiles ||--o{ payout_accounts : "receives via"
    organizer_profiles ||--o{ payout_requests : "requests"

    events ||--o{ ticket_types : "offers"
    events ||--o{ event_assignments : "staffs"
    events ||--o{ bookings : "booked for"

    ticket_types ||--o{ booking_items : "line items"
    bookings ||--o{ booking_items : "contains"
    bookings ||--o{ payments : "paid via"
    bookings ||--o{ tickets : "issues"

    tickets ||--o| check_ins : "checked in once"
    tickets ||--o{ check_in_conflicts : "offline duplicates"
    payout_accounts ||--o{ payout_requests : "destination"
    ledger_transactions ||--o{ ledger_entries : "balanced lines"
```

- **Inventory & Check-In Integrity:** `ticket_types` enforces `CHECK (quantity_sold <= quantity_total)` with `SELECT ... FOR UPDATE` row locks; `check_ins` enforces a unique constraint on `ticket_id` so concurrent scans never double-admit.
- **Double-Entry Ledger:** Every paid sale, refund, and approved payout writes a balanced `ledger_transactions` + `ledger_entries` set (`SUM(amount_minor) = 0`) atomically with `organizer_balances (organizer_id, currency)`.
- Full schema & column reference: [`docs/DATABASE_SCHEMA.md`](docs/DATABASE_SCHEMA.md).

---

## Automated Tests

- **Backend unit tests (mocked repositories):**
  ```bash
  cd apps/api
  go build ./...
  go vet ./...
  go test -count=1 ./tests/unit/...
  ```
- **Backend integration & concurrency tests (PostgreSQL):**
  Create the isolated test database `ticketflow_test_db` (never point `DB_TEST_NAME` at your dev/demo database, as tests truncate tables between cases):
  ```bash
  docker compose exec postgres psql -U ticketflow -d postgres -c "CREATE DATABASE ticketflow_test_db;"
  cd apps/api
  DB_USER=ticketflow DB_PASSWORD=change-me-local-only DB_TEST_NAME=ticketflow_test_db go test -count=1 ./tests/integration/...
  ```
- **Frontend tests, lint, and build:**
  ```bash
  cd apps/web
  npm run lint
  npm test
  npm run build
  ```

## Additional Documentation
- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) · [`docs/SPEC.md`](docs/SPEC.md) · [`docs/DATABASE_SCHEMA.md`](docs/DATABASE_SCHEMA.md) · [`docs/USER_FLOWS.md`](docs/USER_FLOWS.md) · [`docs/DATA_FLOWS.md`](docs/DATA_FLOWS.md) · [`docs/API_GUIDE.md`](docs/API_GUIDE.md) · [`docs/TESTING_AND_CI.md`](docs/TESTING_AND_CI.md) · [`docs/ADMIN_AND_OPS_RUNBOOK.md`](docs/ADMIN_AND_OPS_RUNBOOK.md)
