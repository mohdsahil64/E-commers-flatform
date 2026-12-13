package catalog

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/zolido/backend/internal/httpx"
)

const (
	maxCSVImportRows = 200
)

// Allowed category slugs for seller CSV import (matches ProductFormView).
var allowedCategorySlugs = map[string]struct{}{
	"upperwear":  {},
	"bottomwear": {},
	"innerwear":  {},
	"underwear":  {},
	"shoes":      {},
}

// CSVImportRowResult is one row outcome from a bulk import.
type CSVImportRowResult struct {
	Row       int    `json:"row"`
	Title     string `json:"title,omitempty"`
	OK        bool   `json:"ok"`
	ProductID string `json:"product_id,omitempty"`
	Error     string `json:"error,omitempty"`
	Warning   string `json:"warning,omitempty"`
}

// CSVImportResult is the aggregate response for a CSV upload.
type CSVImportResult struct {
	Total   int                 `json:"total"`
	Created int                 `json:"created"`
	Failed  int                 `json:"failed"`
	Results []CSVImportRowResult `json:"results"`
}

// ImportProductsCSV parses a UTF-8 CSV and creates draft products.
// Optional image_url / image_urls columns are fetched and stored via the media
// provider (Cloudinary when configured). Partial success is allowed: invalid
// rows are reported and skipped; bad image URLs become warnings, not hard fails.
func (s *Service) ImportProductsCSV(ctx context.Context, sellerID string, r io.Reader) (*CSVImportResult, error) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1 // allow ragged rows; we validate columns ourselves

	header, err := reader.Read()
	if err != nil {
		if err == io.EOF {
			return nil, httpx.BadRequest("empty_csv", "CSV file is empty")
		}
		return nil, httpx.BadRequest("invalid_csv", "Could not read CSV header")
	}
	col := mapCSVHeader(header)
	for _, req := range []string{"title", "category_slug", "selling_price", "sizes"} {
		if _, ok := col[req]; !ok {
			return nil, httpx.BadRequest("invalid_csv",
				fmt.Sprintf("Missing required column %q. Download the template and try again.", req))
		}
	}

	genders, err := s.tax.ListGenders(ctx)
	if err != nil {
		return nil, err
	}
	genderByKey := map[string]string{}
	for _, g := range genders {
		genderByKey[strings.ToLower(strings.TrimSpace(g.Code))] = g.ID
		genderByKey[strings.ToLower(strings.TrimSpace(g.Name))] = g.ID
	}

	out := &CSVImportResult{Results: make([]CSVImportRowResult, 0, 32)}
	dataRow := 0 // 1-based among data rows (excludes header); CSV line = dataRow+1

	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, httpx.BadRequest("invalid_csv", "Could not parse CSV: "+err.Error())
		}
		dataRow++
		if dataRow > maxCSVImportRows {
			return nil, httpx.BadRequest("too_many_rows",
				fmt.Sprintf("CSV has more than %d data rows. Split the file and try again.", maxCSVImportRows))
		}

		csvLine := dataRow + 1 // human-facing line number including header
		title := csvCell(rec, col, "title")
		rowRes := CSVImportRowResult{Row: csvLine, Title: title}

		req, rowErr := buildCreateRequestFromCSV(sellerID, rec, col, genderByKey)
		if rowErr != "" {
			rowRes.Error = rowErr
			out.Failed++
			out.Results = append(out.Results, rowRes)
			continue
		}

		if urls := parseCSVImageURLs(rec, col); len(urls) > 0 {
			imgs, warn := s.ingestRemoteImageURLs(ctx, sellerID, urls)
			if warn != "" {
				rowRes.Warning = warn
			}
			req.Images = imgs
		}

		id, createErr := s.CreateProduct(ctx, *req)
		if createErr != nil {
			rowRes.Error = flattenCreateError(createErr)
			out.Failed++
			out.Results = append(out.Results, rowRes)
			continue
		}
		rowRes.OK = true
		rowRes.ProductID = id
		out.Created++
		out.Results = append(out.Results, rowRes)
	}

	out.Total = dataRow
	if out.Total == 0 {
		return nil, httpx.BadRequest("empty_csv", "CSV has a header but no product rows")
	}
	return out, nil
}

