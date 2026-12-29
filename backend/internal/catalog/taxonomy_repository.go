package catalog

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TaxonomyRepository provides access to genders, categories, brands and attributes.
type TaxonomyRepository struct {
	pool *pgxpool.Pool
}

// NewTaxonomyRepository builds a TaxonomyRepository.
func NewTaxonomyRepository(pool *pgxpool.Pool) *TaxonomyRepository {
	return &TaxonomyRepository{pool: pool}
}

// ListGenders returns active genders ordered for navigation.
func (r *TaxonomyRepository) ListGenders(ctx context.Context) ([]Gender, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, code, name, sort_order, is_active
		FROM genders WHERE is_active = TRUE ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Gender
	for rows.Next() {
		var g Gender
		if err := rows.Scan(&g.ID, &g.Code, &g.Name, &g.SortOrder, &g.IsActive); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// CreateDepartment adds a top-level storefront department. The legacy genders
// table remains the compatibility store for existing product/category foreign keys.
func (r *TaxonomyRepository) CreateDepartment(ctx context.Context, name, code string, sortOrder int) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `INSERT INTO genders (code,name,sort_order,is_active)
 VALUES ($1,$2,$3,TRUE) RETURNING id`, code, name, sortOrder).Scan(&id)
	return id, err
}

// ListCategories returns all active categories (flat). Callers can build a tree.
func (r *TaxonomyRepository) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, parent_id, gender_id, name, slug, level, description,
		       image_key, offer_text, cta_text, destination_slug, destination_url, show_on_home, heading_font_size,offer_font_size,button_font_size,heading_font_family,offer_font_family,button_font_family,heading_color,offer_color,button_text_color,button_bg_color,card_bg_color,card_border_color, sort_order, is_active
		FROM categories WHERE is_active = TRUE
		ORDER BY level, sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.ParentID, &c.GenderID, &c.Name, &c.Slug,
			&c.Level, &c.Description, &c.ImageKey, &c.OfferText, &c.CTAText, &c.DestinationSlug, &c.DestinationURL, &c.ShowOnHome, &c.HeadingFontSize, &c.OfferFontSize, &c.ButtonFontSize, &c.HeadingFontFamily, &c.OfferFontFamily, &c.ButtonFontFamily, &c.HeadingColor, &c.OfferColor, &c.ButtonTextColor, &c.ButtonBgColor, &c.CardBgColor, &c.CardBorderColor, &c.SortOrder, &c.IsActive); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListAllCategories includes inactive records for the admin editor.
