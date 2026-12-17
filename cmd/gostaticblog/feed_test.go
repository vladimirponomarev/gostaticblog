package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"

	"github.com/vladimirponomarev/gostaticblog/internal/build"
	"github.com/vladimirponomarev/gostaticblog/internal/content"
	"github.com/vladimirponomarev/gostaticblog/internal/feed"
)

// atomFeed is an independent view of output/feed.xml: encoding/xml has to
// accept the file before any test can look at its elements.
type atomFeed struct {
	ID      string      `xml:"id"`
	Title   string      `xml:"title"`
	Updated string      `xml:"updated"`
	Links   []atomLink  `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}

type atomLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr"`
}

type atomEntry struct {
	ID        string     `xml:"id"`
	Title     string     `xml:"title"`
	Published string     `xml:"published"`
	Updated   string     `xml:"updated"`
	Summary   string     `xml:"summary"`
	Links     []atomLink `xml:"link"`
	Content   struct {
		Type string `xml:"type,attr"`
		Body string `xml:",chardata"`
	} `xml:"content"`
}

// readAtomFeed decodes output/feed.xml, failing the test when the XML is not
// well formed.
func readAtomFeed(t *testing.T, dir string) (atomFeed, []byte) {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(dir, "output", "feed.xml"))
	if err != nil {
		t.Fatalf("read feed.xml: %v", err)
	}

	var doc atomFeed
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("feed.xml is not well-formed XML: %v\n%s", err, raw)
	}
	return doc, raw
}

// atomLinkHref returns the href of the first link with the given rel.
func atomLinkHref(links []atomLink, rel string) string {
	for _, link := range links {
		if link.Rel == rel {
			return link.Href
		}
	}
	return ""
}

// discoveredFeed is an Atom autodiscovery <link> of an HTML page.
type discoveredFeed struct {
	Rel  string
	Type string
	Href string
}

