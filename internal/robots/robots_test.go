package robots

import (
	"strings"
	"testing"
)

const sitemapURL = "https://example.com/sitemap.xml"

func TestRenderDefault(t *testing.T) {
	got := string(Render(nil, sitemapURL))
	want := "User-agent: *\nAllow: /\n\nSitemap: https://example.com/sitemap.xml\n"
	if got != want {
		t.Errorf("Render(nil) = %q, want %q", got, want)
	}
}

func TestRenderKeepsCustomRules(t *testing.T) {
	existing := []byte("User-agent: *\nDisallow: /private\n")

	got := string(Render(existing, sitemapURL))
	for _, want := range []string{"Disallow: /private", "Sitemap: https://example.com/sitemap.xml"} {
		if !strings.Contains(got, want) {
			t.Errorf("robots.txt missing %q:\n%s", want, got)
		}
	}
	if count := strings.Count(got, "Sitemap:"); count != 1 {
		t.Errorf("robots.txt has %d Sitemap lines, want 1:\n%s", count, got)
	}
}

func TestRenderKeepsExistingSitemapDirective(t *testing.T) {
	existing := []byte("User-agent: *\nsitemap: https://cdn.example.com/sitemap.xml\n")

	got := string(Render(existing, sitemapURL))
	if got != string(existing) {
		t.Errorf("Render() = %q, want the file unchanged (%q)", got, existing)
	}
	if strings.Contains(got, sitemapURL) {
		t.Errorf("Render() added a second sitemap:\n%s", got)
	}
}

func TestRenderWithoutSitemapURL(t *testing.T) {
	got := string(Render(nil, " "))
	want := "User-agent: *\nAllow: /\n"
	if got != want {
		t.Errorf("Render(nil, \"\") = %q, want %q", got, want)
	}
}

func TestRenderIgnoresBlankExistingFile(t *testing.T) {
	got := string(Render([]byte("  \n\n"), sitemapURL))
	want := "User-agent: *\nAllow: /\n\nSitemap: https://example.com/sitemap.xml\n"
	if got != want {
		t.Errorf("Render(blank) = %q, want %q", got, want)
	}
}