func (r *TaxonomyRepository) ListAllCategories(ctx context.Context) ([]Category, error) {
	rows, err := r.pool.Query(ctx, `SELECT id,parent_id,gender_id,name,slug,level,description,image_key,offer_text,cta_text,destination_slug,destination_url,show_on_home,heading_font_size,offer_font_size,button_font_size,heading_font_family,offer_font_family,button_font_family,heading_color,offer_color,button_text_color,button_bg_color,card_bg_color,card_border_color,sort_order,is_active FROM categories ORDER BY level,sort_order,name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.ParentID, &c.GenderID, &c.Name, &c.Slug, &c.Level, &c.Description, &c.ImageKey, &c.OfferText, &c.CTAText, &c.DestinationSlug, &c.DestinationURL, &c.ShowOnHome, &c.HeadingFontSize, &c.OfferFontSize, &c.ButtonFontSize, &c.HeadingFontFamily, &c.OfferFontFamily, &c.ButtonFontFamily, &c.HeadingColor, &c.OfferColor, &c.ButtonTextColor, &c.ButtonBgColor, &c.CardBgColor, &c.CardBorderColor, &c.SortOrder, &c.IsActive); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func (r *TaxonomyRepository) SetCategoryActive(ctx context.Context, id string, active bool) error {
	_, err := r.pool.Exec(ctx, `UPDATE categories SET is_active=$2 WHERE id=$1`, id, active)
	return err
}

// SetCategoryImageKey updates only the image reference for one category.
func (r *TaxonomyRepository) SetCategoryImageKey(ctx context.Context, id string, imageKey *string) (*Category, error) {
	var c Category
	err := r.pool.QueryRow(ctx, `
		UPDATE categories SET image_key = $2
		WHERE id = $1
		RETURNING id, parent_id, gender_id, name, slug, level, description, image_key, offer_text, cta_text, destination_slug, destination_url, show_on_home, heading_font_size,offer_font_size,button_font_size,heading_font_family,offer_font_family,button_font_family,heading_color,offer_color,button_text_color,button_bg_color,card_bg_color,card_border_color, sort_order, is_active`, id, imageKey).
		Scan(&c.ID, &c.ParentID, &c.GenderID, &c.Name, &c.Slug, &c.Level, &c.Description, &c.ImageKey, &c.OfferText, &c.CTAText, &c.DestinationSlug, &c.DestinationURL, &c.ShowOnHome, &c.HeadingFontSize, &c.OfferFontSize, &c.ButtonFontSize, &c.HeadingFontFamily, &c.OfferFontFamily, &c.ButtonFontFamily, &c.HeadingColor, &c.OfferColor, &c.ButtonTextColor, &c.ButtonBgColor, &c.CardBgColor, &c.CardBorderColor, &c.SortOrder, &c.IsActive)
	if err == pgx.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// UpdateCategoryCard updates homepage merchandising settings for one category.
func (r *TaxonomyRepository) UpdateCategoryCard(ctx context.Context, c Category) error {
	_, err := r.pool.Exec(ctx, `UPDATE categories SET offer_text=$2, cta_text=$3, destination_url=$4, show_on_home=$5,
		heading_font_size=$6, offer_font_size=$7, button_font_size=$8,
		heading_font_family=$9, offer_font_family=$10, button_font_family=$11,
		heading_color=$12, offer_color=$13, button_text_color=$14, button_bg_color=$15,
		card_bg_color=$16, card_border_color=$17 WHERE id=$1`,
		c.ID, c.OfferText, c.CTAText, c.DestinationURL, c.ShowOnHome,
		c.HeadingFontSize, c.OfferFontSize, c.ButtonFontSize,
		c.HeadingFontFamily, c.OfferFontFamily, c.ButtonFontFamily,
		c.HeadingColor, c.OfferColor, c.ButtonTextColor, c.ButtonBgColor, c.CardBgColor, c.CardBorderColor)
	return err
}

// BuildTree assembles a nested category tree from a flat list. Build the
// parent/child index first, then materialize roots so children are not lost
// when a root value is copied before its descendants are attached.
func BuildTree(flat []Category) []Category {
	byID := make(map[string]Category, len(flat))
	childrenByParent := make(map[string][]string, len(flat))
	var rootIDs []string

	for _, category := range flat {
		category.Children = nil
		byID[category.ID] = category
	}
	for _, category := range flat {
		if category.ParentID == nil {
			rootIDs = append(rootIDs, category.ID)
			continue
		}
		parentID := *category.ParentID
		if _, ok := byID[parentID]; !ok {
			// Preserve orphaned categories as roots instead of hiding them.
			rootIDs = append(rootIDs, category.ID)
			continue
		}
		childrenByParent[parentID] = append(childrenByParent[parentID], category.ID)
	}

	var build func(string, map[string]bool) Category
	build = func(id string, path map[string]bool) Category {
		category := byID[id]
		if path[id] {
			return category
		}
		nextPath := make(map[string]bool, len(path)+1)
		for seen := range path {
			nextPath[seen] = true
		}
		nextPath[id] = true
		for _, childID := range childrenByParent[id] {
			category.Children = append(category.Children, build(childID, nextPath))
		}
		return category
	}

	roots := make([]Category, 0, len(rootIDs))
	for _, id := range rootIDs {
		roots = append(roots, build(id, map[string]bool{}))
	}
	return roots
}

// GetCategoryByID returns a category by its ID, including inactive records for admin validation.
func (r *TaxonomyRepository) GetCategoryByID(ctx context.Context, id string) (*Category, error) {
	var c Category
	err := r.pool.QueryRow(ctx, `
		SELECT id, parent_id, gender_id, name, slug, level, description,
		       image_key, offer_text, cta_text, destination_slug, destination_url, show_on_home, heading_font_size,offer_font_size,button_font_size,heading_font_family,offer_font_family,button_font_family,heading_color,offer_color,button_text_color,button_bg_color,card_bg_color,card_border_color, sort_order, is_active
		FROM categories WHERE id = $1`, id).
		Scan(&c.ID, &c.ParentID, &c.GenderID, &c.Name, &c.Slug, &c.Level,
			&c.Description, &c.ImageKey, &c.OfferText, &c.CTAText, &c.DestinationSlug, &c.DestinationURL, &c.ShowOnHome, &c.HeadingFontSize, &c.OfferFontSize, &c.ButtonFontSize, &c.HeadingFontFamily, &c.OfferFontFamily, &c.ButtonFontFamily, &c.HeadingColor, &c.OfferColor, &c.ButtonTextColor, &c.ButtonBgColor, &c.CardBgColor, &c.CardBorderColor, &c.SortOrder, &c.IsActive)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// CategoryNameExists checks for a sibling with the same normalized name and gender.
func (r *TaxonomyRepository) CategoryNameExists(ctx context.Context, parentID, genderID *string, name string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM categories
			WHERE parent_id IS NOT DISTINCT FROM $1
			  AND gender_id IS NOT DISTINCT FROM $2
			  AND lower(trim(name)) = lower(trim($3))
			  AND is_active = TRUE
		)`, parentID, genderID, name).Scan(&exists)
	return exists, err
}

