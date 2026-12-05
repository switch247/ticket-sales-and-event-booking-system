CREATE TABLE payout_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID NOT NULL REFERENCES organizer_profiles(id) ON DELETE CASCADE,
    label VARCHAR(120) NOT NULL,
    account_name VARCHAR(200) NOT NULL,
    account_number_encrypted TEXT NOT NULL,
    account_number_last4 CHAR(4) NOT NULL,
    bank_code VARCHAR(40),
    bank_name VARCHAR(120),
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payout_accounts_organizer ON payout_accounts (organizer_id, status);
CREATE UNIQUE INDEX uq_payout_accounts_one_default
    ON payout_accounts (organizer_id) WHERE is_default = TRUE AND status = 'active';

CREATE TABLE payout_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID NOT NULL REFERENCES organizer_profiles(id) ON DELETE RESTRICT,
    payout_account_id UUID NOT NULL REFERENCES payout_accounts(id) ON DELETE RESTRICT,
    amount_minor BIGINT NOT NULL CHECK (amount_minor > 0),
    currency CHAR(3) NOT NULL DEFAULT 'ETB',
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'processing', 'approved', 'rejected', 'cancelled', 'failed')),
    admin_notes TEXT,
    disbursement_ref VARCHAR(120),
    failure_reason TEXT,
    requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ,
    idempotency_key VARCHAR(120) UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payout_requests_organizer ON payout_requests (organizer_id, requested_at DESC);
CREATE INDEX idx_payout_requests_status ON payout_requests (status, requested_at);

CREATE TABLE ledger_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kind VARCHAR(20) NOT NULL CHECK (kind IN ('sale', 'payout', 'refund', 'adjustment')),
    source_type VARCHAR(40) NOT NULL,
    source_id UUID NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_ledger_transactions_source UNIQUE (kind, source_type, source_id)
);

CREATE INDEX idx_ledger_transactions_created ON ledger_transactions (created_at DESC);

CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL REFERENCES ledger_transactions(id) ON DELETE CASCADE,
    account_type VARCHAR(30) NOT NULL
        CHECK (account_type IN ('organizer_payable', 'platform_revenue', 'online_clearing', 'cash_clearing', 'payout_clearing')),
    organizer_id UUID REFERENCES organizer_profiles(id) ON DELETE RESTRICT,
    amount_minor BIGINT NOT NULL CHECK (amount_minor <> 0),
    currency CHAR(3) NOT NULL DEFAULT 'ETB',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ledger_entries_transaction ON ledger_entries (transaction_id);
CREATE INDEX idx_ledger_entries_organizer ON ledger_entries (organizer_id, created_at DESC) WHERE organizer_id IS NOT NULL;
CREATE INDEX idx_ledger_entries_account ON ledger_entries (account_type, created_at DESC);

CREATE TABLE organizer_balances (
    organizer_id UUID PRIMARY KEY REFERENCES organizer_profiles(id) ON DELETE CASCADE,
    currency CHAR(3) NOT NULL DEFAULT 'ETB',
    balance_minor BIGINT NOT NULL DEFAULT 0 CHECK (balance_minor >= 0),
    reserved_minor BIGINT NOT NULL DEFAULT 0 CHECK (reserved_minor >= 0),
    lifetime_gross_minor BIGINT NOT NULL DEFAULT 0 CHECK (lifetime_gross_minor >= 0),
    lifetime_fees_minor BIGINT NOT NULL DEFAULT 0 CHECK (lifetime_fees_minor >= 0),
    lifetime_payouts_minor BIGINT NOT NULL DEFAULT 0 CHECK (lifetime_payouts_minor >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_organizer_balances_reserved CHECK (reserved_minor <= balance_minor)
);

CREATE TRIGGER trg_payout_accounts_updated_at
    BEFORE UPDATE ON payout_accounts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_payout_requests_updated_at
    BEFORE UPDATE ON payout_requests
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_organizer_balances_updated_at
    BEFORE UPDATE ON organizer_balances
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
