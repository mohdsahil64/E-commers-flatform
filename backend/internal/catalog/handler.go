package catalog

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/zolido/backend/internal/auth"
	"github.com/zolido/backend/internal/httpx"
	"github.com/zolido/backend/internal/sellers"
)

// Handler exposes catalog endpoints across the three portals.
type Handler struct {
	svc          *Service
	sellerLookup *sellers.Repository // to resolve seller_id from user_id
}

// NewHandler builds a catalog Handler.
func NewHandler(svc *Service, sellerLookup *sellers.Repository) *Handler {
	return &Handler{svc: svc, sellerLookup: sellerLookup}
}

// RegisterPublic mounts unauthenticated storefront routes.
func (h *Handler) RegisterPublic(r fiber.Router) {
	r.Get("/genders", h.listGenders)
	r.Get("/categories", h.categoryTree)
	r.Get("/brands", h.listBrands)
	r.Get("/attributes", h.listAttributes)
	r.Get("/products", h.search)
	r.Get("/products/:slug", h.productBySlug)
	r.Get("/sitemap.xml", h.sitemap)
}

// RegisterSeller mounts seller catalog routes (auth + seller portal enforced by caller).
func (h *Handler) RegisterSeller(r fiber.Router) {
	r.Get("/products", h.sellerListProducts)
	r.Post("/products", h.sellerCreateProduct)
	// Bulk CSV import (specific path before /products/:id).
	sellerKey := func(c *fiber.Ctx) string {
		if p := auth.From(c); p != nil && p.UserID != "" {
			return "seller:" + p.UserID
		}
		return "ip:" + httpx.ClientIP(c)
	}
	importLimit := httpx.KeyLimiter(5, 10*time.Minute, sellerKey,
		"Too many CSV imports. Please wait a few minutes and try again.")
	r.Post("/products/import-csv", importLimit, h.sellerImportCSV)
	r.Get("/products/:id", h.sellerGetProduct)
	r.Put("/products/:id", h.sellerUpdateProduct)
	r.Patch("/products/:id/stock", h.sellerSetStock)
	r.Post("/products/:id/sizes", h.sellerAddSize)
	r.Post("/products/:id/submit", h.sellerSubmitProduct)
	r.Delete("/products/:id", h.sellerDeleteProduct)
}

// RegisterAdmin mounts admin catalog + approval routes.
func (h *Handler) RegisterAdmin(r fiber.Router, manager *auth.Manager) {
	r.Get("/products", auth.RequirePermission(auth.PermProductView), h.adminListProducts)
	r.Get("/products/:id", auth.RequirePermission(auth.PermProductView), h.adminGetProduct)
	r.Post("/products/:id/approve", auth.RequirePermission(auth.PermProductApprove), h.adminApprove)
	r.Post("/products/:id/reject", auth.RequirePermission(auth.PermProductReject), h.adminReject)
	r.Get("/categories", auth.RequirePermission(auth.PermCategoryManage), h.adminCategoryTree)
	r.Post("/departments", auth.RequirePermission(auth.PermCategoryManage), h.adminCreateDepartment)
	r.Post("/categories", auth.RequirePermission(auth.PermCategoryManage), h.adminCreateCategory)
	r.Put("/categories/:id", auth.RequirePermission(auth.PermCategoryManage), h.adminUpdateCategoryImage)
	r.Patch("/categories/:id/card", auth.RequirePermission(auth.PermCategoryManage), h.adminUpdateCategoryCard)
	r.Patch("/categories/:id/visibility", auth.RequirePermission(auth.PermCategoryManage), h.adminSetCategoryVisibility)
}

// ---- public handlers ----

func (h *Handler) listGenders(c *fiber.Ctx) error {
	items, err := h.svc.Genders(c.Context())
	if err != nil {
		return err
	}
	return httpx.OK(c, items)
}

func (h *Handler) categoryTree(c *fiber.Ctx) error {
	tree, err := h.svc.CategoryTree(c.Context())
	if err != nil {
		return err
	}
	return httpx.OK(c, tree)
}

func (h *Handler) listBrands(c *fiber.Ctx) error {
	items, err := h.svc.Brands(c.Context())
	if err != nil {
		return err
	}
	return httpx.OK(c, items)
}

