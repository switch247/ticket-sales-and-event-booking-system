-- Payout accounts support two institution types: Ethiopian bank accounts and
-- mobile wallets (Telebirr, CBE Birr, etc.). The concrete field list and the
-- selectable institutions are configurable through
-- platform_settings.payout_account_schema so admins can edit them later.
ALTER TABLE payout_accounts
    ADD COLUMN account_type VARCHAR(20) NOT NULL DEFAULT 'bank'
        CHECK (account_type IN ('bank', 'wallet'));

CREATE INDEX idx_payout_accounts_type ON payout_accounts (organizer_id, account_type);

UPDATE platform_settings
SET payout_account_schema = '{
  "version": 1,
  "types": [
    {
      "value": "bank",
      "label": "Bank account",
      "institution_source": "banks",
      "fields": [
        {"key": "bank_code", "label": "Bank", "type": "select", "required": true},
        {"key": "account_name", "label": "Account holder name", "type": "text", "required": true},
        {"key": "account_number", "label": "Account number", "type": "text", "required": true}
      ]
    },
    {
      "value": "wallet",
      "label": "Mobile wallet",
      "institution_source": "wallets",
      "fields": [
        {"key": "provider_code", "label": "Wallet provider", "type": "select", "required": true},
        {"key": "account_name", "label": "Wallet holder name", "type": "text", "required": true},
        {"key": "account_number", "label": "Wallet number", "type": "text", "required": true}
      ]
    }
  ],
  "banks": [
    {"code": "cbe", "name": "Commercial Bank of Ethiopia"},
    {"code": "awash", "name": "Awash Bank"},
    {"code": "dashen", "name": "Dashen Bank"},
    {"code": "abyssinia", "name": "Bank of Abyssinia"},
    {"code": "wegagen", "name": "Wegagen Bank"},
    {"code": "united", "name": "United Bank"},
    {"code": "nib", "name": "Nib International Bank"},
    {"code": "coop_oromia", "name": "Cooperative Bank of Oromia"},
    {"code": "lion", "name": "Lion International Bank"},
    {"code": "zemen", "name": "Zemen Bank"},
    {"code": "berhan", "name": "Berhan Bank"},
    {"code": "abay", "name": "Abay Bank"},
    {"code": "addis", "name": "Addis International Bank"},
    {"code": "enat", "name": "Enat Bank"},
    {"code": "hijra", "name": "Hijra Bank"},
    {"code": "amhara", "name": "Amhara Bank"}
  ],
  "wallets": [
    {"code": "telebirr", "name": "Telebirr"},
    {"code": "cbebirr", "name": "CBE Birr"},
    {"code": "amole", "name": "Amole"},
    {"code": "mpesa", "name": "M-Pesa"},
    {"code": "ebirr", "name": "eBirr"}
  ]
}'::jsonb
WHERE id = 1 AND payout_account_schema = '[]'::jsonb;
