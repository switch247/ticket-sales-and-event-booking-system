# TicketFlow — Data Flows & Concurrency Pipelines

## 1. Atomic Inventory Locking (`CreateBooking` / `CreatePOSSale`)
- Inside a PostgreSQL transaction, `ticket_types` rows are locked with `SELECT ... FOR UPDATE`.
- Quantity checks validate `quantity_sold + requested <= quantity_total` and `quantity <= max_per_order`.
- `quantity_sold` is incremented immediately on reservation; unpaid online reservations expire after 15 minutes and are restored by `ExpirationReaper`.

## 2. Double-Entry Financial Ledger (`PostSaleLedgerTx`, `PostRefundLedgerTx`, `PostPayoutLedgerTx`)

```mermaid
flowchart TD
  Sale["Paid Booking (Online / POS)"] -->|"Debit platform_cash / clearing"| LedgerTx["ledger_transactions"]
  LedgerTx -->|"Credit platform_fee_revenue"| FeeAcc["Platform Revenue"]
  LedgerTx -->|"Credit organizer_payable (net)"| OrgBal["organizer_balances"]
  OrgBal -->|"Request Payout"| Reserve["available -> reserved"]
  Reserve -->|"Admin Approve"| Payout["Debit organizer_payable, Credit payout_clearing"]
  Reserve -->|"Admin Reject"| Release["reserved -> available"]
```

## 3. Background Workers & Real-Time Streams
- **`ExpirationReaper` (`1m` tick):** Finds expired `pending` bookings (`expires_at < NOW()`), marks them `expired`, and decrements `ticket_types.quantity_sold`.
- **`TrendingWorker` (`10m` tick + startup):** Computes `popularity_score = (24h * 5) + (7d * 2) + total` on paid bookings and marks the top 10 active upcoming events `is_trending = true`.
- **Email Queue (`RedisEmailDispatcher`):** Enqueues rendered localized HTML templates (`templates/<locale>/<name>.html`, falling back to `templates/en/`) onto `ticketflow:email_queue` for async SMTP delivery.
- **SSE Availability Stream (`GET /api/v1/events/:id/availability/stream`):** Pushes live ticket-tier `remaining` counts to the Event Detail page.