func (h *Handler) listAttributes(c *fiber.Ctx) error {
	items, err := h.svc.Attributes(c.Context())
	if err != nil {
		return err
	}
	return httpx.OK(c, items)
}

func (h *Handler) search(c *fiber.Ctx) error {
	page := queryInt(c, "page", 1)
	size := queryInt(c, "page_size", 24)
	if size <= 0 || size > 100 {
		size = 24
	}
	var inStockFilter *bool
	if raw := strings.TrimSpace(c.Query("in_stock")); raw != "" {
		switch strings.ToLower(raw) {
		case "true", "1":
			v := true
			inStockFilter = &v
		case "false", "0":
			v := false
			inStockFilter = &v
		}
	}
	f := ListingFilter{
		Search:       c.Query("q"),
		GenderCode:   c.Query("gender"),
		CategorySlug: strings.TrimSpace(c.Query("category")),
		CategoryID:   strings.TrimSpace(c.Query("category_id")),
		BrandSlug:    c.Query("brand"),
		SellerSlug:   c.Query("seller"),
		Season:       c.Query("season"),
		Sort:         c.Query("sort"),
		InStock:      inStockFilter,
		Limit:        size,
		Offset:       (page - 1) * size,
	}
	if v := c.Query("min_price"); v != "" {
		if p, err := strconv.ParseFloat(v, 64); err == nil {
			f.MinPrice = &p
		}
	}
	if v := c.Query("max_price"); v != "" {
		if p, err := strconv.ParseFloat(v, 64); err == nil {
			f.MaxPrice = &p
		}
	}

	items, total, err := h.svc.Search(c.Context(), f)
	if err != nil {
		return err
	}
	return httpx.Paginated(c, items, httpx.Meta{
		Page: page, PageSize: size, Total: total,
		TotalPages: totalPages(total, size),
	})
}

func (h *Handler) productBySlug(c *fiber.Ctx) error {
	p, err := h.svc.ProductBySlug(c.Context(), c.Params("slug"))
	if err != nil {
		return err
	}
	return httpx.OK(c, p)
}

// ---- seller handlers ----

// productImageBody is a single image reference (storage key from /uploads).
type productImageBody struct {
	Key string `json:"key"`
	Alt string `json:"alt"`
}

type createProductBody struct {
	Title         string             `json:"title"`
	Description   string             `json:"description"`
	BrandID       *string            `json:"brand_id"`
	BrandName     string             `json:"brand_name"`
	GenderID      *string            `json:"gender_id"`
	CategoryID    *string            `json:"category_id"`
	CategorySlug  string             `json:"category_slug"`
	SubcategoryID *string            `json:"subcategory_id"`
	HSNCode       string             `json:"hsn_code"`
	TaxPercent    float64            `json:"tax_percent"`
	Season        string             `json:"season"`
	SKU           string             `json:"sku"`
	MRP           float64            `json:"mrp"`
	SellingPrice  float64            `json:"selling_price"`
	Discount      float64            `json:"discount_percent"`
	InitialStock  int                `json:"initial_stock"`
	VariantCode   string             `json:"variant_code"`
	Barcode       *string            `json:"barcode"`
	Images        []productImageBody `json:"images"`
	Sizes         []sizeStockBody    `json:"sizes"`
}

// sizeStockBody is one size and its starting stock (e.g. {"size":"M","quantity":10}).
type sizeStockBody struct {
	Size     string `json:"size"`
	Quantity int    `json:"quantity"`
}

func toImageInputs(in []productImageBody) []ImageInput {
	out := make([]ImageInput, 0, len(in))
	for _, i := range in {
		if strings.TrimSpace(i.Key) == "" {
			continue
		}
		out = append(out, ImageInput{FileKey: i.Key, AltText: i.Alt})
	}
	return out
}

