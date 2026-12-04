# TicketFlow — Admin & Operations Runbook

## CLI Utilities (`apps/api/cmd/`)
```powershell
cd apps/api

# 1. Apply SQL migrations
go run ./cmd/migrate up

# 2. Create an administrator account (admins are CLI-only)
go run ./cmd/admin -email admin@ticketflow.local -password "Admin123!ChangeMe" -name "Platform Admin"

# 3. Idempotent demo data seed (69 organizers, 163 events, 30+ sales, 10+ payouts)
go run ./cmd/seed
```

## Operational Procedures
1. **Organizer Approvals:** Review pending applications on `/admin/organizers` (`All / Pending / Approved / Rejected / Suspended`) and inspect `/admin/organizers/:id`.
2. **Event Moderation & Featuring:** Inspect event content on `/admin/events/:id` (`Public Preview` + cover/description), cancel ToS-violating events (`POST /api/v1/admin/events/:id/cancel`), or feature events for `24h`–`30d` (`POST /api/v1/admin/events/:id/feature`).
3. **Platform Settings:** Use `/admin/settings` → **Edit Settings** to adjust `platform_fee_bps`, `payout_fee_bps`, `default_currency`, refund toggles, and `pos_can_scan`.
4. **Treasury Reconciliation:** Verify `is_reconciled == true` and `imbalanced_transaction_count == 0` on `/admin/finance` before approving payouts on `/admin/payouts`.
