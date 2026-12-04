# TicketFlow — Functional & Technical Specification

## 1. User Roles & Permissions
| Role | Workspace | Capabilities |
| --- | --- | --- |
| `attendee` | Public | Browse/search events, reserve & pay bookings, view QR tickets, request refunds, edit profile, delete own account. |
| `organizer` | Organizer | Create/edit/publish/cancel own events (only when `approval_status == approved`), configure ticket tiers, create/assign POS & Scanner staff, view sales/attendance, manage payout accounts, request payouts, approve/reject attendee refund requests. |
| `pos` | Organizer Ops | Sell walk-in cash tickets (`POST /api/v1/bookings/pos`) for **assigned events only**; edit own name/password; optionally check in tickets when `platform_settings.pos_can_scan == true`. |
| `scanner` | Organizer Ops | Validate and check in QR tickets (`valid` → `used`) for **assigned events only**; offline queue sync; edit own name/password. |
| `admin` | Admin Console | Approve/reject organizers, view all users/organizers/events/sales, cancel events (ToS moderation), set time-limited featured events (`featured_until`), approve/reject payouts, verify ledger reconciliation, configure `platform_settings`. |

## 2. Core Business Rules
- **Organizer Approval Gate:** Unapproved organizers see a verification banner on `/organizer` and cannot create or publish events (`403 Forbidden`).
- **Event Expiration & Ordering:** Public catalog lists upcoming active events (`end_at > NOW()`) first (`start_at ASC`), followed by expired events (`end_at <= NOW()`, `start_at DESC`). Expired events display an `Expired` badge and block ticket reservations (`EVENT_CONFLICT`).
- **Featured & Trending Events:**
  - `AdminSetFeatured` sets `is_featured` and `featured_until` (`24h`, `3d`, `7d`, `14d`, `30d`). Expired `featured_until` timestamps automatically stop surfacing as featured.
  - `TrendingWorker` recalculates `popularity_score` every 10 minutes (`24h * 5 + 7d * 2 + all-time`) and marks the top 10 active upcoming events `is_trending = true`.
- **Atomic Inventory & Ticket Lifecycle:** Ticket reservations lock `ticket_types` rows (`SELECT ... FOR UPDATE`), expire after 15 minutes if unpaid (`ExpirationReaper`), and generate unique QR tokens (`valid` → `used` upon check-in, or `refunded` / `cancelled`).
- **Double-Entry Financial Ledger:** Every paid sale, refund reversal, and approved payout posts balanced debit/credit entries in `ledger_transactions` and `ledger_entries`, keeping `organizer_balances` in sync.
