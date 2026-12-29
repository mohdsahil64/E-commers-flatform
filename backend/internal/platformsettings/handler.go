package platformsettings

import (
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zolido/backend/internal/auth"
	"github.com/zolido/backend/internal/httpx"
	"math"
)

type Handler struct{ pool *pgxpool.Pool }

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }
func (h *Handler) RegisterPublic(r fiber.Router) {
	r.Get("/header-navigation", h.getHeaderNavigation)
	r.Get("/storefront-content", h.getStorefrontContent)
}
func (h *Handler) RegisterAdmin(r fiber.Router) {
	r.Get("/settings/header-navigation", auth.RequirePermission(auth.PermSettingsManage), h.getHeaderNavigation)
	r.Put("/settings/header-navigation", auth.RequirePermission(auth.PermSettingsManage), h.updateHeaderNavigation)
	r.Get("/settings/storefront-content", auth.RequirePermission(auth.PermSettingsManage), h.getStorefrontContent)
	r.Put("/settings/storefront-content", auth.RequirePermission(auth.PermSettingsManage), h.updateStorefrontContent)
	manage := auth.RequirePermission(auth.PermSettingsManage)
	r.Get("/settings/commerce", manage, h.getCommerce)
	r.Put("/settings/commerce", manage, h.updateCommerce)
}
func (h *Handler) getCommerce(c *fiber.Ctx) error {
	var amount float64
	err := h.pool.QueryRow(c.Context(), "SELECT COALESCE((value->>'platform_fee_amount')::numeric, 0)::float8 FROM app_settings WHERE key = 'storefront_policy'").Scan(&amount)
	if err != nil {
		return err
	}
	return httpx.OK(c, fiber.Map{"platform_fee_amount": amount, "currency": "INR", "delivery_fee": 0})
}
func (h *Handler) updateCommerce(c *fiber.Ctx) error {
	var body map[string]float64
	if err := c.BodyParser(&body); err != nil {
		return httpx.BadRequest("invalid_body", "Invalid request body")
	}
	amount, ok := body["platform_fee_amount"]
	if !ok || math.IsNaN(amount) || math.IsInf(amount, 0) || amount < 0 || amount > 5000 || math.Round(amount*100) != amount*100 {
		return httpx.BadRequest("invalid_platform_fee", "Platform fee must be between ₹0 and ₹5,000 with at most two decimal places")
	}
	p := auth.From(c)
	tag, err := h.pool.Exec(c.Context(), "UPDATE app_settings SET value = jsonb_set(COALESCE(value, '{}'::jsonb), '{platform_fee_amount}', to_jsonb($1::numeric), true), updated_by = $2 WHERE key = 'storefront_policy'", amount, p.UserID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return httpx.NotFound("settings_not_found", "Storefront settings are not configured")
	}
	return httpx.OK(c, fiber.Map{"platform_fee_amount": amount, "currency": "INR", "delivery_fee": 0})
}

type headerNavItem struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Type      string `json:"type"`
	Target    string `json:"target"`
	Visible   bool   `json:"visible"`
	SortOrder int    `json:"sort_order"`
}

func defaultHeaderNavigation() []headerNavItem {
	return []headerNavItem{
		{ID: "home", Label: "Home", Type: "home", Target: "/", Visible: true, SortOrder: 0},
		{ID: "department:men", Label: "Men", Type: "department", Target: "men", Visible: true, SortOrder: 1},
		{ID: "department:women", Label: "Women", Type: "department", Target: "women", Visible: true, SortOrder: 2},
		{ID: "department:boys", Label: "Boys", Type: "department", Target: "boys", Visible: true, SortOrder: 3},
		{ID: "department:girls", Label: "Girls", Type: "department", Target: "girls", Visible: true, SortOrder: 4},
		{ID: "new-arrivals", Label: "New Arrivals", Type: "collection", Target: "new-arrivals", Visible: true, SortOrder: 5},
		{ID: "collections", Label: "Collections", Type: "collections", Target: "/collections", Visible: true, SortOrder: 6},
	}
}
func (h *Handler) getHeaderNavigation(c *fiber.Ctx) error {
	var items []headerNavItem
	err := h.pool.QueryRow(c.Context(), "SELECT value->'items' FROM app_settings WHERE key='header_navigation'").Scan(&items)
	if err != nil || len(items) == 0 {
		items = defaultHeaderNavigation()
	}
	return httpx.OK(c, fiber.Map{"items": items})
}
func (h *Handler) updateHeaderNavigation(c *fiber.Ctx) error {
	var body struct {
		Items []headerNavItem `json:"items"`
	}
	if err := c.BodyParser(&body); err != nil || len(body.Items) == 0 || len(body.Items) > 60 {
		return httpx.BadRequest("invalid_header_navigation", "Provide between 1 and 60 navigation items")
	}
	seen := map[string]bool{}
	for i := range body.Items {
		x := &body.Items[i]
		if x.ID == "" || x.Label == "" || len(x.Label) > 60 || seen[x.ID] {
			return httpx.BadRequest("invalid_header_navigation", "Each item needs a unique ID and a label up to 60 characters")
		}
		seen[x.ID] = true
		if x.Type != "home" && x.Type != "department" && x.Type != "collection" && x.Type != "collections" {
			return httpx.BadRequest("invalid_header_navigation", "Unsupported navigation item type")
		}
		x.SortOrder = i
	}
	p := auth.From(c)
	_, err := h.pool.Exec(c.Context(), "INSERT INTO app_settings(key,value,description,updated_by) VALUES('header_navigation',jsonb_build_object('items',$1::jsonb),'Customer storefront header navigation',$2) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_by=EXCLUDED.updated_by", body.Items, p.UserID)
	if err != nil {
		return err
	}
	return httpx.OK(c, fiber.Map{"items": body.Items})
}

func (h *Handler) getStorefrontContent(c *fiber.Ctx) error {
	var sections, footer json.RawMessage
	if err := h.pool.QueryRow(c.Context(), "SELECT value FROM app_settings WHERE key='storefront_home_sections'").Scan(&sections); err != nil {
		return err
	}
	if err := h.pool.QueryRow(c.Context(), "SELECT value FROM app_settings WHERE key='storefront_footer'").Scan(&footer); err != nil {
		return err
	}
	return httpx.OK(c, fiber.Map{"home": sections, "footer": footer})
}

func (h *Handler) updateStorefrontContent(c *fiber.Ctx) error {
	var body map[string]json.RawMessage
	if err := c.BodyParser(&body); err != nil || len(body["home"]) == 0 || len(body["footer"]) == 0 {
		return httpx.BadRequest("invalid_storefront_content", "Homepage sections and footer content are required")
	}
	var a, b map[string]json.RawMessage
	if json.Unmarshal(body["home"], &a) != nil || json.Unmarshal(body["footer"], &b) != nil {
		return httpx.BadRequest("invalid_storefront_content", "Content must be JSON objects")
	}
	user := auth.From(c)
	if _, err := h.pool.Exec(c.Context(), "UPDATE app_settings SET value=$1::jsonb, updated_by=$2 WHERE key='storefront_home_sections'", string(body["home"]), user.UserID); err != nil {
		return err
	}
	if _, err := h.pool.Exec(c.Context(), "UPDATE app_settings SET value=$1::jsonb, updated_by=$2 WHERE key='storefront_footer'", string(body["footer"]), user.UserID); err != nil {
		return err
	}
	return h.getStorefrontContent(c)
}
