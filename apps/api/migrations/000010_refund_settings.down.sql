DROP TABLE IF EXISTS refund_requests;

ALTER TABLE platform_settings
    DROP COLUMN refund_enabled_for_online;

ALTER TABLE platform_settings
    DROP COLUMN refund_enabled_for_pos;

ALTER TABLE platform_settings
    DROP COLUMN refund_min_take_percent_bps;
