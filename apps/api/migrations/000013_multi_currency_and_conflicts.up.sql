-- 1. Multi-currency organizer balances: allow one balance row per (organizer_id, currency)
ALTER TABLE organizer_balances DROP CONSTRAINT IF EXISTS organizer_balances_pkey;
ALTER TABLE organizer_balances ADD PRIMARY KEY (organizer_id, currency);

-- 2. Admin-configurable exchange rates relative to default_currency (1 <CURRENCY> = X <default_currency>)
ALTER TABLE platform_settings
    ADD COLUMN IF NOT EXISTS exchange_rates JSONB NOT NULL DEFAULT '{"ETB": 1.0, "USD": 168.0, "EUR": 190.0, "GBP": 215.0}'::jsonb;

-- 3. Immutable duplicate/offline check-in conflict log for gate security & visualization
CREATE TABLE IF NOT EXISTS check_in_conflicts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id UUID NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    scanner_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    existing_checked_in_at TIMESTAMPTZ,
    existing_scanner_id UUID REFERENCES users(id) ON DELETE SET NULL,
    reason VARCHAR(120) NOT NULL DEFAULT 'duplicate_scan',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_check_in_conflicts_event ON check_in_conflicts (event_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_check_in_conflicts_ticket ON check_in_conflicts (ticket_id);
