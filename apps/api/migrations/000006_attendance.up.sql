CREATE TABLE check_ins (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id UUID NOT NULL UNIQUE REFERENCES tickets(id) ON DELETE RESTRICT,
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE RESTRICT,
    scanner_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    method VARCHAR(10) NOT NULL DEFAULT 'qr' CHECK (method IN ('qr', 'manual')),
    checked_in_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_check_ins_event ON check_ins (event_id, checked_in_at DESC);
CREATE INDEX idx_check_ins_scanner ON check_ins (scanner_id, checked_in_at DESC);
