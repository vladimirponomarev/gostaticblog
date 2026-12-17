// Package siteurl builds the absolute URLs that the generated site exposes.
//
// It is the single source of truth for every absolute address the build
// writes: <link rel="canonical">, og:url, Atom <id> and <link> elements,
// <loc> in sitemap.xml and the Sitemap: line in robots.txt. Reusing one
// helper keeps all of them byte-identical, so a canonical can never differ
// from the sitemap entry by a trailing slash or a missing sub-path.
package siteurl

import "strings"

// Kind identifies the generated file a canonical URL points at.
type Kind int

const (
	// Index is output/index.html: the home page, whose canonical URL always
	// ends with a slash.
	Index Kind = iota
	// Post is output/posts/<slug>.html.
	Post
	// Page is output/<slug>.html.
	Page
)

// Style selects how the address of a page is written. The build always writes
// the same files, named after the slug and ending in ".html"; the style only
// decides what the canonical link, og:url, the Atom ids, the sitemap entries
// and the links between the pages say.
type Style int

const (
	// HTML is the default: a page is addressed by its file, /about.html and
	// /posts/hello-world.html. Every static host serves such an address
	// without extra configuration.
	HTML Style = iota
	// Extensionless drops the suffix: /about and /posts/hello-world. The files
	// keep their ".html" names, so the web server has to map the address to the
	// file and redirect ".html" to the address (the nginx configuration in the
	// README does both). Without that mapping the address is a 404, which is
	// why the style is opt-in.
	Extensionless
)

// StyleOf returns Extensionless when on is true and HTML otherwise. It lets
// every caller derive the style from a single boolean config value.
func StyleOf(on bool) Style {
	if on {
		return Extensionless
	}
	return HTML
}

// suffix returns the file extension the style keeps in an address.
func (s Style) suffix() string {
	if s == Extensionless {
		return ""
	}
	return ".html"
}

// Base normalizes a configured baseURL: surrounding whitespace and every
// trailing slash are removed. "https://example.com/", "https://example.com"
// and "https://example.com///" all become "https://example.com", while
// "https://example.com/blog/" becomes "https://example.com/blog". A sub-path
// therefore never turns into a double slash.
func Base(baseURL string) string {
	return strings.TrimRight(strings.TrimSpace(baseURL), "/")
}

// Canonical returns the absolute URL of a generated page in the default HTML
// style, which is both its <link rel="canonical"> and its og:url. The home page
// keeps a trailing slash (https://example.com/), because search engines treat
// the slash-less form as a different URL; every other page ends with an .html
// file and no slash.
//
// Without a baseURL the function returns a site-absolute path ("/about.html")
// so template previews stay readable; the build itself rejects an empty
// baseURL before anything is rendered.
func Canonical(baseURL string, kind Kind, slug string) string {
	return CanonicalFor(baseURL, HTML, kind, slug)
}

// CanonicalFor is Canonical with an explicit address style: Extensionless drops
// the ".html" suffix and yields "/about" and "/posts/hello-world". The home page
// keeps its trailing slash in both styles, because "/" is its only address.
func CanonicalFor(baseURL string, style Style, kind Kind, slug string) string {
	base := Base(baseURL)
	switch kind {
	case Index:
		return base + "/"
	case Post:
		return base + "/posts/" + strings.Trim(slug, "/") + style.suffix()
	default:
		return base + "/" + strings.Trim(slug, "/") + style.suffix()
	}
}

// Join appends a file path relative to the site root to baseURL. It builds the
// feed URL (also used for autodiscovery) and the sitemap URL named in
// robots.txt, so those never end up with a double slash either.
func Join(baseURL, rel string) string {
	return Base(baseURL) + "/" + strings.TrimLeft(strings.TrimSpace(rel), "/")
}