func (h *Handler) sellerCreateProduct(c *fiber.Ctx) error {
	sellerID, err := h.resolveSeller(c)
	if err != nil {
		return err
	}
	var body createProductBody
	if err := c.BodyParser(&body); err != nil {
		return httpx.BadRequest("invalid_body", "Invalid request body")
	}
	id, err := h.svc.CreateProduct(c.Context(), CreateProductRequest{
		SellerID: sellerID, Title: body.Title, Description: body.Description,
		BrandID: body.BrandID, BrandName: body.BrandName, GenderID: body.GenderID, CategoryID: body.CategoryID,
		CategorySlug:  body.CategorySlug,
		SubcategoryID: body.SubcategoryID, HSNCode: body.HSNCode, TaxPercent: body.TaxPercent,
		Season: body.Season, SKU: body.SKU, MRP: body.MRP, SellingPrice: body.SellingPrice,
		Discount: body.Discount, InitialStock: body.InitialStock, VariantCode: body.VariantCode,
		Barcode: body.Barcode, Images: toImageInputs(body.Images), Sizes: toSizeInputs(body.Sizes),
	})
	if err != nil {
		return err
	}
	return httpx.Created(c, fiber.Map{"id": id})
}

func (h *Handler) sellerImportCSV(c *fiber.Ctx) error {
	sellerID, err := h.resolveSeller(c)
	if err != nil {
		return err
	}
	file, err := c.FormFile("file")
	if err != nil || file == nil {
		return httpx.BadRequest("missing_file", "Upload a CSV file in the file field")
	}
	if file.Size > 2*1024*1024 {
		return httpx.BadRequest("file_too_large", "CSV must be under 2 MB")
	}
	name := strings.ToLower(file.Filename)
	if !strings.HasSuffix(name, ".csv") {
		return httpx.BadRequest("invalid_file", "Only .csv files are supported")
	}
	f, err := file.Open()
	if err != nil {
		return httpx.BadRequest("invalid_file", "Could not open uploaded file")
	}
	defer f.Close()

	result, err := h.svc.ImportProductsCSV(c.Context(), sellerID, f)
	if err != nil {
		return err
	}
	return httpx.OK(c, result)
}

func toSizeInputs(in []sizeStockBody) []SizeStockInput {
	out := make([]SizeStockInput, 0, len(in))
	for _, s := range in {
		if strings.TrimSpace(s.Size) == "" {
			continue
		}
		q := s.Quantity
		if q < 0 {
			q = 0
		}
		out = append(out, SizeStockInput{Size: s.Size, Quantity: q})
	}
	return out
}

type updateProductBody struct {
	Title        string             `json:"title"`
	Description  string             `json:"description"`
	BrandID      *string            `json:"brand_id"`
	BrandName    string             `json:"brand_name"`
	GenderID     *string            `json:"gender_id"`
	CategoryID   *string            `json:"category_id"`
	CategorySlug string             `json:"category_slug"`
	Season       string             `json:"season"`
	MRP          float64            `json:"mrp"`
	SellingPrice float64            `json:"selling_price"`
	Discount     float64            `json:"discount_percent"`
	Stock        *int               `json:"stock"`
	Images       []productImageBody `json:"images"`
}

func (h *Handler) sellerUpdateProduct(c *fiber.Ctx) error {
	sellerID, err := h.resolveSeller(c)
	if err != nil {
		return err
	}
	var body updateProductBody
	if err := c.BodyParser(&body); err != nil {
		return httpx.BadRequest("invalid_body", "Invalid request body")
	}
	req := UpdateProductRequest{
		ProductID: c.Params("id"), SellerID: sellerID,
		Title: body.Title, Description: body.Description, BrandID: body.BrandID, BrandName: body.BrandName,
		GenderID: body.GenderID, CategoryID: body.CategoryID, CategorySlug: body.CategorySlug,
		Season: body.Season,
		MRP:    body.MRP, SellingPrice: body.SellingPrice, Discount: body.Discount,
		Stock: body.Stock,
	}
	// Only replace images when the client explicitly sends the field.
	if body.Images != nil {
		req.Images = toImageInputs(body.Images)
	}
	if err := h.svc.UpdateProduct(c.Context(), req); err != nil {
		return err
	}
	return httpx.Message(c, "Product updated")
}

type setStockBody struct {
	Stock           int    `json:"stock"`
	SellerListingID string `json:"seller_listing_id"`
}

func (h *Handler) sellerSetStock(c *fiber.Ctx) error {
	sellerID, err := h.resolveSeller(c)
	if err != nil {
		return err
	}
	var body setStockBody
	if err := c.BodyParser(&body); err != nil {
		return httpx.BadRequest("invalid_body", "Invalid request body")
	}
	if err := h.svc.SetStock(c.Context(), c.Params("id"), sellerID, body.SellerListingID, body.Stock); err != nil {
		return err
	}
	return httpx.Message(c, "Stock updated")
}

