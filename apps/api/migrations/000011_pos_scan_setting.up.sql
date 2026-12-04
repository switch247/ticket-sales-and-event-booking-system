-- Add admin-configurable permission allowing POS staff to scan tickets
ALTER TABLE platform_settings
    ADD COLUMN IF NOT EXISTS pos_can_scan BOOLEAN NOT NULL DEFAULT FALSE;
