package main

import (
	"github.com/vladimirponomarev/gostaticblog/internal/build"

	"encoding/xml"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// canonicalHrefs returns every <link rel="canonical"> of a document, in
// document order. The build must emit exactly one per indexable page.
func canonicalHrefs(t *testing.T, doc string) []string {
	t.Helper()

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}

	var hrefs []string
	var walk func(node *html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "link" {
			var rel, href string
			for _, attr := range node.Attr {
				switch attr.Key {
				case "rel":
					rel = attr.Val
				case "href":
					href = attr.Val
				}
			}
			if rel == "canonical" {
				hrefs = append(hrefs, href)
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return hrefs
}

// sitemapDocument is an independent view of output/sitemap.xml.
type sitemapDocument struct {
	XMLName xml.Name `xml:"urlset"`
	XMLNS   string   `xml:"xmlns,attr"`
	URLs    []struct {
		Loc string `xml:"loc"`
	} `xml:"url"`
}

// readSitemap decodes output/sitemap.xml, failing the test when the file is
// missing or not well-formed.
func readSitemap(t *testing.T, dir string) sitemapDocument {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(dir, "output", "sitemap.xml"))
	if err != nil {
		t.Fatalf("read sitemap.xml: %v", err)
	}
	var doc sitemapDocument
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("sitemap.xml is not well-formed XML: %v\n%s", err, raw)
	}
	return doc
}

// sitemapLocs returns the <loc> values in document order.
func sitemapLocs(doc sitemapDocument) []string {
	locs := make([]string, 0, len(doc.URLs))
	for _, entry := range doc.URLs {
		locs = append(locs, entry.Loc)
	}
	return locs
}

// reportHasFile reports whether the build report lists name.
func reportHasFile(result build.Result, name string) bool {
	for _, file := range result.Files {
		if file.Path == name {
			return true
		}
	}
	return false
}

func TestBuildWritesCanonicalLinks(t *testing.T) {
	dir := scaffoldBlog(t)

	result, err := build.Site(testConfig(dir), build.DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	tests := []struct {
		name string
		want string
	}{
		{name: "index.html", want: "https://example.com/"},
		{name: "posts/hello-world.html", want: "https://example.com/posts/hello-world.html"},
		{name: "about.html", want: "https://example.com/about.html"},
	}
	for _, tt := range tests {
		doc := readOutputFile(t, dir, tt.name)
		hrefs := canonicalHrefs(t, doc)
		if len(hrefs) != 1 || hrefs[0] != tt.want {
			t.Errorf("%s: canonical links = %v, want exactly [%s]", tt.name, hrefs, tt.want)
		}
		// og:url and the canonical link must point at the same URL.
		if got := metaValue(t, doc, "og:url"); got != tt.want {
			t.Errorf("%s: og:url = %q, want %q", tt.name, got, tt.want)
		}
	}

	page404 := readOutputFile(t, dir, "404.html")
	if hrefs := canonicalHrefs(t, page404); len(hrefs) != 0 {
		t.Errorf("404.html: canonical links = %v, want none (the page is noindex)", hrefs)
	}
	// The generated files are part of the report even though they are not
	// posts, pages or assets.
	for _, name := range []string{"sitemap.xml", "robots.txt"} {
		if !reportHasFile(result, name) {
			t.Errorf("build report does not list %s", name)
		}
	}
}

func TestBuildCanonicalNormalizesBaseURL(t *testing.T) {
	for _, baseURL := range []string{"https://example.com", "https://example.com/", "https://example.com///"} {
		dir := scaffoldBlog(t)
		cfg := testConfig(dir)
		cfg.BaseURL = baseURL

		if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
			t.Fatalf("build.Site with baseURL %q: %v", baseURL, err)
		}

		if got := canonicalHref(t, readOutputFile(t, dir, "index.html")); got != "https://example.com/" {
			t.Errorf("baseURL %q: index canonical = %q, want https://example.com/", baseURL, got)
		}
		if got := canonicalHref(t, readOutputFile(t, dir, "posts/hello-world.html")); got != "https://example.com/posts/hello-world.html" {
			t.Errorf("baseURL %q: post canonical = %q", baseURL, got)
		}
	}
}

func TestBuildCanonicalWithSubpath(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	cfg.BaseURL = "https://example.com/blog/"

	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	for name, want := range map[string]string{
		"index.html":             "https://example.com/blog/",
		"posts/hello-world.html": "https://example.com/blog/posts/hello-world.html",
		"about.html":             "https://example.com/blog/about.html",
	} {
		if got := canonicalHref(t, readOutputFile(t, dir, name)); got != want {
			t.Errorf("%s: canonical = %q, want %q", name, got, want)
		}
	}

	// The sitemap and robots.txt use the same normalized baseURL.
	locs := sitemapLocs(readSitemap(t, dir))
	for _, want := range []string{
		"https://example.com/blog/",
		"https://example.com/blog/posts/hello-world.html",
		"https://example.com/blog/about.html",
	} {
		if !contains(locs, want) {
			t.Errorf("sitemap does not list %q: %v", want, locs)
		}
	}
	if robots := readOutputFile(t, dir, "robots.txt"); !strings.Contains(robots, "Sitemap: https://example.com/blog/sitemap.xml") {
		t.Errorf("robots.txt does not point at the subpath sitemap:\n%s", robots)
	}

	// The Atom entry and the feed id follow the same normalization.
	atom, _ := readAtomFeed(t, dir)
	if atom.ID != "https://example.com/blog/feed.xml" {
		t.Errorf("feed id = %q", atom.ID)
	}
	if len(atom.Entries) != 7 {
		t.Fatalf("feed has %d entries, want 7", len(atom.Entries))
	}
	if got := atomLinkHref(atom.Entries[0].Links, "alternate"); got != "https://example.com/blog/posts/hello-world.html" {
		t.Errorf("Atom entry link = %q", got)
	}
}

func contains(values []string, want string) bool {
	return slices.Contains(values, want)
}

func TestBuildRejectsBaseURLWithoutScheme(t *testing.T) {
	for _, baseURL := range []string{"example.com", "ftp://example.com", "https://example.com/?x=1"} {
		t.Run(baseURL, func(t *testing.T) {
			dir := scaffoldBlog(t)
			writeSiteFile(t, filepath.Join(dir, "config.yaml"), "siteTitle: \"My Blog\"\nbaseURL: \""+baseURL+"\"\n")
			useDir(t, dir)

			var stdout, stderr strings.Builder
			err := run([]string{"build"}, &stdout, &stderr)
			if err == nil {
				t.Fatalf("expected an error for baseURL %q", baseURL)
			}
			if !strings.Contains(err.Error(), "baseURL") {
				t.Errorf("error = %v, want it to mention baseURL", err)
			}
			if _, statErr := os.Stat(filepath.Join(dir, "output")); !os.IsNotExist(statErr) {
				t.Errorf("the build should stop before writing output: %v", statErr)
			}
		})
	}
}

func TestBuildCanonicalEscapesBaseURL(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	cfg.BaseURL = "https://example.com/a&b"

	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	want := "https://example.com/a&b/posts/hello-world.html"
	post := readOutputFile(t, dir, "posts/hello-world.html")
	// html.Parse decodes &amp;, so this checks both escaping and the value.
	if got := canonicalHref(t, post); got != want {
		t.Errorf("canonical = %q, want %q", got, want)
	}
	if got := metaValue(t, post, "og:url"); got != want {
		t.Errorf("og:url = %q, want %q", got, want)
	}
	if got := sitemapLocs(readSitemap(t, dir)); !contains(got, want) {
		t.Errorf("sitemap does not list %q: %v", want, got)
	}
}

func TestBuildWritesSitemapAndRobots(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "draft.md"),
		"---\ntitle: Draft\ndate: 2024-03-01\nslug: draft-post\ndraft: true\n---\nHidden\n")

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	doc := readSitemap(t, dir)
	if doc.XMLNS != "http://www.sitemaps.org/schemas/sitemap/0.9" {
		t.Errorf("sitemap xmlns = %q", doc.XMLNS)
	}
	want := []string{
		"https://example.com/",
		"https://example.com/posts/2.html",
		"https://example.com/posts/hello-world.html",
		"https://example.com/posts/markdown-basics.html",
		"https://example.com/posts/front-matter.html",
		"https://example.com/posts/code-blocks.html",
		"https://example.com/posts/templates-and-layouts.html",
		"https://example.com/posts/drafts-and-publishing.html",
		"https://example.com/posts/feed-sitemap-and-404.html",
		"https://example.com/about.html",
	}
	if got := sitemapLocs(doc); !reflect.DeepEqual(got, want) {
		t.Errorf("sitemap <loc> = %v, want %v", got, want)
	}
	for name, loc := range map[string]string{
		"index.html":             "https://example.com/",
		"posts/hello-world.html": "https://example.com/posts/hello-world.html",
		"about.html":             "https://example.com/about.html",
	} {
		if got := canonicalHref(t, readOutputFile(t, dir, name)); got != loc {
			t.Errorf("%s: canonical = %q, sitemap <loc> = %q", name, got, loc)
		}
	}
	for _, unwanted := range []string{"404.html", "feed.xml", "draft-post"} {
		if contains(sitemapLocs(doc), "https://example.com/"+unwanted) {
			t.Errorf("sitemap lists %q", unwanted)
		}
	}

	wantRobots := "User-agent: *\nAllow: /\n\nSitemap: https://example.com/sitemap.xml\n"
	if got := readOutputFile(t, dir, "robots.txt"); got != wantRobots {
		t.Errorf("robots.txt = %q, want %q", got, wantRobots)
	}
}

