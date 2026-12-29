ALTER TABLE categories
    ADD COLUMN heading_font_size INTEGER NOT NULL DEFAULT 14,
    ADD COLUMN offer_font_size INTEGER NOT NULL DEFAULT 20,
    ADD COLUMN button_font_size INTEGER NOT NULL DEFAULT 12,
    ADD COLUMN heading_font_family TEXT NOT NULL DEFAULT 'Outfit',
    ADD COLUMN offer_font_family TEXT NOT NULL DEFAULT 'Cormorant Garamond',
    ADD COLUMN button_font_family TEXT NOT NULL DEFAULT 'Outfit',
    ADD COLUMN heading_color TEXT NOT NULL DEFAULT '#241D1B',
    ADD COLUMN offer_color TEXT NOT NULL DEFAULT '#641E2B',
    ADD COLUMN button_text_color TEXT NOT NULL DEFAULT '#FFFDF8',
    ADD COLUMN button_bg_color TEXT NOT NULL DEFAULT '#641E2B',
    ADD COLUMN card_bg_color TEXT NOT NULL DEFAULT '#FFFDF8',
    ADD COLUMN card_border_color TEXT NOT NULL DEFAULT '#C6A15B';
