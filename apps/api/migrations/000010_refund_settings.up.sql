-- Add refund policy settings to platform_settings
ALTER TABLE platform_settings
    ADD COLUMN refund_enabled_for_online BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE platform_settings
    ADD COLUMN refund_enabled_for_pos BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE platform_settings
    ADD COLUMN refund_min_take_percent_bps INTEGER NOT NULL DEFAULT 500
        CHECK (refund_min_take_percent_bps BETWEEN 0 AND 10000);

-- Refund requests from attendees for online bookings
CREATE TABLE refund_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id UUID NOT NULL REFERENCES bookings(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    organizer_id UUID NOT NULL REFERENCES organizer_profiles(id) ON DELETE RESTRICT,
    amount_minor BIGINT NOT NULL CHECK (amount_minor >= 0),
    currency CHAR(3) NOT NULL DEFAULT 'ETB',
    platform_fee_kept_minor BIGINT NOT NULL CHECK (platform_fee_kept_minor >= 0),
    refund_to_attendee_minor BIGINT NOT NULL CHECK (refund_to_attendee_minor >= 0),
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected')),
    admin_notes TEXT,
    requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_refund_requests_booking ON refund_requests (booking_id);
CREATE INDEX idx_refund_requests_user ON refund_requests (user_id);
CREATE INDEX idx_refund_requests_organizer ON refund_requests (organizer_id);
CREATE INDEX idx_refund_requests_status ON refund_requests (status);

CREATE TRIGGER trg_refund_requests_updated_at
    BEFORE UPDATE ON refund_requests
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
