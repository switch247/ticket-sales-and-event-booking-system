ALTER TABLE events
    DROP COLUMN currency;

DROP INDEX IF EXISTS idx_events_currency;
