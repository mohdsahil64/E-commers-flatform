ALTER TABLE orders DROP COLUMN IF EXISTS platform_fee_total;
UPDATE app_settings SET value = value - 'platform_fee_amount' WHERE key = 'storefront_policy';
