UPDATE categories
SET is_active = TRUE
WHERE gender_id IS NULL
  AND slug IN ('upperwear', 'bottomwear', 'innerwear', 'underwear', 'shoes');

DELETE FROM categories
WHERE slug IN (
  'men-footwear','men-innerwear','men-underwear',
  'women-bottomwear','women-footwear','women-innerwear','women-underwear',
  'boys-bottomwear','boys-footwear','boys-innerwear','boys-underwear',
  'girls-bottomwear','girls-footwear','girls-innerwear','girls-underwear'
);
