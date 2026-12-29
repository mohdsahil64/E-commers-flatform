-- Extend storefront homepage configuration with automatic seller and seasonal feeds.
UPDATE app_settings
SET value = jsonb_set(
  value,
  '{sections}',
  (
    SELECT jsonb_agg(item ORDER BY (item->>'sort_order')::int)
    FROM (
      SELECT value AS item
      FROM jsonb_array_elements(value->'sections')
      UNION ALL
      SELECT '{"id":"trending-sellers","title":"Trending Sellers","visible":true,"sort_order":3,"feed":"seller-popularity","view_all_label":"View all","view_all_url":"/search?sort=popularity"}'::jsonb
      WHERE NOT EXISTS (SELECT 1 FROM jsonb_array_elements(value->'sections') x WHERE x->>'id'='trending-sellers')
      UNION ALL
      SELECT '{"id":"summer-collection","title":"Summer Collection","visible":true,"sort_order":4,"feed":"summer","view_all_label":"View all","view_all_url":"/search?season=summer&sort=popularity"}'::jsonb
      WHERE NOT EXISTS (SELECT 1 FROM jsonb_array_elements(value->'sections') x WHERE x->>'id'='summer-collection')
      UNION ALL
      SELECT '{"id":"winter-collection","title":"Winter Collection","visible":true,"sort_order":5,"feed":"winter","view_all_label":"View all","view_all_url":"/search?season=winter&sort=popularity"}'::jsonb
      WHERE NOT EXISTS (SELECT 1 FROM jsonb_array_elements(value->'sections') x WHERE x->>'id'='winter-collection')
    ) merged
  ),
  true
),
updated_at = now()
WHERE key='storefront_home_sections';
