package catalog

import (
	"strings"
	"testing"
)

func TestRenderSitemapEscapesAndSkipsAdmin(t *testing.T) {
	body := renderSitemap([]sitemapLink{
		{Loc: "https://zolido.in/search?q=a&b", ChangeFreq: "weekly", Priority: "0.5"},
		{Loc: ""},
	})
	if !strings.Contains(body, "q=a&amp;b") {
		t.Fatalf("expected escaped query, got %s", body)
	}
	if strings.Contains(body, "z-ops") || strings.Contains(strings.ToLower(body), "admin") {
		t.Fatalf("sitemap leaked an admin path: %s", body)
	}
	if !strings.Contains(body, "<urlset") || !strings.Contains(body, "</urlset>") {
		t.Fatalf("missing urlset: %s", body)
	}
}

func TestStaticSitemapIncludesSellerRegisterNotAdmin(t *testing.T) {
	links := staticSitemapLinks()
	var sawRegister bool
	for _, link := range links {
		if strings.Contains(link.Loc, "/seller/register") {
			sawRegister = true
		}
		if strings.Contains(link.Loc, "z-ops") || strings.Contains(link.Loc, "/admin") {
			t.Fatalf("admin URL in sitemap: %s", link.Loc)
		}
	}
	if !sawRegister {
		t.Fatal("expected seller register in the static sitemap")
	}
}