func TestBuildExtensionlessAddresses(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	cfg.URLs.Extensionless = true

	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	// The files keep their names; only the addresses change.
	for _, name := range []string{"index.html", "posts/hello-world.html", "about.html", "404.html"} {
		if _, err := os.Stat(filepath.Join(dir, "output", filepath.FromSlash(name))); err != nil {
			t.Errorf("output/%s is missing: %v", name, err)
		}
	}

	for name, want := range map[string]string{
		"index.html":             "https://example.com/",
		"posts/hello-world.html": "https://example.com/posts/hello-world",
		"about.html":             "https://example.com/about",
	} {
		doc := readOutputFile(t, dir, name)
		if got := canonicalHref(t, doc); got != want {
			t.Errorf("%s: canonical = %q, want %q", name, got, want)
		}
		if got := metaValue(t, doc, "og:url"); got != want {
			t.Errorf("%s: og:url = %q, want %q", name, got, want)
		}
	}

	// The 404 page stays out of the index and keeps no canonical link.
	if hrefs := canonicalHrefs(t, readOutputFile(t, dir, "404.html")); len(hrefs) != 0 {
		t.Errorf("404.html: canonical links = %v, want none", hrefs)
	}

	// Sitemap entries and the Atom ids use the same addresses, so nothing in
	// the site points at a URL the server redirects away.
	want := []string{
		"https://example.com/",
		"https://example.com/posts/2",
		"https://example.com/posts/hello-world",
		"https://example.com/posts/markdown-basics",
		"https://example.com/posts/front-matter",
		"https://example.com/posts/code-blocks",
		"https://example.com/posts/templates-and-layouts",
		"https://example.com/posts/drafts-and-publishing",
		"https://example.com/posts/feed-sitemap-and-404",
		"https://example.com/about",
	}
	if got := sitemapLocs(readSitemap(t, dir)); !reflect.DeepEqual(got, want) {
		t.Errorf("sitemap <loc> = %v, want %v", got, want)
	}

	atom, _ := readAtomFeed(t, dir)
	if len(atom.Entries) != 7 {
		t.Fatalf("feed has %d entries, want 7", len(atom.Entries))
	}
	if got := atom.Entries[0].ID; got != "https://example.com/posts/hello-world" {
		t.Errorf("Atom entry id = %q, want the extension-less canonical URL", got)
	}

	// The home page lists posts by their extension-less address. The build
	// minifies HTML, so the attribute is unquoted.
	index := readOutputFile(t, dir, "index.html")
	if !strings.Contains(index, "href=/posts/hello-world") {
		t.Errorf("index.html does not link to /posts/hello-world:\n%s", index)
	}
	if strings.Contains(index, "posts/hello-world.html") {
		t.Errorf("index.html still links to the .html address:\n%s", index)
	}
}

