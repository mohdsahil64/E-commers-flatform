package platformsettings

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zolido/backend/internal/auth"
	"github.com/zolido/backend/internal/httpx"
	"math"
)

type Handler struct{ pool *pgxpool.Pool }

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }
func (h *Handler) RegisterAdmin(r fiber.Router) {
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
