ALTER TABLE categories
    DROP COLUMN IF EXISTS show_on_home,
    DROP COLUMN IF EXISTS destination_url,
    DROP COLUMN IF EXISTS destination_slug,
    DROP COLUMN IF EXISTS cta_text,
    DROP COLUMN IF EXISTS offer_text;
