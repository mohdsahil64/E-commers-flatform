ALTER TABLE seller_pickup_addresses ADD COLUMN IF NOT EXISTS shiprocket_pickup_nickname TEXT NOT NULL DEFAULT '';
