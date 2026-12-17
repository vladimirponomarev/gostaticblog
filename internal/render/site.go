package render

import (
	"net/url"
	"strings"
	"time"

	"github.com/vladimirponomarev/gostaticblog/internal/siteurl"
)

// SiteInfo is the site-wide data available to every template as {{.Site}}.
type SiteInfo struct {
	Title    string
	BaseURL  string
	BasePath string // "/" or "/blog/" — always starts and ends with a slash
	// Extensionless reports whether page addresses omit the ".html" suffix
	// (urls.extensionless in config.yaml). PageInfo.URL and PostSummary.URL are
	// already built with it; a template that writes a link by hand can use the
	// flag to do the same.
	Extensionless bool
	// FeedURL is the absolute URL of the Atom feed, used for the
	// autodiscovery <link>. It is empty when the feed is disabled.
	FeedURL string
	// SEO holds the site-wide Open Graph and Twitter Card defaults from the
	// "seo:" section of config.yaml.
	SEO  SEOInfo
	Year int
}

// SEOInfo holds the site-wide defaults for Open Graph and Twitter Cards. A
// document overrides them through front matter.
type SEOInfo struct {
	Description    string
	Image          string // absolute URL, empty when unset
	Locale         string
	TwitterSite    string
	TwitterCreator string
}

// NewSiteInfo builds the template context for a site.
func NewSiteInfo(title, baseURL string) SiteInfo {
	return SiteInfo{
		Title:    title,
		BaseURL:  baseURL,
		BasePath: BasePath(baseURL),
		Year:     time.Now().Year(),
	}
}

// WithFeed returns a copy of the site info that advertises an Atom feed at
// feedURL. An empty feedURL leaves the autodiscovery link out.
func (s SiteInfo) WithFeed(feedURL string) SiteInfo {
	s.FeedURL = strings.TrimSpace(feedURL)
	return s
}

// WithExtensionless returns a copy of the site info that addresses pages
// without the ".html" suffix, matching urls.extensionless in config.yaml.
func (s SiteInfo) WithExtensionless(on bool) SiteInfo {
	s.Extensionless = on
	return s
}

// suffix is the file extension the site keeps in page addresses: empty in the
// extension-less style, ".html" otherwise.
func (s SiteInfo) suffix() string {
	if s.Extensionless {
		return ""
	}
	return ".html"
}

// canonical returns the absolute address of a page in the site's style. It is
// the single helper behind the canonical link, og:url and the sitemap entry, so
// a page can never be named two different ways.
func (s SiteInfo) canonical(kind siteurl.Kind, slug string) string {
	return siteurl.CanonicalFor(s.BaseURL, siteurl.StyleOf(s.Extensionless), kind, slug)
}

// WithSEO returns a copy of the site info with the configured SEO defaults.
// A relative image is resolved to an absolute URL against baseURL.
func (s SiteInfo) WithSEO(seo SEOInfo) SiteInfo {
	s.SEO = SEOInfo{
		Description:    strings.TrimSpace(seo.Description),
		Image:          AbsoluteURL(s.BaseURL, seo.Image),
		Locale:         strings.TrimSpace(seo.Locale),
		TwitterSite:    normalizeHandle(seo.TwitterSite),
		TwitterCreator: normalizeHandle(seo.TwitterCreator),
	}
	return s
}

// BasePath returns the URL path that static assets and pages are served from.
// It is derived from baseURL so the site also works when it is hosted in a
// subdirectory, e.g. "https://example.com/blog" yields "/blog/".
func BasePath(baseURL string) string {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return "/"
	}

	u, err := url.Parse(baseURL)
	if err != nil || u.Path == "" {
		return "/"
	}

	p := u.Path
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if !strings.HasSuffix(p, "/") {
		p += "/"
	}
	return p
}

// AbsoluteURL resolves ref against baseURL. ref may be:
//
//   - a full URL, which is returned unchanged;
//   - a site-absolute path such as "/og.png";
//   - a path relative to the site root such as "og.png" (files in static/ are
//     served from the site root, so "og.png" means static/og.png).
//
// An empty ref yields an empty string. Without a usable baseURL the reference
// is returned as written, which keeps template previews readable.
func AbsoluteURL(baseURL, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	if u, err := url.Parse(ref); err == nil && u.IsAbs() {
		return ref
	}

	base, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || base.Scheme == "" || base.Host == "" {
		return ref
	}
	if !strings.HasSuffix(base.Path, "/") {
		base.Path += "/"
	}
	base.RawQuery, base.Fragment = "", ""

	rel, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	return base.ResolveReference(rel).String()
}

// SiteURL returns the absolute URL of the site root, with a trailing slash:
// the canonical URL of the home page.
func SiteURL(baseURL string) string {
	return siteurl.Canonical(baseURL, siteurl.Index, "")
}

// normalizeHandle makes a Twitter account usable in a card tag: the value is
// trimmed and a missing "@" is added, because front matter is written by hand.
func normalizeHandle(handle string) string {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return ""
	}
	if !strings.HasPrefix(handle, "@") {
		handle = "@" + handle
	}
	return handle
}
