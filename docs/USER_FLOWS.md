# TicketFlow — User Flows & Journeys

## 1. Attendee Ticket Purchase & Check-In Flow

```mermaid
sequenceDiagram
  actor Attendee
  participant Web as React SPA
  participant API as Go API
  participant DB as PostgreSQL
  participant Scanner

  Attendee->>Web: Select active event & ticket tier
  Web->>API: POST /api/v1/bookings (idempotency_key)
  API->>DB: Lock ticket_types (FOR UPDATE) & create pending booking (15m TTL)
  API-->>Web: 201 Booking (pending)
  Attendee->>Web: Choose provider (Telebirr / CBE Birr / Chapa / Card)
  Web->>API: POST /api/v1/bookings/:id/pay
  API->>DB: Charge PaymentGateway, mark paid, issue QR tickets, post ledger
  API-->>Web: Paid booking + QR tokens
  Scanner->>API: POST /api/v1/tickets/:qrToken/checkin
  API->>DB: Verify assignment, mark ticket status = 'used', insert check_ins
  API-->>Scanner: Checked in
```

## 2. Organizer Lifecycle
1. Register as Organizer → `approval_status = pending` (cannot create/publish events; banner shown on `/organizer`).
2. Admin approves organization on `/admin/organizers` or `/admin/organizers/:id`.
3. Organizer creates event (`/organizer/events/create`), adds ticket types, publishes event, and creates/assigns `pos` and `scanner` staff on `/organizer/staff` or `/organizer/events/:id`.
4. Organizer monitors live sales & attendance, adds CBE/Telebirr payout accounts, and submits withdrawal requests on `/organizer/finance`.

## 3. POS & Gate Scanner Operations
- **POS (`pos@ticketflow.local`):** Sells cash tickets only for assigned events (`POST /api/v1/bookings/pos`), issuing instant printable QR receipts. If `pos_can_scan` is enabled in `/admin/settings`, POS also sees Gate Scanner in the sidebar.
- **Scanner (`scanner@ticketflow.local`):** Validates & checks in QR tickets (`valid` → `used`), with IndexedDB offline queue support that syncs automatically when connectivity returns.

## 4. Admin Moderation & Treasury
- Review organizations (`All / Pending / Approved / Rejected / Suspended`), inspect organizer dashboards & event portfolios, feature events for a configured duration (`POST /api/v1/admin/events/:id/feature`), cancel ToS-violating events (`POST /api/v1/admin/events/:id/cancel`), approve/reject payouts, and verify ledger balance on `/admin/finance`.