func TestBuildKeepsCustomRobotsTxt(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "static", "robots.txt"), "User-agent: *\nDisallow: /private\n")

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	got := readOutputFile(t, dir, "robots.txt")
	for _, want := range []string{"Disallow: /private", "Sitemap: https://example.com/sitemap.xml"} {
		if !strings.Contains(got, want) {
			t.Errorf("robots.txt missing %q:\n%s", want, got)
		}
	}
	if count := strings.Count(got, "Sitemap:"); count != 1 {
		t.Errorf("robots.txt has %d Sitemap lines, want 1:\n%s", count, got)
	}
}

func TestBuildCanonicalMatchesFeedAndSitemap(t *testing.T) {
	dir := scaffoldBlog(t)

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	canonical := canonicalHref(t, readOutputFile(t, dir, "posts/hello-world.html"))
	if canonical != "https://example.com/posts/hello-world.html" {
		t.Fatalf("canonical = %q", canonical)
	}

	atom, _ := readAtomFeed(t, dir)
	if len(atom.Entries) != 7 {
		t.Fatalf("feed has %d entries, want 7", len(atom.Entries))
	}
	entry := atom.Entries[0]
	if entry.ID != canonical {
		t.Errorf("Atom entry id = %q, want the canonical URL %q", entry.ID, canonical)
	}
	if href := atomLinkHref(entry.Links, "alternate"); href != canonical {
		t.Errorf("Atom entry link = %q, want the canonical URL %q", href, canonical)
	}

	locs := sitemapLocs(readSitemap(t, dir))
	if !contains(locs, canonical) {
		t.Errorf("sitemap <loc> misses the post canonical %q: %v", canonical, locs)
	}
	if home := canonicalHref(t, readOutputFile(t, dir, "index.html")); !contains(locs, home) {
		t.Errorf("sitemap <loc> misses the home canonical %q: %v", home, locs)
	}
}

