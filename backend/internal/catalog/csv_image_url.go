package catalog

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/zolido/backend/internal/storage"
)

const (
	maxCSVImageBytes   = 10 * 1024 * 1024 // 10 MB per image
	maxCSVImagesPerRow = 5
	csvImageTimeout    = 20 * time.Second
)

var csvImageHTTP = &http.Client{
	Timeout: csvImageTimeout,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return fmt.Errorf("too many redirects")
		}
		if err := assertPublicHTTPURL(req.URL.String()); err != nil {
			return err
		}
		return nil
	},
}

var allowedCSVImageExt = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
	".gif":  "image/gif",
	".avif": "image/avif",
}

// ingestRemoteImageURLs downloads remote image URLs and uploads them via the
// active storage provider (Cloudinary when configured). Invalid / unreachable
// URLs are skipped; warnings are returned so the product can still be created.
func (s *Service) ingestRemoteImageURLs(ctx context.Context, sellerID string, rawURLs []string) ([]ImageInput, string) {
	if s.media == nil || len(rawURLs) == 0 {
		if len(rawURLs) > 0 && s.media == nil {
			return nil, "Image URL skipped: media storage is not configured"
		}
		return nil, ""
	}

	out := make([]ImageInput, 0, len(rawURLs))
	var warnings []string
	for i, raw := range rawURLs {
		if i >= maxCSVImagesPerRow {
			warnings = append(warnings, fmt.Sprintf("Only first %d image URLs are used", maxCSVImagesPerRow))
			break
		}
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		key, err := s.fetchAndStoreImage(ctx, raw)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("image_url %q: %s", truncateForWarn(raw, 80), err.Error()))
			continue
		}
		out = append(out, ImageInput{FileKey: key, AltText: ""})
	}
	_ = sellerID
	return out, strings.Join(warnings, "; ")
}

func (s *Service) fetchAndStoreImage(ctx context.Context, rawURL string) (string, error) {
	if err := assertPublicHTTPURL(rawURL); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("invalid URL")
	}
	req.Header.Set("User-Agent", "ZOLIDO-CSV-Import/1.0")
	req.Header.Set("Accept", "image/*,*/*;q=0.8")

	resp, err := csvImageHTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("could not download image")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("download failed (HTTP %d)", resp.StatusCode)
	}

	limited := io.LimitReader(resp.Body, maxCSVImageBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("could not read image bytes")
	}
	if int64(len(data)) > maxCSVImageBytes {
		return "", fmt.Errorf("image exceeds 10 MB limit")
	}

	detected := http.DetectContentType(data)
	if !strings.HasPrefix(detected, "image/") {
		// Some CDNs send octet-stream; fall back to extension / Content-Type header.
		ct := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
		if strings.HasPrefix(ct, "image/") {
			detected = ct
		} else {
			return "", fmt.Errorf("URL is not an image")
		}
	}

	ext := extFromImageContentType(detected)
	if ext == "" {
		ext = extFromURLPath(rawURL)
	}
	if ext == "" {
		ext = ".jpg"
	}

	key := fmt.Sprintf("seller/%s/%s%s", time.Now().Format("2006/01"), uuid.NewString(), ext)
	obj, err := s.media.Upload(ctx, storage.UploadInput{
		Key:         key,
		ContentType: detected,
		Body:        bytes.NewReader(data),
		Size:        int64(len(data)),
		Kind:        storage.KindImage,
	})
	if err != nil {
		return "", fmt.Errorf("storage upload failed")
	}
	return obj.Key, nil
}

func parseCSVImageURLs(rec []string, col map[string]int) []string {
	raw := csvCell(rec, col, "image_url")
	if raw == "" {
		raw = csvCell(rec, col, "image_urls")
	}
	if raw == "" {
		return nil
	}
	// Multiple URLs are separated by | only (commas often appear in CDN query params).
	parts := strings.Split(raw, "|")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func assertPublicHTTPURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("invalid URL")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("only http/https image URLs are allowed")
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("invalid URL host")
	}
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".localhost") {
		return fmt.Errorf("private/local image URLs are not allowed")
	}
	ips, err := net.LookupIP(host)
	if err != nil {
		// DNS failure — still attempt download later; or reject early.
		return fmt.Errorf("could not resolve image host")
	}
	for _, ip := range ips {
		if !ip.IsGlobalUnicast() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsPrivate() || ip.IsMulticast() {
			return fmt.Errorf("private/local image URLs are not allowed")
		}
	}
	return nil
}

func extFromImageContentType(ct string) string {
	ct = strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))
	switch ct {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "image/avif":
		return ".avif"
	default:
		return ""
	}
}

func extFromURLPath(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	ext := strings.ToLower(path.Ext(u.Path))
	if _, ok := allowedCSVImageExt[ext]; ok {
		return ext
	}
	return ""
}

func truncateForWarn(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
