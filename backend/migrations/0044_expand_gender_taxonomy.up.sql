-- Expand the gender-scoped fashion taxonomy. Safe to re-run on local/dev DBs.
WITH wanted(code,name,slug,sort_order) AS (VALUES
 ('men','Indian & Festive Wear','men-indian-festive',5),
 ('men','Sports & Activewear','men-sports-activewear',6),
 ('men','Accessories','men-accessories',7),
 ('women','Sports & Activewear','women-sports-activewear',7),
 ('women','Maternity Wear','women-maternity-wear',8),
 ('women','Accessories','women-accessories',9)
)
INSERT INTO categories(gender_id,name,slug,level,sort_order,destination_slug)
SELECT g.id,w.name,w.slug,0,w.sort_order,w.slug FROM wanted w JOIN genders g ON g.code=w.code
WHERE NOT EXISTS (SELECT 1 FROM categories c WHERE c.slug=w.slug);

WITH child(parent_slug,name,slug,sort_order) AS (VALUES
 ('men-indian-festive','Kurtas & Kurta Sets','men-kurtas-kurta-sets',1),
 ('men-indian-festive','Sherwanis','men-sherwanis',2),
 ('men-indian-festive','Nehru Jackets','men-nehru-jackets',3),
 ('men-indian-festive','Dhoti','men-dhoti',4),
 ('men-sports-activewear','Active T-Shirts','men-active-tshirts',1),
 ('men-sports-activewear','Track Pants & Joggers','men-track-pants-joggers',2),
 ('men-sports-activewear','Sports Shorts','men-sports-shorts',3),
 ('men-accessories','Wallets','men-wallets',1),
 ('men-accessories','Belts','men-belts',2),
 ('men-accessories','Caps & Hats','men-caps-hats',3),
 ('men-accessories','Sunglasses','men-sunglasses',4),
 ('women-sports-activewear','Sports Tops','women-sports-tops',1),
 ('women-sports-activewear','Sports Leggings','women-sports-leggings',2),
 ('women-sports-activewear','Sports Bras','women-sports-bras',3),
 ('women-sports-activewear','Sports Shorts','women-sports-shorts',4),
 ('women-maternity-wear','Maternity Dresses','women-maternity-dresses',1),
 ('women-maternity-wear','Maternity Tops','women-maternity-tops',2),
 ('women-maternity-wear','Maternity Bottomwear','women-maternity-bottomwear',3),
 ('women-accessories','Handbags','women-handbags',1),
 ('women-accessories','Jewellery','women-jewellery',2),
 ('women-accessories','Watches','women-watches',3),
 ('women-accessories','Sunglasses','women-sunglasses',4),
 ('boys-clothing','Shirts','boys-shirts',2),
 ('boys-clothing','Shorts','boys-shorts',3),
 ('boys-clothing','Jeans','boys-jeans',4),
 ('boys-clothing','Trousers','boys-trousers',5),
 ('boys-clothing','Clothing Sets','boys-clothing-sets',6),
 ('boys-clothing','Ethnic Wear','boys-ethnic-wear',7),
 ('boys-clothing','Jackets & Sweatshirts','boys-jackets-sweatshirts',8),
 ('boys-clothing','Party Wear','boys-party-wear',9),
 ('girls-clothing','Tops','girls-tops',2),
 ('girls-clothing','T-Shirts','girls-tshirts',3),
 ('girls-clothing','Clothing Sets','girls-clothing-sets',4),
 ('girls-clothing','Ethnic Wear','girls-ethnic-wear',5),
 ('girls-clothing','Skirts','girls-skirts',6),
 ('girls-clothing','Tights & Leggings','girls-tights-leggings',7),
 ('girls-clothing','Party Wear','girls-party-wear',8),
 ('girls-clothing','Jackets & Sweatshirts','girls-jackets-sweatshirts',9)
)
INSERT INTO categories(parent_id,gender_id,name,slug,level,sort_order,destination_slug)
SELECT p.id,p.gender_id,ch.name,ch.slug,1,ch.sort_order,ch.slug
FROM child ch JOIN categories p ON p.slug=ch.parent_slug
WHERE NOT EXISTS (SELECT 1 FROM categories c WHERE c.slug=ch.slug);