func TestBuildWritesSitemapWithoutFeed(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	cfg.Feed.Enabled = new(false)

	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "output", "feed.xml")); !os.IsNotExist(err) {
		t.Errorf("feed.xml exists although feed.enabled is false: %v", err)
	}
	if locs := sitemapLocs(readSitemap(t, dir)); len(locs) != 10 {
		t.Errorf("sitemap has %d entries, want 10: %v", len(locs), locs)
	}
	if robots := readOutputFile(t, dir, "robots.txt"); !strings.Contains(robots, "Sitemap: https://example.com/sitemap.xml") {
		t.Errorf("robots.txt misses the Sitemap line:\n%s", robots)
	}
}

func TestBuildCanonicalIsDeterministic(t *testing.T) {
	dir := scaffoldBlog(t)
	names := []string{"index.html", "posts/hello-world.html", "about.html"}

	collect := func() ([]string, []string) {
		t.Helper()
		if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
			t.Fatalf("build.Site: %v", err)
		}
		hrefs := make([]string, 0, len(names))
		for _, name := range names {
			hrefs = append(hrefs, canonicalHref(t, readOutputFile(t, dir, name)))
		}
		return hrefs, sitemapLocs(readSitemap(t, dir))
	}

	firstHrefs, firstLocs := collect()
	secondHrefs, secondLocs := collect()

	if !reflect.DeepEqual(firstHrefs, secondHrefs) {
		t.Errorf("canonical links changed between builds: %v vs %v", firstHrefs, secondHrefs)
	}
	if !reflect.DeepEqual(firstLocs, secondLocs) {
		t.Errorf("sitemap changed between builds: %v vs %v", firstLocs, secondLocs)
	}
}
