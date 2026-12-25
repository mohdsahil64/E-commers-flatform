package settlements

import (
	"bytes"
	"context"
	"encoding/csv"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/zolido/backend/internal/auth"
	"github.com/zolido/backend/internal/httpx"
)

// PayoutRow is one settlement that still needs money sent, with the seller's
// bank details alongside so the admin can pay from a single screen.
type PayoutRow struct {
	Settlement
	Bank *BankAccount `json:"bank,omitempty"`
}

// openStatuses are the settlements that still owe the seller money.
var openStatuses = []string{"pending", "processing", "failed"}

// PayoutSheet lists every settlement that still needs paying, with bank details.
func (s *Service) PayoutSheet(ctx context.Context) ([]PayoutRow, error) {
	list, err := s.list(ctx, `WHERE ss.status = ANY($1)`, openStatuses)
	if err != nil {
		return nil, err
	}
	// One query for every seller's primary bank account (was one query per row).
	ids := make([]string, 0, len(list))
	for _, st := range list {
		ids = append(ids, st.SellerID)
	}
	banks := map[string]BankAccount{}
	if len(ids) > 0 {
		rows, err := s.repo.pool.Query(ctx, `
			SELECT DISTINCT ON (seller_id) seller_id::text,
			       account_holder, account_number, ifsc, bank_name, branch, verified
			FROM seller_bank_accounts WHERE seller_id = ANY($1)
			ORDER BY seller_id, is_primary DESC, created_at DESC`, ids)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var sid string
			var b BankAccount
			if err := rows.Scan(&sid, &b.AccountHolder, &b.AccountNumber, &b.IFSC, &b.BankName, &b.Branch, &b.Verified); err != nil {
				return nil, err
			}
			banks[sid] = b
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	out := make([]PayoutRow, 0, len(list))
	for _, st := range list {
		row := PayoutRow{Settlement: st}
		if b, ok := banks[st.SellerID]; ok {
			b := b
			row.Bank = &b
		}
		out = append(out, row)
	}
	return out, nil
}

// csvSafe stops spreadsheet formula injection from seller-controlled text.
func csvSafe(v string) string {
	v = strings.TrimSpace(v)
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

// PayoutCSV builds a bank bulk-transfer sheet for every open settlement.
func (s *Service) PayoutCSV(ctx context.Context) ([]byte, error) {
	rows, err := s.PayoutSheet(ctx)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Settlement No", "Store", "Beneficiary Name", "Account Number", "IFSC", "Bank", "Amount (INR)", "Status"})
	for _, r := range rows {
		holder, acct, ifsc, bank := "", "", "", ""
		if r.Bank != nil {
			holder, acct, ifsc, bank = r.Bank.AccountHolder, r.Bank.AccountNumber, r.Bank.IFSC, r.Bank.BankName
		}
		_ = w.Write([]string{
			csvSafe(r.SettlementNumber), csvSafe(r.SellerName), csvSafe(holder), csvSafe(acct),
			csvSafe(ifsc), csvSafe(bank), strconv.FormatFloat(r.NetPayable, 'f', 2, 64), r.Status,
		})
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// BulkSettleItem is one payment to confirm: the settlement and its bank UTR.
type BulkSettleItem struct {
	ID  string `json:"id"`
	UTR string `json:"utr_reference"`
}

// BulkSettleResult reports what happened to one item.
type BulkSettleResult struct {
	ID    string `json:"id"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// BulkSettle marks many settlements as paid in one go. Each item is handled on
// its own, so one bad UTR doesn't block the rest.
func (s *Service) BulkSettle(ctx context.Context, actorID string, items []BulkSettleItem) []BulkSettleResult {
	out := make([]BulkSettleResult, 0, len(items))
	for _, it := range items {
		r := BulkSettleResult{ID: it.ID}
		if err := s.MarkStatus(ctx, actorID, it.ID, "settled", it.UTR); err != nil {
			r.Error = err.Error()
		} else {
			r.OK = true
		}
		out = append(out, r)
	}
	return out
}

// AutoGenerate creates settlements for every seller with payable items. It is
// safe to run repeatedly: an item can only ever be settled once. Used by the
// scheduled job (no admin actor).
func (s *Service) AutoGenerate(ctx context.Context) ([]GenerateResult, error) {
	return s.GenerateAll(ctx, "")
}

// ── handlers ───────────────────────────────────────────────────────────────

func (h *Handler) payouts(c *fiber.Ctx) error {
	rows, err := h.svc.PayoutSheet(c.Context())
	if err != nil {
		return err
	}
	return httpx.OK(c, rows)
}

func (h *Handler) payoutsCSV(c *fiber.Ctx) error {
	data, err := h.svc.PayoutCSV(c.Context())
	if err != nil {
		return err
	}
	h.svc.audit(c.Context(), auth.From(c).UserID, "settlement.exported", "")
	c.Set("Content-Type", "text/csv; charset=utf-8")
	c.Set("Content-Disposition", `attachment; filename="payouts-`+time.Now().Format("2006-01-02")+`.csv"`)
	c.Set("Cache-Control", "private, no-store")
	return c.Send(data)
}

type bulkSettleBody struct {
	Items []BulkSettleItem `json:"items"`
}

func (h *Handler) bulkSettle(c *fiber.Ctx) error {
	var b bulkSettleBody
	if err := c.BodyParser(&b); err != nil || len(b.Items) == 0 {
		return httpx.BadRequest("validation_failed", "Add at least one settlement with its UTR")
	}
	if len(b.Items) > 500 {
		return httpx.BadRequest("validation_failed", "Too many items in one request (max 500)")
	}
	return httpx.OK(c, h.svc.BulkSettle(c.Context(), auth.From(c).UserID, b.Items))
}
