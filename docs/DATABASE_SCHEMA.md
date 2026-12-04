# TicketFlow — Database Schema & ERD

All schema migrations live in `apps/api/migrations/` (`000001` through `000011`).

## Entity Relationship Diagram

```mermaid
erDiagram
  users ||--o| organizer_profiles : "owns"
  users ||--o{ sessions : "authenticates"
  organizer_profiles ||--o{ events : "hosts"
  events ||--o{ ticket_types : "defines"
  events ||--o{ event_assignments : "assigns"
  users ||--o{ event_assignments : "staffed"
  events ||--o{ bookings : "receives"
  users ||--o{ bookings : "books"
  bookings ||--|{ booking_items : "contains"
  bookings ||--o{ payments : "paid_by"
  bookings ||--o{ tickets : "issues"
  tickets ||--o| check_ins : "redeemed_at"
  bookings ||--o| refund_requests : "refunded_via"
  organizer_profiles ||--|| organizer_balances : "tracks"
  organizer_profiles ||--o{ payout_accounts : "withdraws_to"
  organizer_profiles ||--o{ payout_requests : "requests"
  ledger_transactions ||--|{ ledger_entries : "balances"
```

## Table Groups
- **Identity (`000002`):** `users` (`role`, `status`, `organizer_id`, `preferred_locale`), `organizer_profiles` (`approval_status`, `business_name`, `tax_id`, `logo_url`), `sessions`, `password_reset_tokens`.
- **Catalog (`000004`):** `events` (`status`, `category`, `city`, `country`, `location_url`, `is_featured`, `featured_until`, `is_trending`, `popularity_score`, `min_age`, `tags`, `short_code`), `ticket_types` (`price_minor`, `quantity_total`, `quantity_sold`, `sale_start`, `sale_end`), `event_assignments`.
- **Sales & Attendance (`000005`, `000010`):** `bookings` (`channel`, `status`, `subtotal_minor`, `platform_fee_minor`, `total_minor`, `expires_at`), `booking_items`, `payments`, `tickets` (`qr_token`, `status`: `valid|used|cancelled|refunded`, `checked_in_at`, `checked_in_by`), `check_ins`, `refund_requests`.
- **Finance & Platform (`000006`, `000008`, `000011`):** `platform_settings` (`id = 1`, `default_currency`, `platform_fee_bps`, `payout_fee_bps`, `payout_account_schema`, `refund_enabled_for_online`, `refund_enabled_for_pos`, `pos_can_scan`), `payout_accounts` (AES-256-GCM encrypted account number), `payout_requests`, `ledger_transactions`, `ledger_entries`, `organizer_balances`.
