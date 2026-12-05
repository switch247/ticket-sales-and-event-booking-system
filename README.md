# TicketFlow — Ticket Sales & Event Booking System

Production-oriented monorepo for an Ethiopian ticket sales, event booking, POS, QR gate validation, and double-entry organizer payout platform.

## Applications

| Path | Stack | Purpose |
|---|---|---|
| `apps/api` | Go, Gin, GORM, PostgreSQL, golang-migrate | Clean-architecture REST API: auth, RBAC, catalog, bookings, simulated payment gateway, POS, QR check-in, double-entry ledger & payouts |
| `apps/web` | React 19, TypeScript, Vite, TanStack Router/Query, Tailwind, shadcn/ui | Public catalog, attendee checkout/QR tickets, POS desk, gate scanner, organizer finance, and admin console |
| `compose.yaml` | Docker Compose | PostgreSQL 16, migration runner, API, web (nginx), optional MinIO & MailHog |

No Nx workspace — each deployable uses its native toolchain.

## Quick start (Docker Compose)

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
3. **Apply database migrations** *(runs automatically via `migrate` service in Compose, or manually)*:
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
5. **Load idempotent demo data** *(users, multi-currency ETB/USD events & sales, payouts, and check-in conflicts)*:
   ```bash
   docker compose exec api /app/seed
   ```
6. **Access the application & API docs:**
   - **Web UI:** <http://localhost:3000> (Docker) or <http://localhost:5173> (`npm run dev` in `apps/web`)
   - **API & Swagger UI:** <http://localhost:8080> · Interactive docs at <http://localhost:8080/docs> ([`openapi.yaml`](http://localhost:8080/docs/openapi.yaml))
   - **Health:** <http://localhost:8080/healthz> · <http://localhost:8080/readyz>

Optional object storage (MinIO) and mail catcher (MailHog):

```bash
docker compose --profile storage --profile mail up -d
```

## Demo credentials

All seeded demo accounts share password `Password123!` (except the CLI-created admin):

| Role | Email | Notes |
|---|---|---|
| Admin | `admin@ticketflow.local` | Created via `cmd/admin` (`Admin123!ChangeMe`) |
| Organizer (Approved) | `organizer@ticketflow.local` | Owns seeded events, default CBE payout account, and ledger balance |
| Attendee | `attendee@ticketflow.local` | Has a seeded paid online booking + QR tickets |
| Attendee 2 | `attendee2@ticketflow.local` | Clean attendee account |
| POS Staff | `pos@ticketflow.local` | Assigned to seeded events for cash sales |
| Scanner Staff | `scanner@ticketflow.local` | Assigned to seeded events for gate QR check-in |

## Staff membership model (design decision)

The platform uses a **single-organizer membership** model: `users.organizer_id` is a single foreign key to `organizer_profiles`. A POS or scanner staff account belongs to **exactly one** organizer and can only be assigned to, sell for, or scan at events owned by that organizer. An administrator can create staff under any organizer and assign them to any event; an organizer can only create staff for their own organization and assign them to their own events.

Consequently, staff accounts **cannot** be members of multiple organizers simultaneously in the current implementation. Cross-organizer staff membership would require a many-to-many `user_organizations` join table and is not part of the core assessment.

## Role-based views

| Role | Dashboard | Key pages |
|---|---|---|
| Administrator | `/admin` (platform KPIs) | `/admin/organizers` (approvals), `/admin/organizers/:id` (organizer slug + their events), `/admin/users` (roles & status), `/admin/events` (all events + CSV export), `/admin/payouts`, `/admin/settings` |
| Organizer | `/organizer` | `/organizer/events` (my events), `/organizer/events/create`, ticket types, `/organizer/finance` (balance, payouts, refunds), `/organizer/staff` (create & assign staff), `/organizer/pos`, `/organizer/scan` |
| POS Staff | `/organizer` | `/organizer/pos` (only assigned events), `/my-account` |
| Scanner | `/organizer` | `/organizer/scan` (camera + manual QR + offline queue), `/my-account` |
| Attendee | `/my-account` | `/events`, `/events/:id`, `/bookings` |

Every authenticated role can access `/my-account` (account details: name, email, role, status). Attendees additionally see their QR tickets/bookings link.

## Optional advanced features implemented (Section 9)

| # | Feature | Implementation |
|---|---|---|
| O1 | Real-time ticket availability | `GET /api/v1/events/:id/availability/stream` (SSE) + frontend `EventSource` on event detail |
| O2 | Temporary ticket reservations with expiration | Bookings reserve inventory with a TTL; background `ExpirationReaper` releases expired pending bookings and restores inventory every minute |
| O3 | Email notifications | SMTP dispatcher (`worker.NewSmtpDispatcher`) wired to MailHog/SMTP; welcome + password reset emails |
| O4 | Refund simulation | `POST /api/v1/bookings/:id/refund` reverses a paid booking, restores inventory, posts balanced refund ledger; organizer refund UI in finance page |
| O5 | QR camera scanning | `html5-qrcode` camera scanner in `/organizer/scan` with manual fallback |
| O6 | Sales reports CSV export | `GET /api/v1/admin/reports/sales.csv` + Export button on `/admin/events` |
| O7 | Redis-based caching **or** background tasks | Background tasks implemented: async email dispatcher + expiration reaper worker |
| O8 | Multi-currency support | Per-currency `organizer_balances (organizer_id, currency)`, event/ticket currency selection, admin-configurable `exchange_rates` in `/admin/settings`, and converted dashboard totals |
| O9 | Offline ticket validation & conflict sync | IndexedDB check-in queue + offline mode indicator on `/organizer/scan`, auto-sync on reconnect via `checkInTicket`, and `check_in_conflicts` audit log surfaced in Event Attendance |


