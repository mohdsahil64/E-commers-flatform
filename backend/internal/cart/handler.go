package cart

import (
	"math"

	"github.com/gofiber/fiber/v2"

	"github.com/zolido/backend/internal/auth"
	"github.com/zolido/backend/internal/httpx"
)

// Handler exposes customer cart + wishlist endpoints.
type Handler struct {
	repo *Repository
}

// NewHandler builds a cart Handler.
func NewHandler(repo *Repository) *Handler { return &Handler{repo: repo} }

// Register mounts cart + wishlist routes (customer auth enforced by caller).
func (h *Handler) Register(r fiber.Router) {
	r.Get("/cart", h.list)
	r.Post("/cart/items", h.add)
	r.Put("/cart/items/:listingId", h.update)
	r.Delete("/cart/items/:listingId", h.remove)

	r.Get("/wishlist", h.wishlist)
	r.Post("/wishlist/items", h.addWishlist)
	r.Delete("/wishlist/items/:productId", h.removeWishlist)
}

func roundMoney(v float64) float64 { return math.Round(v*100) / 100 }

func (h *Handler) list(c *fiber.Ctx) error {
	items, err := h.repo.List(c.Context(), auth.From(c).UserID)
	if err != nil {
		return err
	}
	policy, err := h.repo.StorePolicy(c.Context())
	if err != nil {
		return err
	}
	var total, mrpTotal, discountTotal float64
	for _, it := range items {
		total += it.LineTotal
		mrpTotal += it.MRP * float64(it.Quantity)
		discountTotal += it.LineDiscount
	}
	total, mrpTotal, discountTotal = roundMoney(total), roundMoney(mrpTotal), roundMoney(discountTotal)
	platformFee := 0.0
	if value, ok := policy["platform_fee_amount"].(float64); ok {
		platformFee = value
	}
	return httpx.OK(c, fiber.Map{"items": items, "subtotal": total, "mrp_subtotal": mrpTotal, "product_discount_total": discountTotal, "delivery_total": 0, "platform_fee": platformFee, "grand_total": total + platformFee, "currency": "INR", "count": len(items), "store_policy": policy})
}

type addBody struct {
	SellerListingID string `json:"seller_listing_id"`
	Quantity        int    `json:"quantity"`
}

func (h *Handler) add(c *fiber.Ctx) error {
	var b addBody
	if err := c.BodyParser(&b); err != nil || b.SellerListingID == "" {
		return httpx.BadRequest("validation_failed", "seller_listing_id is required")
	}
	if err := h.repo.AddItem(c.Context(), auth.From(c).UserID, b.SellerListingID, b.Quantity); err != nil {
		return err
	}
	return httpx.Message(c, "Added to cart")
}

type qtyBody struct {
	Quantity int `json:"quantity"`
}

func (h *Handler) update(c *fiber.Ctx) error {
	var b qtyBody
	if err := c.BodyParser(&b); err != nil {
		return httpx.BadRequest("invalid_body", "Invalid request body")
	}
	if err := h.repo.UpdateQuantity(c.Context(), auth.From(c).UserID, c.Params("listingId"), b.Quantity); err != nil {
		return err
	}
	return httpx.Message(c, "Cart updated")
}

func (h *Handler) remove(c *fiber.Ctx) error {
	if err := h.repo.RemoveItem(c.Context(), auth.From(c).UserID, c.Params("listingId")); err != nil {
		return err
	}
	return httpx.Message(c, "Removed from cart")
}

func (h *Handler) wishlist(c *fiber.Ctx) error {
	items, err := h.repo.ListWishlist(c.Context(), auth.From(c).UserID)
	if err != nil {
		return err
	}
	return httpx.OK(c, items)
}

type wishlistBody struct {
	ProductID string `json:"product_id"`
}

func (h *Handler) addWishlist(c *fiber.Ctx) error {
	var b wishlistBody
	if err := c.BodyParser(&b); err != nil || b.ProductID == "" {
		return httpx.BadRequest("validation_failed", "product_id is required")
	}
	if err := h.repo.AddWishlist(c.Context(), auth.From(c).UserID, b.ProductID); err != nil {
		return err
	}
	return httpx.Message(c, "Added to wishlist")
}

func (h *Handler) removeWishlist(c *fiber.Ctx) error {
	if err := h.repo.RemoveWishlist(c.Context(), auth.From(c).UserID, c.Params("productId")); err != nil {
		return err
	}
	return httpx.Message(c, "Removed from wishlist")
}