// GetCategoryBySlug returns a single category by its slug.
func (r *TaxonomyRepository) GetCategoryBySlug(ctx context.Context, slug string) (*Category, error) {
	var c Category
	err := r.pool.QueryRow(ctx, `
		SELECT id, parent_id, gender_id, name, slug, level, description,
		       image_key, offer_text, cta_text, destination_slug, destination_url, show_on_home, heading_font_size,offer_font_size,button_font_size,heading_font_family,offer_font_family,button_font_family,heading_color,offer_color,button_text_color,button_bg_color,card_bg_color,card_border_color, sort_order, is_active
		FROM categories WHERE slug = $1 AND is_active = TRUE`, slug).
		Scan(&c.ID, &c.ParentID, &c.GenderID, &c.Name, &c.Slug, &c.Level,
			&c.Description, &c.ImageKey, &c.OfferText, &c.CTAText, &c.DestinationSlug, &c.DestinationURL, &c.ShowOnHome, &c.HeadingFontSize, &c.OfferFontSize, &c.ButtonFontSize, &c.HeadingFontFamily, &c.OfferFontFamily, &c.ButtonFontFamily, &c.HeadingColor, &c.OfferColor, &c.ButtonTextColor, &c.ButtonBgColor, &c.CardBgColor, &c.CardBorderColor, &c.SortOrder, &c.IsActive)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// CreateCategory inserts a category (admin).
func (r *TaxonomyRepository) CreateCategory(ctx context.Context, c Category) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO categories (parent_id, gender_id, name, slug, level, description, sort_order, is_active)
		VALUES ($1,$2,$3,$4,$5,$6,$7,COALESCE($8,TRUE))
		RETURNING id`,
		c.ParentID, c.GenderID, c.Name, c.Slug, c.Level, c.Description, c.SortOrder, c.IsActive).Scan(&id)
	return id, err
}

// ListBrands returns active brands.
func (r *TaxonomyRepository) ListBrands(ctx context.Context) ([]Brand, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, slug, logo_key, is_active
		FROM brands WHERE is_active = TRUE ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Brand
	for rows.Next() {
		var b Brand
		if err := rows.Scan(&b.ID, &b.Name, &b.Slug, &b.LogoKey, &b.IsActive); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// ListAttributes returns attributes with their values.
func (r *TaxonomyRepository) ListAttributes(ctx context.Context) ([]Attribute, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, code, name, input_type, is_variant, is_filterable, sort_order
		FROM attributes ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	attrs := []Attribute{}
	index := map[string]int{}
	for rows.Next() {
		var a Attribute
		if err := rows.Scan(&a.ID, &a.Code, &a.Name, &a.InputType, &a.IsVariant,
			&a.IsFilterable, &a.SortOrder); err != nil {
			return nil, err
		}
		a.Values = []AttributeValue{}
		index[a.ID] = len(attrs)
		attrs = append(attrs, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	vrows, err := r.pool.Query(ctx, `
		SELECT id, attribute_id, value, display_value, meta, sort_order
		FROM attribute_values ORDER BY sort_order, value`)
	if err != nil {
		return nil, err
	}
	defer vrows.Close()
	for vrows.Next() {
		var v AttributeValue
		if err := vrows.Scan(&v.ID, &v.AttributeID, &v.Value, &v.DisplayValue, &v.Meta, &v.SortOrder); err != nil {
			return nil, err
		}
		if i, ok := index[v.AttributeID]; ok {
			attrs[i].Values = append(attrs[i].Values, v)
		}
	}
	return attrs, vrows.Err()
}
