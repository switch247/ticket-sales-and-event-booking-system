DROP TABLE IF EXISTS check_in_conflicts;

ALTER TABLE platform_settings
    DROP COLUMN IF EXISTS exchange_rates;

ALTER TABLE organizer_balances DROP CONSTRAINT IF EXISTS organizer_balances_pkey;
ALTER TABLE organizer_balances ADD PRIMARY KEY (organizer_id);
