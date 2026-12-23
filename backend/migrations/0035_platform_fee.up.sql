ALTER TABLE orders ADD COLUMN IF NOT EXISTS platform_fee_total NUMERIC(12,2) NOT NULL DEFAULT 0;
UPDATE app_settings SET value = jsonb_set(COALESCE(value, '{}'::jsonb), '{platform_fee_amount}', '23'::jsonb, true) WHERE key = 'storefront_policy';
