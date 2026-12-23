package orders

import (
	"context"
	"github.com/zolido/backend/internal/httpx"
	"strings"
)

type CheckoutPreviewInput struct {
	UserID             string
	AddressID          string
	CouponCode         string
	SelectedListingIDs []string
}

// Preview is read-only: it never creates an order, reserves stock, redeems coupons, or mutates the cart.
func (s *Service) Preview(ctx context.Context, in CheckoutPreviewInput) (map[string]any, error) {
	customerID, err := s.cart.CustomerID(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	cartID, err := s.cart.CartIDForCustomer(ctx, customerID)
	if err != nil {
		return nil, httpx.NotFound("cart_not_found", "Cart not found")
	}
	if _, err = s.loadAddress(ctx, customerID, in.AddressID); err != nil {
		return nil, err
	}
	selected := in.SelectedListingIDs
	if selected == nil {
		selected = []string{}
	}
	rows, err := s.repo.Pool().Query(ctx, `
 SELECT ci.seller_listing_id::text,ci.quantity,p.title,sl.sku,sl.mrp,sl.selling_price,p.tax_percent,COALESCE(inv.available_quantity,0)
 FROM cart_items ci JOIN seller_listings sl ON sl.id=ci.seller_listing_id JOIN products p ON p.id=sl.product_id
 LEFT JOIN inventory inv ON inv.seller_listing_id=sl.id
 WHERE ci.cart_id=$1 AND (cardinality($2::text[])=0 OR ci.seller_listing_id::text=ANY($2::text[]))
 ORDER BY ci.added_at DESC`, cartID, selected)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	var mrpSubtotal, subtotal, taxTotal float64
	for rows.Next() {
		var id, title, sku string
		var qty, available int
		var mrp, price, taxPct float64
		if err := rows.Scan(&id, &qty, &title, &sku, &mrp, &price, &taxPct, &available); err != nil {
			return nil, err
		}
		if qty <= 0 {
			continue
		}
		mrpAmount := round2(mrp * float64(qty))
		gross := round2(price * float64(qty))
		tax := round2(gross * taxPct / 100)
		mrpSubtotal += mrpAmount
		subtotal += gross
		taxTotal += tax
		items = append(items, map[string]any{"seller_listing_id": id, "product_title": title, "sku": sku, "quantity": qty, "mrp": mrp, "unit_price": price, "mrp_amount": mrpAmount, "gross_amount": gross, "tax_percent": taxPct, "tax_amount": tax, "available_quantity": available})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, httpx.BadRequest("empty_cart", "Your cart is empty")
	}
	mrpSubtotal = round2(mrpSubtotal)
	subtotal = round2(subtotal)
	taxTotal = round2(taxTotal)
	productDiscount := round2(mrpSubtotal - subtotal)
	if productDiscount < 0 {
		productDiscount = 0
	}
	couponDiscount := 0.0
	couponCode := ""
	if strings.TrimSpace(in.CouponCode) != "" {
		if s.coupons == nil {
			return nil, httpx.BadRequest("coupon_unavailable", "Coupon preview is unavailable")
		}
		_, code, discount, e := s.coupons.ValidateForCheckout(ctx, in.CouponCode, subtotal, customerID)
		if e != nil {
			return nil, e
		}
		couponCode = code
		couponDiscount = round2(discount)
	}
	shipping := 0.0 // Free delivery is a permanent storefront rule.
	platformFee := 0.0
	if err := s.repo.Pool().QueryRow(ctx, "SELECT COALESCE((value->>'platform_fee_amount')::numeric, 0)::float8 FROM app_settings WHERE key = 'storefront_policy'").Scan(&platformFee); err != nil {
		return nil, err
	}
	total := round2(subtotal + taxTotal + shipping + platformFee - couponDiscount)
	if total < 0 {
		total = 0
	}
	return map[string]any{"currency": "INR", "items": items, "mrp_subtotal": mrpSubtotal, "items_subtotal": subtotal, "product_discount_total": productDiscount, "coupon_code": couponCode, "coupon_discount": couponDiscount, "discount_total": round2(productDiscount + couponDiscount), "tax_total": taxTotal, "shipping_total": shipping, "shipping_label": "FREE", "platform_fee": platformFee, "platform_fee_applicable": platformFee > 0, "delivery_estimate_available": false, "grand_total": total}, nil
}
