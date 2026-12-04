ALTER TABLE events
    ADD COLUMN currency CHAR(3) NOT NULL DEFAULT 'ETB';

CREATE INDEX idx_events_currency ON events (currency);
