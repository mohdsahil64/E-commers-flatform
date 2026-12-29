ALTER TABLE categories
    DROP COLUMN IF EXISTS card_border_color,
    DROP COLUMN IF EXISTS card_bg_color,
    DROP COLUMN IF EXISTS button_bg_color,
    DROP COLUMN IF EXISTS button_text_color,
    DROP COLUMN IF EXISTS offer_color,
    DROP COLUMN IF EXISTS heading_color,
    DROP COLUMN IF EXISTS button_font_family,
    DROP COLUMN IF EXISTS offer_font_family,
    DROP COLUMN IF EXISTS heading_font_family,
    DROP COLUMN IF EXISTS button_font_size,
    DROP COLUMN IF EXISTS offer_font_size,
    DROP COLUMN IF EXISTS heading_font_size;
