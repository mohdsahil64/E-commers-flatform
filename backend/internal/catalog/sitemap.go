package catalog

import (
	"context"
	"encoding/xml"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const siteOrigin = "https://zolido.in"

// sitemapLink is one public URL Google should crawl. Admin paths are never included.
type sitemapLink struct {
	Loc        string
	LastMod    string
	ChangeFreq string
	Priority   string
}

func staticSitemapLinks() []sitemapLink {
	type row struct {
		path     string
		freq     string
		priority string
	}
	rows := []row{
		{"/", "daily", "1.0"},
		{"/men", "daily", "0.9"},
		{"/women", "daily", "0.9"},
		{"/boys", "daily", "0.8"},
		{"/girls", "daily", "0.8"},
		{"/collections", "weekly", "0.8"},
		{"/search", "weekly", "0.5"},
		{"/about", "monthly", "0.7"},
		{"/contact", "monthly", "0.6"},
		{"/team", "monthly", "0.4"},
		{"/login", "monthly", "0.6"},
		{"/support", "monthly", "0.5"},
		{"/shipping", "yearly", "0.4"},
		{"/refund", "yearly", "0.4"},
		{"/privacy", "yearly", "0.3"},
		{"/terms", "yearly", "0.3"},
		{"/cookies", "yearly", "0.2"},
		{"/seller/register", "weekly", "0.9"},
		{"/seller/login", "monthly", "0.7"},
		{"/seller/forgot-password", "yearly", "0.3"},
	}
	out := make([]sitemapLink, 0, len(rows))
	for _, r := range rows {
		out = append(out, sitemapLink{
			Loc:        siteOrigin + r.path,
			ChangeFreq: r.freq,
			Priority:   r.priority,
		})
	}
	return out
}

// SitemapLinks returns live catalogue URLs (products, categories, collections).
// Seller-desk paths under /seller/ are not generated here — that prefix is the
// seller app, and only its public auth pages are listed in staticSitemapLinks.
func (r *StorefrontRepository) SitemapLinks(ctx context.Context) ([]sitemapLink, error) {
	var out []sitemapLink

	products, err := r.sitemapQuery(ctx, `
		SELECT p.slug, to_char(p.updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD')
		FROM products p
		WHERE p.status = 'approved'
		  AND (SELECT count(*) FROM product_images pi WHERE pi.product_id = p.id) >= 3
		  AND p.slug <> ''
		  AND EXISTS (
		    SELECT 1 FROM seller_listings sl
		    JOIN sellers s ON s.id = sl.seller_id
		    WHERE sl.product_id = p.id
		      AND sl.status = 'active'
		      AND s.status = 'approved'
		  )
		ORDER BY p.updated_at DESC
		LIMIT 20000`, "/product/", "weekly", "0.8")
	if err != nil {
		return nil, err
	}
	out = append(out, products...)

	categories, err := r.sitemapQuery(ctx, `
		SELECT slug, to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD')
		FROM categories
		WHERE is_active = TRUE AND slug <> ''
		ORDER BY slug
		LIMIT 2000`, "/category/", "weekly", "0.7")
	if err != nil {
		return nil, err
	}
	out = append(out, categories...)

	collections, err := r.sitemapQuery(ctx, `
		SELECT slug, to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD')
		FROM collections
		WHERE is_active = TRUE AND slug <> ''
		ORDER BY slug
		LIMIT 500`, "/collections/", "weekly", "0.6")
	if err != nil {
		return nil, err
	}
	out = append(out, collections...)
	return out, nil
}

func (r *StorefrontRepository) sitemapQuery(ctx context.Context, q, prefix, freq, priority string) ([]sitemapLink, error) {
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []sitemapLink
	for rows.Next() {
		var slug, lastMod string
		if err := rows.Scan(&slug, &lastMod); err != nil {
			return nil, err
		}
		slug = strings.TrimSpace(slug)
		if slug == "" {
			continue
		}
		out = append(out, sitemapLink{
			Loc:        siteOrigin + prefix + url.PathEscape(slug),
			LastMod:    lastMod,
			ChangeFreq: freq,
			Priority:   priority,
		})
	}
	return out, rows.Err()
}

func (s *Service) SitemapLinks(ctx context.Context) ([]sitemapLink, error) {
	return s.storeRead().SitemapLinks(ctx)
}

func (h *Handler) sitemap(c *fiber.Ctx) error {
	links := staticSitemapLinks()
	if extra, err := h.svc.SitemapLinks(c.Context()); err == nil {
		links = append(links, extra...)
	}
	c.Set("Content-Type", "application/xml; charset=utf-8")
	c.Set("Cache-Control", "public, max-age=3600")
	return c.SendString(renderSitemap(links))
}

func renderSitemap(links []sitemapLink) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString("\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	b.WriteString("\n")
	for _, link := range links {
		if link.Loc == "" {
			continue
		}
		b.WriteString("  <url><loc>")
		xmlEscape(&b, link.Loc)
		b.WriteString("</loc>")
		if link.LastMod != "" {
			b.WriteString("<lastmod>")
			xmlEscape(&b, link.LastMod)
			b.WriteString("</lastmod>")
		}
		if link.ChangeFreq != "" {
			b.WriteString("<changefreq>")
			xmlEscape(&b, link.ChangeFreq)
			b.WriteString("</changefreq>")
		}
		if link.Priority != "" {
			b.WriteString("<priority>")
			xmlEscape(&b, link.Priority)
			b.WriteString("</priority>")
		}
		b.WriteString("</url>\n")
	}
	b.WriteString("</urlset>\n")
	return b.String()
}

func xmlEscape(b *strings.Builder, s string) {
	_ = xml.EscapeText(b, []byte(s))
}
