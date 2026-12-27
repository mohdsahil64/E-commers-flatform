-- Replace gender-neutral clothing roots with explicit gender-scoped categories.
-- Existing gender-specific categories and all product/category IDs remain intact.
-- The legacy shared roots were verified to have no direct product links.
WITH additions(gender_code, name, slug, sort_order) AS (
    VALUES
      ('men',   'Footwear', 'men-footwear', 30),
      ('men',   'Innerwear', 'men-innerwear', 40),
      ('women', 'Bottomwear', 'women-bottomwear', 30),
      ('women', 'Footwear', 'women-footwear', 40),
      ('women', 'Innerwear', 'women-innerwear', 50),
      ('boys',  'Bottomwear', 'boys-bottomwear', 20),
      ('boys',  'Footwear', 'boys-footwear', 30),
      ('boys',  'Innerwear', 'boys-innerwear', 40),
      ('girls', 'Bottomwear', 'girls-bottomwear', 20),
      ('girls', 'Footwear', 'girls-footwear', 30),
      ('girls', 'Innerwear', 'girls-innerwear', 40)
)
INSERT INTO categories (gender_id, name, slug, level, sort_order, is_active)
SELECT g.id, a.name, a.slug, 0, a.sort_order, TRUE
FROM additions a
JOIN genders g ON g.code = a.gender_code
ON CONFLICT (slug) DO NOTHING;

-- Underwear remains a distinct product type, but is consistently nested under
-- each gender's Innerwear category rather than being a parallel shared root.
WITH additions(gender_code, slug) AS (
    VALUES
      ('men', 'men-underwear'),
      ('women', 'women-underwear'),
      ('boys', 'boys-underwear'),
      ('girls', 'girls-underwear')
)
INSERT INTO categories (parent_id, gender_id, name, slug, level, sort_order, is_active)
SELECT parent.id, g.id, 'Underwear', a.slug, 1, 1, TRUE
FROM additions a
JOIN genders g ON g.code = a.gender_code
JOIN categories parent ON parent.slug = a.gender_code || '-innerwear'
ON CONFLICT (slug) DO NOTHING;

-- Carry the legacy shared filter/attribute configuration onto the matching
-- gender-scoped destinations before hiding the shared roots.
WITH category_map(source_slug, target_slug) AS (
    VALUES
      ('upperwear','men-topwear'), ('upperwear','women-western'),
      ('upperwear','boys-clothing'), ('upperwear','girls-clothing'),
      ('bottomwear','men-bottomwear'), ('bottomwear','women-bottomwear'),
      ('bottomwear','boys-bottomwear'), ('bottomwear','girls-bottomwear'),
      ('innerwear','men-innerwear'), ('innerwear','women-innerwear'),
      ('innerwear','boys-innerwear'), ('innerwear','girls-innerwear'),
      ('underwear','men-underwear'), ('underwear','women-underwear'),
      ('underwear','boys-underwear'), ('underwear','girls-underwear'),
      ('shoes','men-footwear'), ('shoes','women-footwear'),
      ('shoes','boys-footwear'), ('shoes','girls-footwear')
)
INSERT INTO category_attributes (category_id, attribute_id, is_required, sort_order)
SELECT target.id, ca.attribute_id, ca.is_required, ca.sort_order
FROM category_map m
JOIN categories source ON source.slug = m.source_slug
JOIN category_attributes ca ON ca.category_id = source.id
JOIN categories target ON target.slug = m.target_slug
ON CONFLICT (category_id, attribute_id) DO NOTHING;

-- The old global roots are retained for rollback/reference, but hidden from
-- storefront/admin selection so new products must use a gender-specific tree.
UPDATE categories
SET is_active = FALSE
WHERE gender_id IS NULL
  AND slug IN ('upperwear', 'bottomwear', 'innerwear', 'underwear', 'shoes');
