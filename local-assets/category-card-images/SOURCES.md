# ZOLIDO Category Card Image Sources

All new category-card assets in this folder were downloaded from Pexels pages marked Free / Free to use. Pexels standard license: https://www.pexels.com/license/ . Assets are cropped/resized locally for the category-card image area; category records and slugs are unchanged.

| Local file | Pexels photo | Photographer / description |
|---|---:|---|
| women-western.jpg | 37446285 | Irene Constantino — western casual fashion |
| men-indian-festive.jpg | 25786314 | Albin Biju — Indian kurta and pajama |
| men-sports-activewear.jpg | 14219665 | Edgar Santos T. — man exercising in sportswear |
| men-accessories.jpg | 34479698 | Nay Nyo — men's accessories flat lay |
| women-sports-activewear.jpg | 3820345 | RF._.studio — women's activewear / yoga |
| women-maternity-wear.jpg | 17930405 | Anna Raveka — maternity dress portrait |
| women-accessories.jpg | 4506919 | Anna Orlova — handbag and jewellery flat lay |
| girls-bottomwear.jpg | 5693891 | Đặng Thanh Tú — children's clothing flat lay |
| boys-bottomwear.jpg | 5560037 | Amina Filkins — boy in casual outfit and trousers |
| women-bottomwear.jpg | 3873006 | Polina Tankilevitch — women's denim fashion |
| girls-footwear.jpg | 19364720 | Boris Hamer — child fashion outfit |
| boys-footwear.jpg | 6261904 | Antoni Shkraba — children in casual outfits |
| men-footwear.jpg | 14932900 | Maheshwar Reddy — men's sneakers |
| women-footwear.jpg | 8927680 | cottonbro studio — women's heeled sandals |
| boys-innerwear.jpg | 8731337 | cottonbro studio — white undergarments flat lay, product only |
| men-innerwear.jpg | 3993401 | Hana Brannigan — assorted underwear and socks flat lay |
| girls-innerwear.jpg | 5693891 | Đặng Thanh Tú — children's clothing flat lay (non-model product context) |
| women-innerwear.jpg | 8731350 | cottonbro studio — white undergarments flat lay, product only |

Existing assets retained without replacement: men-topwear.jpg, men-bottomwear.jpg (existing category record), women-ethnicwear.jpg, boys-clothing.jpg, girls-clothing.jpg.

Note: Girls' innerwear uses a neutral children's clothing flat lay rather than an adult lingerie/model image.

## Image correction pass (2026-12-29)

| Local file | Source / treatment |
|---|---|
| men-footwear.jpg | Pexels photo 14174467 — single men's sneaker on a clean white background; product-only crop. |
| women-footwear.jpg | Pexels photo 3482571 — white women's heels on soft textile; shoes only, no body/legs. |
| boys-footwear.jpg | Pexels photo 6050910 — kids' teal sneakers, product-only. |
| girls-footwear.jpg | Pexels photo 35528445 — kids' red/white sneakers, product-only. |
| women-innerwear.jpg | Pexels photo 8731361 — pink women's innerwear flat lay, no model. |
| girls-bottomwear.jpg | Pexels photo 31703299 — young girl in wide-leg jeans against a clean studio background; replaced the unrelated mixed outfit flat lay. |
| men-innerwear.jpg | Original ZOLIDO category artwork created locally: three boxer-brief products only, no person/body. |
| boys-innerwear.jpg | Original ZOLIDO category artwork created locally: cotton vest + shorts product-only, no person/body. |
| girls-innerwear.jpg | Original ZOLIDO category artwork created locally: cotton camisole + shorts product-only, no person/body. |



## Real product-photo replacement pass (2026-12-29)

Replaced the earlier illustrative/emoji-like innerwear artwork and unclear footwear images with real product photography. These files were uploaded through the local Admin Catalog Taxonomy image controls and verified against the local public category media endpoint by SHA-256.

| Category slug | Image content | Source |
|---|---|---|
| men-innerwear | Three men's boxer briefs, black/grey/navy flat lay | https://odaunderwear.com/ (image asset: `Mens-underwear-WA.jpg`) |
| boys-innerwear | Blue sleeveless vest and matching boxer briefs, product-only | https://www.cottonilonline.com/products/s22kbss09-colord |
| girls-innerwear | White cotton camisoles and undershorts, product-only | https://apoio.co.in/products/the-basic-bundle |
| men-footwear | Full black low-top men's sneaker, side profile | https://www.ayakcenter.com/sneaker |
| women-footwear | Full grey strappy women's sandal with kitten heel | https://shopecs.com/products/110355381x |

The image content is aligned with the existing Admin taxonomy: each innerwear parent has the nested `Underwear` product type; footwear images remain attached to their existing Men/Women Footwear categories. No category, nested product type, routing, backend code, or production data was changed in this pass.


## Release asset scope

The following locally retained product-page images are not included in the Release 1 Git asset bundle because their reuse rights have not been verified: `men-innerwear.jpg`, `boys-innerwear.jpg`, `girls-innerwear.jpg`, `men-footwear.jpg`, and `women-footwear.jpg`. They remain on the local Mac for reference only. `category-inventory.json` is a local database snapshot containing local record IDs and is also excluded from the release bundle.
