package fulfillment

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/zolido/backend/internal/httpx"
)

const maxLabelBytes = 10 << 20 // 10 MB is far above any shipping label

// labelPDF streams the Shiprocket label PDF through our own origin so the
// seller's browser can print it directly (a cross-origin PDF cannot be printed
// from script).
func (h *Handler) labelPDF(c *fiber.Ctx) error {
	sellerID, err := h.sellerID(c)
	if err != nil {
		return err
	}
	data, err := h.svc.LabelPDF(c.Context(), c.Params("id"), sellerID)
	if err != nil {
		return err
	}
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", `inline; filename="shipping-label.pdf"`)
	c.Set("Cache-Control", "private, no-store")
	return c.Send(data)
}

// LabelPDF downloads the courier's (Shiprocket) label for a seller's shipment.
func (s *Service) LabelPDF(ctx context.Context, shipmentID, sellerID string) ([]byte, error) {
	labelURL, err := s.CourierLabelURL(ctx, shipmentID, sellerID)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(labelURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return nil, httpx.NewError(502, "label_unavailable", "The label link from the courier isn't usable. Please try again.")
	}
	// Only fetch from public hosts (never internal addresses).
	ips, err := net.LookupIP(u.Hostname())
	if err != nil || len(ips) == 0 {
		return nil, httpx.NewError(502, "label_unavailable", "Couldn't reach the label file. Please try again.")
	}
	for _, ip := range ips {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
			return nil, httpx.NewError(502, "label_unavailable", "The label link from the courier isn't usable.")
		}
	}

	rctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(rctx, http.MethodGet, labelURL, nil)
	if err != nil {
		return nil, httpx.Internal("label request failed")
	}
	client := &http.Client{CheckRedirect: func(r *http.Request, _ []*http.Request) error {
		if r.URL.Scheme != "https" {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	resp, err := client.Do(req)
	if err != nil {
		return nil, httpx.NewError(502, "label_unavailable", "Couldn't download the label from the courier. Please try again.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, httpx.NewError(502, "label_unavailable", "The courier hasn't made the label available yet. Please try again shortly.")
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxLabelBytes+1))
	if err != nil || len(body) == 0 || len(body) > maxLabelBytes {
		return nil, httpx.NewError(502, "label_unavailable", "The label file from the courier was invalid.")
	}
	if !strings.HasPrefix(string(body[:min(5, len(body))]), "%PDF") {
		return nil, httpx.NewError(502, "label_unavailable", "The label file from the courier wasn't a PDF.")
	}
	return body, nil
}