// discoveredFeeds returns every autodiscovery link of an HTML document.
func discoveredFeeds(t *testing.T, doc string) []discoveredFeed {
	t.Helper()

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}

	var found []discoveredFeed
	var walk func(node *html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "link" {
			var link discoveredFeed
			for _, attr := range node.Attr {
				switch attr.Key {
				case "rel":
					link.Rel = attr.Val
				case "type":
					link.Type = attr.Val
				case "href":
					link.Href = attr.Val
				}
			}
			if link.Rel == "alternate" && link.Type == "application/atom+xml" {
				found = append(found, link)
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return found
}

func TestBuildWritesAtomFeed(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)

	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	doc, raw := readAtomFeed(t, dir)
	if doc.ID != "https://example.com/feed.xml" {
		t.Errorf("feed id = %q", doc.ID)
	}
	if doc.Title != "My Blog" {
		t.Errorf("feed title = %q", doc.Title)
	}
	if _, err := time.Parse(time.RFC3339, doc.Updated); err != nil {
		t.Errorf("feed updated = %q: %v", doc.Updated, err)
	}
	if href := atomLinkHref(doc.Links, "self"); href != "https://example.com/feed.xml" {
		t.Errorf("link rel=self href = %q", href)
	}
	if href := atomLinkHref(doc.Links, "alternate"); href != "https://example.com/" {
		t.Errorf("link rel=alternate href = %q", href)
	}

	if len(doc.Entries) != 7 {
		t.Fatalf("feed has %d entries, want all 7 scaffolded posts", len(doc.Entries))
	}
	entry := doc.Entries[0]
	if entry.ID != "https://example.com/posts/hello-world.html" {
		t.Errorf("entry id = %q", entry.ID)
	}
	if entry.Title != "Hello, world" {
		t.Errorf("entry title = %q", entry.Title)
	}
	for field, value := range map[string]string{"published": entry.Published, "updated": entry.Updated} {
		if _, err := time.Parse(time.RFC3339, value); err != nil {
			t.Errorf("entry %s = %q: %v", field, value, err)
		}
	}
	if href := atomLinkHref(entry.Links, "alternate"); href != entry.ID {
		t.Errorf("entry link rel=alternate href = %q, want %q", href, entry.ID)
	}
	if entry.Content.Type != "html" {
		t.Errorf("entry content type = %q, want html", entry.Content.Type)
	}
	if !strings.Contains(entry.Content.Body, "This is the first post") {
		t.Errorf("entry content = %q", entry.Content.Body)
	}

	// XML is never minified: the file must be exactly what the renderer
	// produced, which also keeps the indentation readable in a validator.
	posts, err := content.LoadPosts(filepath.Join(dir, "content", "posts"))
	if err != nil {
		t.Fatalf("LoadPosts: %v", err)
	}
	want, err := feed.Render(posts, feed.Options{
		Title:    cfg.SiteTitle,
		BaseURL:  cfg.BaseURL,
		Filename: cfg.Feed.OutputPath(),
		Limit:    cfg.Feed.MaxEntries(),
	}, time.Now())
	if err != nil {
		t.Fatalf("feed.Render: %v", err)
	}
	if !bytes.Equal(raw, want) {
		t.Errorf("feed.xml differs from the renderer output (was it minified?\n%s", raw)
	}
}

func TestFeedAutodiscoveryLinks(t *testing.T) {
	dir := scaffoldBlog(t)
	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	for _, page := range []string{"index.html", "about.html", "posts/hello-world.html"} {
		links := discoveredFeeds(t, readOutputFile(t, dir, page))
		if len(links) != 1 {
			t.Fatalf("%s has %d autodiscovery links, want 1", page, len(links))
		}
		if links[0].Href != "https://example.com/feed.xml" {
			t.Errorf("%s: autodiscovery href = %q, want the absolute feed URL", page, links[0].Href)
		}
	}
}

func TestFeedLinksUseBasePath(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	cfg.BaseURL = "https://example.com/blog/"

	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	doc, _ := readAtomFeed(t, dir)
	if href := atomLinkHref(doc.Links, "self"); href != "https://example.com/blog/feed.xml" {
		t.Errorf("link rel=self href = %q", href)
	}
	if doc.Entries[0].ID != "https://example.com/blog/posts/hello-world.html" {
		t.Errorf("entry id = %q", doc.Entries[0].ID)
	}

	for _, page := range []string{"index.html", "posts/hello-world.html"} {
		links := discoveredFeeds(t, readOutputFile(t, dir, page))
		if len(links) != 1 || links[0].Href != "https://example.com/blog/feed.xml" {
			t.Errorf("%s: autodiscovery links = %+v", page, links)
		}
	}
}

func TestBuildFeedDisabled(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	cfg.Feed.Enabled = new(false)

	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	for _, name := range []string{"feed.xml", "feed.xml.gz", "feed.xml.br"} {
		if _, err := os.Stat(filepath.Join(dir, "output", name)); !os.IsNotExist(err) {
			t.Errorf("%s should not exist when the feed is disabled: %v", name, err)
		}
	}
	if links := discoveredFeeds(t, readOutputFile(t, dir, "index.html")); len(links) != 0 {
		t.Errorf("disabled feed still has autodiscovery links: %+v", links)
	}
}

func TestBuildFeedCustomFilename(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	cfg.Feed.Filename = "atom.xml"

	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "output", "feed.xml")); !os.IsNotExist(err) {
		t.Errorf("default feed.xml should not be written when a filename is configured: %v", err)
	}
	doc := atomFeed{}
	raw, err := os.ReadFile(filepath.Join(dir, "output", "atom.xml"))
	if err != nil {
		t.Fatalf("read atom.xml: %v", err)
	}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("atom.xml is not well-formed: %v", err)
	}
	if doc.ID != "https://example.com/atom.xml" {
		t.Errorf("feed id = %q", doc.ID)
	}
	links := discoveredFeeds(t, readOutputFile(t, dir, "index.html"))
	if len(links) != 1 || links[0].Href != "https://example.com/atom.xml" {
		t.Errorf("autodiscovery links = %+v", links)
	}

	if got := gunzipFile(t, filepath.Join(dir, "output", "atom.xml.gz")); !bytes.Equal(got, raw) {
		t.Error("atom.xml.gz does not decompress to atom.xml")
	}
	if got := brotliFile(t, filepath.Join(dir, "output", "atom.xml.br")); !bytes.Equal(got, raw) {
		t.Error("atom.xml.br does not decompress to atom.xml")
	}
}

func TestBuildPrecompressesFeed(t *testing.T) {
	dir := scaffoldBlog(t)
	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(dir, "output", "feed.xml"))
	if err != nil {
		t.Fatalf("read feed.xml: %v", err)
	}
	if got := gunzipFile(t, filepath.Join(dir, "output", "feed.xml.gz")); !bytes.Equal(got, raw) {
		t.Error("feed.xml.gz does not decompress to feed.xml")
	}
	if got := brotliFile(t, filepath.Join(dir, "output", "feed.xml.br")); !bytes.Equal(got, raw) {
		t.Error("feed.xml.br does not decompress to feed.xml")
	}
}