type addSizeBody struct {
	Size     string `json:"size"`
	Quantity int    `json:"quantity"`
}

// sellerAddSize adds a new size (with opening stock) to an existing product.
func (h *Handler) sellerAddSize(c *fiber.Ctx) error {
	sellerID, err := h.resolveSeller(c)
	if err != nil {
		return err
	}
	var body addSizeBody
	if err := c.BodyParser(&body); err != nil {
		return httpx.BadRequest("invalid_body", "Invalid request body")
	}
	if err := h.svc.AddSize(c.Context(), c.Params("id"), sellerID, body.Size, body.Quantity); err != nil {
		return err
	}
	return httpx.Created(c, fiber.Map{"message": "Size added"})
}

func (h *Handler) sellerListProducts(c *fiber.Ctx) error {
	sellerID, err := h.resolveSeller(c)
	if err != nil {
		return err
	}
	page := queryInt(c, "page", 1)
	size := queryInt(c, "page_size", 20)
	items, total, err := h.svc.ListSellerProducts(c.Context(), sellerID, c.Query("status"), size, (page-1)*size)
	if err != nil {
		return err
	}
	return httpx.Paginated(c, items, httpx.Meta{Page: page, PageSize: size, Total: total, TotalPages: totalPages(total, size)})
}

func (h *Handler) sellerGetProduct(c *fiber.Ctx) error {
	sellerID, err := h.resolveSeller(c)
	if err != nil {
		return err
	}
	p, err := h.svc.GetProductForSeller(c.Context(), c.Params("id"), sellerID)
	if err != nil {
		return err
	}
	return httpx.OK(c, p)
}

func (h *Handler) sellerSubmitProduct(c *fiber.Ctx) error {
	sellerID, err := h.resolveSeller(c)
	if err != nil {
		return err
	}
	if err := h.svc.SubmitForReview(c.Context(), c.Params("id"), sellerID); err != nil {
		return err
	}
	return httpx.Message(c, "Product submitted for review")
}

func (h *Handler) sellerDeleteProduct(c *fiber.Ctx) error {
	sellerID, err := h.resolveSeller(c)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteSellerProduct(c.Context(), c.Params("id"), sellerID); err != nil {
		return err
	}
	return httpx.Message(c, "Product deleted")
}

// ---- admin handlers ----

func (h *Handler) adminListProducts(c *fiber.Ctx) error {
	page := queryInt(c, "page", 1)
	size := queryInt(c, "page_size", 20)
	items, total, err := h.svc.ListForApproval(c.Context(), c.Query("status"), size, (page-1)*size)
	if err != nil {
		return err
	}
	return httpx.Paginated(c, items, httpx.Meta{Page: page, PageSize: size, Total: total, TotalPages: totalPages(total, size)})
}

func (h *Handler) adminGetProduct(c *fiber.Ctx) error {
	p, err := h.svc.GetProduct(c.Context(), c.Params("id"))
	if err != nil {
		return err
	}
	return httpx.OK(c, p)
}

func (h *Handler) adminApprove(c *fiber.Ctx) error {
	p := auth.From(c)
	if err := h.svc.ApproveProduct(c.Context(), c.Params("id"), p.UserID); err != nil {
		return err
	}
	return httpx.Message(c, "Product approved")
}

type rejectBody struct {
	Reason string `json:"reason"`
}

func (h *Handler) adminReject(c *fiber.Ctx) error {
	p := auth.From(c)
	var body rejectBody
	_ = c.BodyParser(&body)
	if err := h.svc.RejectProduct(c.Context(), c.Params("id"), body.Reason, p.UserID); err != nil {
		return err
	}
	return httpx.Message(c, "Product rejected")
}

func (h *Handler) adminCategoryTree(c *fiber.Ctx) error {
	tree, err := h.svc.AdminCategoryTree(c.Context())
	if err != nil {
		return err
	}
	return httpx.OK(c, tree)
}

type categoryVisibilityBody struct {
	IsActive *bool `json:"is_active"`
}

