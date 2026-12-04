# TicketFlow — System Architecture

## Overview
TicketFlow is a multi-tenant event ticketing, point-of-sale (POS), gate check-in, and double-entry financial settlement platform.

- **Backend (`apps/api`):** Go 1.26, Gin, GORM, PostgreSQL 16, Redis (optional email queue), MinIO (S3-compatible object storage), and SMTP.
- **Frontend (`apps/web`):** React 19, TypeScript, Vite, TanStack Router, TanStack Query, Tailwind CSS, shadcn/ui, and `i18next` (`en` / `am`).

## System Topology

```mermaid
flowchart LR
  Browser["React SPA (apps/web)"] -->|"REST / SSE (/api/v1)"| API["Go API (apps/api)"]
  API -->|"GORM / SQL"| PG[("PostgreSQL 16")]
  API -->|"S3 PutObject"| MinIO[("MinIO Storage")]
  API -->|"LPUSH / BRPOP"| Redis[("Redis Email Queue")]
  Redis -->|"SMTP"| Mail["MailHog / SMTP"]
  API -->|"PaymentGateway"| PGW["SimulatedGateway / HTTPGateway"]
  API -->|"Goroutines"| Workers["ExpirationReaper & TrendingWorker"]
```

## Backend Clean Architecture (`apps/api/internal`)
1. **`domain/`**: Pure business entities, enums, validation errors, and repository/gateway interfaces (`Event`, `Booking`, `Ticket`, `LedgerTransaction`, `PlatformSettings`, `PaymentGateway`). Zero ORM or HTTP framework imports.
2. **`application/`**: Use cases (`AuthUseCase`, `OrganizerUseCase`, `EventUseCase`, `TicketTypeUseCase`, `StaffUseCase`, `BookingUseCase`, `FinanceUseCase`) and background workers (`ExpirationReaper`, `TrendingWorker`).
3. **`infrastructure/`**:
   - `persistence/postgres/` & `model/`: GORM repositories and explicit `ToDomain()` / `FromDomain*()` mappers.
   - `payment/`: `SimulatedGateway` (`telebirr`, `cbebirr`, `chapa`, `amole`, `mpesa`, `card`, `cash`) and `HTTPGateway` (`PAYMENT_PROVIDER_MODE=http`).
   - `storage/`: MinIO client for event cover uploads.
4. **`delivery/http/`**: Gin router, JWT + RBAC middleware (`RequireAuth`, `RequireRole`), DTOs, and v1 handlers.

## Frontend 3-Workspace Architecture (`apps/web/src`)
- **Public & Attendee (`PublicLayout`):** `/`, `/events`, `/events/$eventId`, `/my-account`, `/bookings`, `/bookings/$bookingId`.
- **Organizer & Ops (`AppShellLayout`):** `/organizer`, `/organizer/events`, `/organizer/events/create`, `/organizer/events/$eventId`, `/organizer/staff`, `/organizer/pos`, `/organizer/scan`, `/organizer/finance`, `/organizer/my-account`.
- **Administrator (`AdminLayout`):** `/admin`, `/admin/organizers`, `/admin/organizers/$organizerId`, `/admin/users`, `/admin/events`, `/admin/events/$eventId`, `/admin/sales`, `/admin/payouts`, `/admin/finance`, `/admin/settings`, `/admin/my-account`.