func TestBuildFeedHonoursLimitAndDrafts(t *testing.T) {
	dir := t.TempDir()
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 1; i <= 25; i++ {
		body := fmt.Sprintf("---\ntitle: \"Post %02d\"\ndate: %s\nslug: post-%02d\n---\n\nBody %d\n",
			i, base.AddDate(0, 0, i).Format("2006-01-02"), i, i)
		writeSiteFile(t, filepath.Join(dir, "content", "posts", fmt.Sprintf("post-%02d.md", i)), body)
	}
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "draft.md"),
		"---\ntitle: Draft\ndate: 2024-12-31\nslug: draft\ndraft: true\n---\nHidden\n")

	cfg := testConfig(dir)
	cfg.Feed.Limit = new(20)
	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	doc, _ := readAtomFeed(t, dir)
	if len(doc.Entries) != 20 {
		t.Fatalf("feed has %d entries, want 20", len(doc.Entries))
	}
	if doc.Entries[0].ID != "https://example.com/posts/post-25.html" {
		t.Errorf("first entry = %q, want the newest post", doc.Entries[0].ID)
	}
	if doc.Entries[19].ID != "https://example.com/posts/post-06.html" {
		t.Errorf("last entry = %q, want the 20th newest post", doc.Entries[19].ID)
	}
	for _, entry := range doc.Entries {
		if strings.Contains(entry.ID, "/draft") {
			t.Errorf("draft leaked into the feed: %q", entry.ID)
		}
	}
}

func TestBuildRejectsRSSFeedFormat(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "config.yaml"), `siteTitle: "My Blog"
baseURL: "https://example.com"
feed:
  format: rss
`)
	useDir(t, dir)

	var stdout, stderr strings.Builder
	err := run([]string{"build"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected an error for feed.format: rss")
	}
	for _, want := range []string{"feed.format", "Atom"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want it to mention %q", err, want)
		}
	}
	if _, statErr := os.Stat(filepath.Join(dir, "output", "feed.xml")); !os.IsNotExist(statErr) {
		t.Errorf("feed.xml should not exist after a rejected build: %v", statErr)
	}
}

func TestRunBuildReportListsFeed(t *testing.T) {
	dir := scaffoldBlog(t)
	useDir(t, dir)

	var stdout, stderr strings.Builder
	if err := run([]string{"build", "--report"}, &stdout, &stderr); err != nil {
		t.Fatalf("run build: %v", err)
	}

	out := stdout.String()
	if !strings.Contains(out, "feed.xml") {
		t.Errorf("report does not list feed.xml:\n%s", out)
	}
	for _, want := range []string{"sitemap.xml", "robots.txt"} {
		if !strings.Contains(out, want) {
			t.Errorf("report does not list %s:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "XML and plain text (feed.xml, sitemap.xml, robots.txt) are pre-compressed but never minified.") {
		t.Errorf("report note about XML is missing:\n%s", out)
	}
}

func TestBuildEmptySiteWritesFeed(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "content", "posts"), 0o755); err != nil {
		t.Fatalf("create content dir: %v", err)
	}

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	doc, _ := readAtomFeed(t, dir)
	if len(doc.Entries) != 0 {
		t.Errorf("empty site feed has %d entries", len(doc.Entries))
	}
	if _, err := time.Parse(time.RFC3339, doc.Updated); err != nil {
		t.Errorf("feed updated = %q: %v", doc.Updated, err)
	}
}

func TestBuildFeedEscapesHTML(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "escaping.md"),
		"---\ntitle: Escaping\ndate: 2024-05-01\nslug: escaping\n---\n\n<b>bold</b> & raw\n")

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	doc, raw := readAtomFeed(t, dir)
	text := string(raw)
	if !strings.Contains(text, "&lt;b&gt;bold&lt;/b&gt;") {
		t.Errorf("feed content is not escaped:\n%s", text)
	}
	if strings.Contains(text, "<b>") {
		t.Errorf("feed still contains raw HTML:\n%s", text)
	}

	var escaped *atomEntry
	for i := range doc.Entries {
		if doc.Entries[i].ID == "https://example.com/posts/escaping.html" {
			escaped = &doc.Entries[i]
		}
	}
	if escaped == nil {
		t.Fatalf("escaping post is missing from the feed: %+v", doc.Entries)
	}
	if !strings.Contains(escaped.Content.Body, "<b>bold</b>") {
		t.Errorf("content does not decode back to the post HTML: %q", escaped.Content.Body)
	}
	if strings.ContainsAny(escaped.Summary, "<>") || !strings.Contains(escaped.Summary, "bold") {
		t.Errorf("summary = %q, want plain text", escaped.Summary)
	}
}