func (h *Handler) adminSetCategoryVisibility(c *fiber.Ctx) error {
	var body categoryVisibilityBody
	if err := c.BodyParser(&body); err != nil || body.IsActive == nil {
		return httpx.BadRequest("validation_failed", "is_active is required")
	}
	cat, err := h.svc.tax.GetCategoryByID(c.Context(), c.Params("id"))
	if err != nil {
		return httpx.NotFound("category_not_found", "Category not found")
	}
	if cat.ParentID != nil && *body.IsActive {
		parent, err := h.svc.tax.GetCategoryByID(c.Context(), *cat.ParentID)
		if err != nil || !parent.IsActive {
			return httpx.BadRequest("inactive_parent", "Activate the parent category first")
		}
	}
	if err := h.svc.SetCategoryActive(c.Context(), c.Params("id"), *body.IsActive); err != nil {
		return err
	}
	return httpx.Message(c, "Category visibility updated")
}

// adminUpdateCategoryImage changes only image_key; omitted and null are distinct.
func (h *Handler) adminUpdateCategoryImage(c *fiber.Ctx) error {
	var body map[string]any
	if err := c.BodyParser(&body); err != nil || body == nil {
		return httpx.BadRequest("validation_failed", "A JSON body with image_key is required")
	}
	raw, exists := body["image_key"]
	if !exists {
		return httpx.BadRequest("validation_failed", "image_key is required")
	}
	var imageKey *string
	if raw != nil {
		value, ok := raw.(string)
		if !ok || strings.TrimSpace(value) == "" {
			return httpx.BadRequest("validation_failed", "image_key must be a non-empty storage key or null")
		}
		value = strings.TrimSpace(value)
		if strings.Contains(value, "..") || strings.HasPrefix(value, "/") || strings.Contains(value, "\\") {
			return httpx.BadRequest("invalid_image_key", "Invalid image storage key")
		}
		imageKey = &value
	}
	category, err := h.svc.SetCategoryImageKey(c.Context(), c.Params("id"), imageKey)
	if err != nil {
		if err == ErrNotFound {
			return httpx.NotFound("category_not_found", "Category not found")
		}
		return err
	}
	return httpx.OK(c, category)
}

type updateCategoryCardBody struct {
	OfferText         string `json:"offer_text"`
	CTAText           string `json:"cta_text"`
	DestinationURL    string `json:"destination_url"`
	ShowOnHome        bool   `json:"show_on_home"`
	HeadingFontSize   int    `json:"heading_font_size"`
	OfferFontSize     int    `json:"offer_font_size"`
	ButtonFontSize    int    `json:"button_font_size"`
	HeadingFontFamily string `json:"heading_font_family"`
	OfferFontFamily   string `json:"offer_font_family"`
	ButtonFontFamily  string `json:"button_font_family"`
	HeadingColor      string `json:"heading_color"`
	OfferColor        string `json:"offer_color"`
	ButtonTextColor   string `json:"button_text_color"`
	ButtonBgColor     string `json:"button_bg_color"`
	CardBgColor       string `json:"card_bg_color"`
	CardBorderColor   string `json:"card_border_color"`
}

func (h *Handler) adminUpdateCategoryCard(c *fiber.Ctx) error {
	var body updateCategoryCardBody
	if err := c.BodyParser(&body); err != nil {
		return httpx.BadRequest("validation_failed", "Invalid category card settings")
	}
	if strings.TrimSpace(body.CTAText) == "" {
		body.CTAText = "SHOP NOW"
	}
	if body.HeadingFontSize < 10 || body.HeadingFontSize > 28 || body.OfferFontSize < 12 || body.OfferFontSize > 36 || body.ButtonFontSize < 10 || body.ButtonFontSize > 24 {
		return httpx.BadRequest("invalid_font_size", "Font sizes are outside the allowed range")
	}
	if err := h.svc.tax.UpdateCategoryCard(c.Context(), Category{
		ID: c.Params("id"), OfferText: strings.TrimSpace(body.OfferText), CTAText: strings.TrimSpace(body.CTAText),
		DestinationURL: strings.TrimSpace(body.DestinationURL), ShowOnHome: body.ShowOnHome,
		HeadingFontSize: body.HeadingFontSize, OfferFontSize: body.OfferFontSize, ButtonFontSize: body.ButtonFontSize,
		HeadingFontFamily: body.HeadingFontFamily, OfferFontFamily: body.OfferFontFamily, ButtonFontFamily: body.ButtonFontFamily,
		HeadingColor: body.HeadingColor, OfferColor: body.OfferColor, ButtonTextColor: body.ButtonTextColor,
		ButtonBgColor: body.ButtonBgColor, CardBgColor: body.CardBgColor, CardBorderColor: body.CardBorderColor,
	}); err != nil {
		return err
	}
	return httpx.Message(c, "Category card settings updated")
}