func flattenCreateError(err error) string {
	if err == nil {
		return "create failed"
	}
	if ae, ok := err.(*httpx.AppError); ok && ae.Message != "" {
		return ae.Message
	}
	s := err.Error()
	if s == "" {
		return "create failed"
	}
	return s
}

func mapCSVHeader(header []string) map[string]int {
	out := make(map[string]int, len(header))
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(h))
		key = strings.ReplaceAll(key, " ", "_")
		if key == "" {
			continue
		}
		out[key] = i
	}
	return out
}

func csvCell(rec []string, col map[string]int, name string) string {
	i, ok := col[name]
	if !ok || i < 0 || i >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[i])
}

func buildCreateRequestFromCSV(
	sellerID string,
	rec []string,
	col map[string]int,
	genderByKey map[string]string,
) (*CreateProductRequest, string) {
	title := csvCell(rec, col, "title")
	if title == "" {
		return nil, "Title is required"
	}

	catSlug := strings.ToLower(csvCell(rec, col, "category_slug"))
	if catSlug == "" {
		return nil, "category_slug is required (upperwear, bottomwear, shoes, innerwear, underwear)"
	}
	if _, ok := allowedCategorySlugs[catSlug]; !ok {
		return nil, "Unknown category_slug. Use: upperwear, bottomwear, shoes, innerwear, underwear"
	}

	selling, err := parseMoney(csvCell(rec, col, "selling_price"))
	if err != nil || selling <= 0 {
		return nil, "selling_price must be a number greater than zero"
	}

	mrpRaw := csvCell(rec, col, "mrp")
	mrp := selling
	if mrpRaw != "" {
		mrp, err = parseMoney(mrpRaw)
		if err != nil || mrp <= 0 {
			return nil, "mrp must be a positive number"
		}
	}
	if mrp < selling {
		return nil, "mrp must be greater than or equal to selling_price"
	}

	sizes, sizeErr := parseSizesColumn(csvCell(rec, col, "sizes"))
	if sizeErr != "" {
		return nil, sizeErr
	}

	season := strings.ToLower(csvCell(rec, col, "season"))
	if season == "" {
		season = "all"
	}
	switch season {
	case "all", "summer", "winter":
	default:
		return nil, "season must be all, summer, or winter"
	}

	var genderID *string
	if g := strings.ToLower(csvCell(rec, col, "gender")); g != "" {
		if id, ok := genderByKey[g]; ok {
			genderID = &id
		} else {
			return nil, "Unknown gender. Use: men, women, boys, girls"
		}
	}

	return &CreateProductRequest{
		SellerID:     sellerID,
		Title:        title,
		Description:  csvCell(rec, col, "description"),
		BrandName:    csvCell(rec, col, "brand"),
		GenderID:     genderID,
		CategorySlug: catSlug,
		Season:       season,
		MRP:          mrp,
		SellingPrice: selling,
		Sizes:        sizes,
	}, ""
}

func parseMoney(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimPrefix(s, "₹")
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	return strconv.ParseFloat(s, 64)
}

// parseSizesColumn accepts "S:10|M:8|L:5" (also allows commas as separators).
func parseSizesColumn(raw string) ([]SizeStockInput, string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, "sizes is required (e.g. S:10|M:8|L:5)"
	}
	raw = strings.ReplaceAll(raw, ",", "|")
	parts := strings.Split(raw, "|")
	out := make([]SizeStockInput, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		size, qtyStr, ok := strings.Cut(p, ":")
		if !ok {
			return nil, fmt.Sprintf("Invalid size entry %q — use Size:Qty (e.g. M:10)", p)
		}
		size = strings.TrimSpace(size)
		qtyStr = strings.TrimSpace(qtyStr)
		if size == "" {
			return nil, "Size label cannot be empty"
		}
		qty, err := strconv.Atoi(qtyStr)
		if err != nil || qty < 0 {
			return nil, fmt.Sprintf("Invalid quantity for size %s", size)
		}
		out = append(out, SizeStockInput{Size: size, Quantity: qty})
	}
	if len(out) == 0 {
		return nil, "sizes must include at least one Size:Qty pair"
	}
	return out, ""
}