## Payment simulation layer (extractable to a standalone service)

Payments run through the domain `PaymentGateway` interface (`apps/api/internal/domain/payment.go`) with two adapters in `apps/api/internal/infrastructure/payment/gateway.go`:

1. **`SimulatedGateway` (default, `PAYMENT_PROVIDER_MODE=simulator`):**
   - Supports Ethiopian & card providers: `telebirr`, `cbebirr`, `chapa`, `amole`, `mpesa`, `card`, `simulated`, `cash`.
   - Deterministic outcome testing via `simulate_outcome` (`succeed`, `declined`, `insufficient_funds`, `timeout`, `network_error`) or sandbox phone suffixes (`...0000` insufficient funds, `...9999` declined, `...8888` timeout).
   - Failed attempts persist an immutable `payments` row (`status='failed'`, `failure_reason`), return HTTP `402 Payment Required`, keep the booking `pending`, and allow clean retry with a new idempotency key.
   - Configurable simulated latency via `PAYMENT_SIM_LATENCY_MS` (default `0`).
2. **`HTTPGateway` (`PAYMENT_PROVIDER_MODE=http` + `PAYMENT_GATEWAY_URL`):**
   - Delegates `POST <PAYMENT_GATEWAY_URL>/v1/charges` with `Idempotency-Key` and `Authorization: Bearer <PAYMENT_GATEWAY_API_KEY>`.
   - Splitting the payment simulator into its own microservice container requires **zero changes** to booking or finance business logic.

## Entity Relationship Diagram (ERD)

```mermaid
erDiagram
    users ||--o| organizer_profiles : "owns"
    users ||--o{ sessions : "authenticates"
    users ||--o{ bookings : "purchases online"
    organizer_profiles ||--o{ events : "organizes"
    organizer_profiles ||--o{ payout_accounts : "receives via"
    organizer_profiles ||--o{ payout_requests : "withdraws"
    organizer_profiles ||--|| organizer_balances : "snapshot"
    events ||--o{ ticket_types : "offers"
    events ||--o{ event_assignments : "assigns staff"
    events ||--o{ bookings : "booked for"
    bookings ||--o{ booking_items : "contains"
    bookings ||--o{ payments : "paid via"
    bookings ||--o{ tickets : "issues"
    tickets ||--o| check_ins : "checked in once"
    ledger_transactions ||--o{ ledger_entries : "balanced lines"
    payout_accounts ||--o{ payout_requests : "destination"
```

## Financial, Concurrency & Security Invariants

- **Integer minor units only (`BIGINT`):** All prices, fees, balances, and ledger entries are stored in ETB minor units (`100` = `1.00 ETB`) with half-up basis-point rounding (`domain.CalculateFee`).
- **Oversell prevention:** `SELECT ... FOR UPDATE` row locks + `CHECK (quantity_sold <= quantity_total)` verified with concurrent goroutines against PostgreSQL.
- **Double-entry ledger:** Every paid sale and approved payout posts a balanced `ledger_transactions` + `ledger_entries` set (`SUM(amount_minor) = 0`) atomically with `organizer_balances`. Historical bookings preserve their fee snapshot even after admin updates `platform_fee_bps`.
- **Payout safety:** Requesting a payout locks `organizer_balances FOR UPDATE` and increases `reserved_minor`; concurrent duplicate approvals are serialized so only one succeeds; rejections and cancellations release `reserved_minor`.
- **Encrypted payout accounts:** Account/wallet numbers are encrypted at rest with AES-256-GCM (`ENCRYPTION_KEY`) and masked to `last4` in API responses; institutions are validated dynamically against `platform_settings.payout_account_schema` (16 Ethiopian banks + Telebirr, CBE Birr, Amole, M-Pesa, eBirr).
- **Atomic gate check-in:** Single-transaction row lock + unique `check_ins(ticket_id)` constraint guarantees concurrent scanners never check in the same ticket twice.

## Local Development & Testing

```bash
# Backend unit + PostgreSQL integration & concurrency tests
cd apps/api
go build ./...
go vet ./...
go test -v ./tests/unit/... ./tests/integration/...

# Frontend lint, Vitest flow tests, and production build
cd apps/web
npm run lint
npm test
npm run build
```

## Documentation & Guides

- **System Architecture:** [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md)
- **Functional & Technical Spec:** [`docs/SPEC.md`](docs/SPEC.md)
- **Database Schema & ERD:** [`docs/DATABASE_SCHEMA.md`](docs/DATABASE_SCHEMA.md)
- **User Flows & Journeys:** [`docs/USER_FLOWS.md`](docs/USER_FLOWS.md)
- **Data Flows & Concurrency:** [`docs/DATA_FLOWS.md`](docs/DATA_FLOWS.md)
- **API & Deployment Guide:** [`docs/API_GUIDE.md`](docs/API_GUIDE.md)
- **Testing & CI/CD:** [`docs/TESTING_AND_CI.md`](docs/TESTING_AND_CI.md)
- **Admin & Ops Runbook:** [`docs/ADMIN_AND_OPS_RUNBOOK.md`](docs/ADMIN_AND_OPS_RUNBOOK.md)
- **OpenAPI Contract:** [`apps/api/docs/openapi.yaml`](apps/api/docs/openapi.yaml)
- **Migrations:** [`apps/api/migrations/`](apps/api/migrations/)
- **Known Limitations:**
  - Payments are simulated by default (extractable via `PAYMENT_PROVIDER_MODE=http`); live Telebirr/Chapa webhook integration is out of scope for the prototype.
