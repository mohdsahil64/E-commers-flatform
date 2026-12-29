ALTER TABLE categories
    ADD COLUMN offer_text TEXT NOT NULL DEFAULT '',
    ADD COLUMN cta_text TEXT NOT NULL DEFAULT 'SHOP NOW',
    ADD COLUMN destination_slug TEXT NOT NULL DEFAULT '',
    ADD COLUMN destination_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN show_on_home BOOLEAN NOT NULL DEFAULT TRUE;
UPDATE categories SET destination_slug = slug WHERE destination_slug = '';
