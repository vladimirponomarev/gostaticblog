// Package robots renders robots.txt: the crawl rules plus the absolute URL of
// sitemap.xml, so search engines can find the sitemap without a manual
// submission.
package robots

import "strings"

// DefaultRules is the rule set used when the repository has no
// static/robots.txt. The 404 page is not disallowed on purpose: it carries
// <meta name="robots" content="noindex">, and a crawler must be allowed to
// fetch it to see that tag.
const DefaultRules = "User-agent: *\nAllow: /\n"

// Render returns the contents of output/robots.txt. existing is the user's
// static/robots.txt and may be nil: a custom file is kept as written and only
// gains a Sitemap: line when it has none, so hand-written crawl rules survive
// the build. Without one, DefaultRules are used. An empty sitemapURL writes no
// Sitemap: line.
func Render(existing []byte, sitemapURL string) []byte {
	rules := strings.TrimRight(string(existing), " \t\r\n")
	if strings.TrimSpace(rules) == "" {
		rules = strings.TrimRight(DefaultRules, "\n")
	}

	sitemapURL = strings.TrimSpace(sitemapURL)
	if sitemapURL == "" || hasSitemapDirective(rules) {
		return []byte(rules + "\n")
	}
	return []byte(rules + "\n\nSitemap: " + sitemapURL + "\n")
}

// hasSitemapDirective reports whether the file already points at a sitemap.
func hasSitemapDirective(content string) bool {
	for line := range strings.SplitSeq(content, "\n") {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "sitemap:") {
			return true
		}
	}
	return false
}
