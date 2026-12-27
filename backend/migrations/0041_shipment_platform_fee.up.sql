-- Platform fee carried by a shipment: the order's fee rides on its first live
-- shipment, and for COD it is part of the amount the courier collects.
ALTER TABLE shipments ADD COLUMN IF NOT EXISTS platform_fee NUMERIC(12,2) NOT NULL DEFAULT 0;
