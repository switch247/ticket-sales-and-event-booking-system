CREATE TABLE platform_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    default_currency CHAR(3) NOT NULL DEFAULT 'ETB',
    platform_fee_bps INTEGER NOT NULL DEFAULT 500 CHECK (platform_fee_bps BETWEEN 0 AND 10000),
    payout_fee_bps INTEGER NOT NULL DEFAULT 0 CHECK (payout_fee_bps BETWEEN 0 AND 10000),
    timezone VARCHAR(64) NOT NULL DEFAULT 'Africa/Addis_Ababa',
    support_email VARCHAR(255),
    payout_account_schema JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO platform_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

CREATE TRIGGER trg_platform_settings_updated_at
    BEFORE UPDATE ON platform_settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
