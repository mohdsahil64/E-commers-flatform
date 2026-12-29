UPDATE app_settings
SET value = jsonb_set(
  value,
  '{sections}',
  COALESCE((
    SELECT jsonb_agg(item ORDER BY (item->>'sort_order')::int)
    FROM jsonb_array_elements(value->'sections') item
    WHERE item->>'id' NOT IN ('trending-sellers','summer-collection','winter-collection')
  ), '[]'::jsonb),
  true
),
updated_at = now()
WHERE key='storefront_home_sections';
