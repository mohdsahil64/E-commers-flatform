-- =====================================================================
-- Performance indexes for the hottest read paths.
--
-- Each index matches a real query (WHERE + ORDER BY) so Postgres can read
-- rows already sorted instead of scanning and sorting the whole table.
-- Single-column indexes that already exist (0001-0033) are not repeated.
--
-- Note: migrations run inside a transaction, so CONCURRENTLY is not used.
-- On a large live DB, run this file during low traffic (index builds take a
-- short write lock per table).
-- =====================================================================

-- ---- Storefront / catalogue ------------------------------------------------

-- Cheapest active listing per product (storefront price + seller pick).
CREATE INDEX IF NOT EXISTS ix_seller_listings_product_active_price
    ON seller_listings (product_id, selling_price)
    WHERE status = 'active';

-- Main photo lookup + photo count (used on every product card and the
-- "3 photos to go live" rule).
CREATE INDEX IF NOT EXISTS ix_product_images_product_order
    ON product_images (product_id, is_primary DESC, sort_order);

-- Storefront only lists approved products; newest-first listing.
CREATE INDEX IF NOT EXISTS ix_products_approved_created
    ON products (created_at DESC)
    WHERE status = 'approved';

-- Category / gender browse pages on approved products.
CREATE INDEX IF NOT EXISTS ix_products_approved_category
    ON products (category_id, created_at DESC)
    WHERE status = 'approved';
CREATE INDEX IF NOT EXISTS ix_products_approved_gender
    ON products (gender_id, created_at DESC)
    WHERE status = 'approved';

-- Seller "My products" list (newest first, optional status filter).
CREATE INDEX IF NOT EXISTS ix_products_seller_created
    ON products (created_by_seller, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_products_seller_status_created
    ON products (created_by_seller, status, created_at DESC);

-- Admin product list filtered by status.
CREATE INDEX IF NOT EXISTS ix_products_status_created
    ON products (status, created_at DESC);

-- Product page reviews (approved, newest first).
CREATE INDEX IF NOT EXISTS ix_reviews_product_status_created
    ON reviews (product_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_reviews_status_created
    ON reviews (status, created_at DESC);

-- ---- Orders ----------------------------------------------------------------

-- Customer "My orders" (newest first).
CREATE INDEX IF NOT EXISTS ix_orders_customer_created
    ON orders (customer_id, created_at DESC);

-- Admin order list filtered by status.
CREATE INDEX IF NOT EXISTS ix_orders_status_created
    ON orders (status, created_at DESC);

-- Background job: release stock of unpaid orders older than 30 min.
CREATE INDEX IF NOT EXISTS ix_orders_pending_payment_created
    ON orders (created_at)
    WHERE status = 'pending_payment';

-- Seller order list + "items of this order for this seller".
CREATE INDEX IF NOT EXISTS ix_order_items_seller_created
    ON order_items (seller_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_order_items_order_seller
    ON order_items (order_id, seller_id);
CREATE INDEX IF NOT EXISTS ix_order_items_seller_status
    ON order_items (seller_id, item_status);

-- Order timeline.
CREATE INDEX IF NOT EXISTS ix_order_status_history_order_created
    ON order_status_history (order_id, created_at);

-- ---- Shipments / returns / refunds ----------------------------------------

CREATE INDEX IF NOT EXISTS ix_shipments_seller_created
    ON shipments (seller_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_tracking_events_shipment_created
    ON shipment_tracking_events (shipment_id, created_at);

CREATE INDEX IF NOT EXISTS ix_returns_seller_created
    ON returns (seller_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_returns_status_created
    ON returns (status, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_returns_customer_created
    ON returns (customer_id, created_at DESC);

CREATE INDEX IF NOT EXISTS ix_refunds_return_created
    ON refunds (return_id, created_at DESC);

-- ---- Users / auth / notifications -----------------------------------------

-- Notification bell list (newest first) + unread badge count.
CREATE INDEX IF NOT EXISTS ix_notifications_user_created
    ON notifications (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_notifications_user_unread
    ON notifications (user_id)
    WHERE is_read = FALSE;

-- Active refresh tokens per user (logout-all / session list).
CREATE INDEX IF NOT EXISTS ix_refresh_tokens_user_active
    ON refresh_tokens (user_id, expires_at)
    WHERE revoked_at IS NULL;

-- Login by email is case-insensitive in many flows.
CREATE INDEX IF NOT EXISTS ix_users_lower_email
    ON users (lower(email));

-- ---- Settlements -----------------------------------------------------------

CREATE INDEX IF NOT EXISTS ix_settlements_seller_created
    ON seller_settlements (seller_id, created_at DESC);

-- Refresh planner statistics so the new indexes are used right away.
ANALYZE products;
ANALYZE product_images;
ANALYZE seller_listings;
ANALYZE orders;
ANALYZE order_items;
ANALYZE notifications;
