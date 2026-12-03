DROP INDEX IF EXISTS idx_payout_accounts_type;

ALTER TABLE payout_accounts
    DROP COLUMN IF EXISTS account_type;

UPDATE platform_settings
SET payout_account_schema = '[]'::jsonb
WHERE id = 1
  AND payout_account_schema->>'version' = '1';
