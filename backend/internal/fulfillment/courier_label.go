package fulfillment

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/zolido/backend/internal/httpx"
)

// CourierLabelURL retrieves a fresh provider label for an existing courier
// shipment. It never creates a shipment, pickup, or AWB.
func (s *Service) CourierLabelURL(ctx context.Context, shipmentID, sellerID string) (string, error) {
	var provider, shipType, providerShipmentID, awb string
	err := s.repo.pool.QueryRow(ctx, `
		SELECT coalesce(provider,''), coalesce(ship_type,'courier'),
		       coalesce(provider_shipment_id,''), coalesce(awb_number,'')
		FROM shipments
		WHERE id=$1 AND seller_id=$2`, shipmentID, sellerID).
		Scan(&provider, &shipType, &providerShipmentID, &awb)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", httpx.NotFound("shipment_not_found", "Shipment not found")
	}
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(strings.TrimSpace(shipType), "courier") {
		return "", httpx.BadRequest("courier_label_not_applicable", "This shipment does not use courier shipping")
	}
	if s.courier == nil || !strings.EqualFold(strings.TrimSpace(provider), strings.TrimSpace(s.courier.Name())) {
		return "", httpx.BadRequest("courier_provider_mismatch", "This shipment does not belong to the configured courier provider")
	}
	if strings.TrimSpace(awb) == "" {
		return "", httpx.BadRequest("awb_missing", "This courier shipment has no AWB; no new shipment was created")
	}
	id, err := strconv.Atoi(strings.TrimSpace(providerShipmentID))
	if err != nil || id <= 0 {
		return "", httpx.BadRequest("provider_shipment_id_invalid", "A valid existing provider shipment ID is required; no new shipment was created")
	}

	labelURL, err := s.courier.GenerateLabel(ctx, strconv.Itoa(id))
	if err != nil {
		return "", httpx.Internal("courier label generation failed: " + err.Error())
	}
	labelURL = strings.TrimSpace(labelURL)
	parsed, parseErr := url.ParseRequestURI(labelURL)
	if parseErr != nil || parsed == nil || !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" {
		return "", httpx.Internal("courier did not return a valid HTTPS shipping label URL")
	}
	return labelURL, nil
}