type createDepartmentBody struct {
	Name string `json:"name"`
}

func (h *Handler) adminCreateDepartment(c *fiber.Ctx) error {
	var body createDepartmentBody
	if err := c.BodyParser(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		return httpx.BadRequest("validation_failed", "Department name is required")
	}
	name := strings.TrimSpace(body.Name)
	code := Slugify(name)
	if code == "" {
		return httpx.BadRequest("invalid_department", "Department name must contain letters or numbers")
	}
	items, err := h.svc.Genders(c.Context())
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.Code == code || strings.EqualFold(item.Name, name) {
			return httpx.Conflict("department_exists", "A department with this name already exists")
		}
	}
	id, err := h.svc.CreateDepartment(c.Context(), name, code, len(items)+1)
	if err != nil {
		return err
	}
	return httpx.Created(c, fiber.Map{"id": id})
}

type createCategoryBody struct {
	ParentID  *string `json:"parent_id"`
	GenderID  *string `json:"gender_id"`
	Name      string  `json:"name"`
	Level     int     `json:"level"`
	SortOrder int     `json:"sort_order"`
}

func (h *Handler) adminCreateCategory(c *fiber.Ctx) error {
	var body createCategoryBody
	if err := c.BodyParser(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		return httpx.BadRequest("validation_failed", "Category name is required")
	}
	name := strings.TrimSpace(body.Name)
	level := 0
	genderID := body.GenderID
	if body.ParentID != nil && strings.TrimSpace(*body.ParentID) != "" {
		parent, err := h.svc.tax.GetCategoryByID(c.Context(), strings.TrimSpace(*body.ParentID))
		if err != nil {
			return httpx.BadRequest("invalid_parent", "Selected parent category does not exist")
		}
		if !parent.IsActive {
			return httpx.BadRequest("inactive_parent", "An inactive category cannot be used as a parent")
		}
		if parent.Level >= 1 {
			return httpx.BadRequest("category_depth_exceeded", "Categories can have one subcategory level only")
		}
		if genderID != nil && parent.GenderID != nil && *genderID != *parent.GenderID {
			return httpx.BadRequest("gender_mismatch", "Subcategory gender must match its parent category")
		}
		if parent.GenderID != nil {
			genderID = parent.GenderID
		}
		level = parent.Level + 1
	}
	exists, err := h.svc.tax.CategoryNameExists(c.Context(), body.ParentID, genderID, name)
	if err != nil {
		return err
	}
	if exists {
		return httpx.Conflict("category_exists", "A category with this name already exists at the selected level")
	}
	id, err := h.svc.tax.CreateCategory(c.Context(), Category{
		ParentID: body.ParentID, GenderID: genderID, Name: name,
		Slug: Slugify(name) + "-" + shortID(), Level: level,
		SortOrder: body.SortOrder, IsActive: true,
	})
	if err != nil {
		return err
	}
	return httpx.Created(c, fiber.Map{"id": id})
}

// ---- helpers ----

// resolveSeller resolves the seller_id for the authenticated seller user and
// ensures the seller account is approved before allowing catalog writes.
func (h *Handler) resolveSeller(c *fiber.Ctx) (string, error) {
	p := auth.From(c)
	if p == nil {
		return "", httpx.Unauthorized("unauthenticated", "Authentication required")
	}
	seller, err := h.sellerLookup.FindByUserID(c.Context(), p.UserID)
	if err != nil {
		return "", httpx.Forbidden("no_seller", "Seller profile not found")
	}
	if seller.Status != "approved" {
		return "", httpx.Forbidden("seller_not_approved", "Your seller account is not approved yet")
	}
	return seller.ID, nil
}

func queryInt(c *fiber.Ctx, key string, def int) int {
	if v := c.Query(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func totalPages(total int64, size int) int {
	if size <= 0 {
		return 0
	}
	return int((total + int64(size) - 1) / int64(size))
}
