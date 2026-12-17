package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/vladimirponomarev/gostaticblog/internal/build"
	"github.com/vladimirponomarev/gostaticblog/internal/theme"
)

// iconLink is one <link> element whose rel mentions "icon".
type iconLink struct {
	Rel  string
	Href string
	Type string
}

// parseIconLinks returns every icon link of an HTML document.
func parseIconLinks(t *testing.T, doc string) []iconLink {
	t.Helper()

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}

	var links []iconLink
	var walk func(node *html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "link" {
			var link iconLink
			for _, attr := range node.Attr {
				switch attr.Key {
				case "rel":
					link.Rel = attr.Val
				case "href":
					link.Href = attr.Val
				case "type":
					link.Type = attr.Val
				}
			}
			if strings.Contains(link.Rel, "icon") {
				links = append(links, link)
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return links
}

// iconHrefs maps rel to href for every icon link of a document.
func iconHrefs(t *testing.T, doc string) map[string]string {
	t.Helper()

	hrefs := make(map[string]string)
	for _, link := range parseIconLinks(t, doc) {
		hrefs[link.Rel] = link.Href
	}
	return hrefs
}

func TestBuildWritesDefaultFavicons(t *testing.T) {
	dir := scaffoldBlog(t)
	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	outputDir := filepath.Join(dir, "output")
	svg, err := os.ReadFile(filepath.Join(outputDir, "favicon.svg"))
	if err != nil {
		t.Fatalf("read favicon.svg: %v", err)
	}
	if !bytes.HasPrefix(svg, []byte("<svg")) {
		t.Errorf("favicon.svg is not an SVG document: %q", svg)
	}

	ico, err := os.ReadFile(filepath.Join(outputDir, "favicon.ico"))
	if err != nil {
		t.Fatalf("read favicon.ico: %v", err)
	}
	if !bytes.HasPrefix(ico, []byte{0x00, 0x00, 0x01, 0x00}) {
		t.Errorf("favicon.ico has no ICO header: % x", ico[:4])
	}

	png, err := os.ReadFile(filepath.Join(outputDir, "apple-touch-icon.png"))
	if err != nil {
		t.Fatalf("read apple-touch-icon.png: %v", err)
	}
	if !bytes.HasPrefix(png, []byte("\x89PNG\r\n\x1a\n")) {
		t.Errorf("apple-touch-icon.png has no PNG signature: % x", png[:8])
	}

	for _, page := range []string{"index.html", "about.html", "posts/hello-world.html"} {
		hrefs := iconHrefs(t, readOutputFile(t, dir, page))
		for rel, want := range map[string]string{
			"icon":             "/favicon.svg",
			"alternate icon":   "/favicon.ico",
			"apple-touch-icon": "/apple-touch-icon.png",
		} {
			if hrefs[rel] != want {
				t.Errorf("%s: link rel=%q href = %q, want %q", page, rel, hrefs[rel], want)
			}
		}
	}

	for _, link := range parseIconLinks(t, readOutputFile(t, dir, "index.html")) {
		if link.Rel == "icon" && link.Type != "image/svg+xml" {
			t.Errorf("link rel=icon type = %q, want image/svg+xml", link.Type)
		}
	}
}

func TestFaviconLinksUseBasePath(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	cfg.BaseURL = "https://example.com/blog/"

	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	for _, page := range []string{"index.html", "posts/hello-world.html"} {
		hrefs := iconHrefs(t, readOutputFile(t, dir, page))
		if hrefs["icon"] != "/blog/favicon.svg" {
			t.Errorf("%s: link rel=icon href = %q, want /blog/favicon.svg", page, hrefs["icon"])
		}
		if hrefs["alternate icon"] != "/blog/favicon.ico" {
			t.Errorf("%s: link rel=alternate icon href = %q, want /blog/favicon.ico", page, hrefs["alternate icon"])
		}
	}
}

func TestBuildUserFaviconOverridesDefault(t *testing.T) {
	dir := scaffoldBlog(t)
	userIcon := "<svg xmlns=\"http://www.w3.org/2000/svg\"><!-- mine --></svg>\n"
	writeSiteFile(t, filepath.Join(dir, "static", "favicon.svg"), userIcon)

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	if got := readOutputFile(t, dir, "favicon.svg"); got != userIcon {
		t.Errorf("favicon.svg = %q, want the user file %q", got, userIcon)
	}

	// The default .ico must survive a per-file override of the .svg.
	static, err := theme.ResolveStatic("")
	if err != nil {
		t.Fatalf("ResolveStatic: %v", err)
	}
	wantICO, err := fs.ReadFile(static, "favicon.ico")
	if err != nil {
		t.Fatalf("read embedded favicon.ico: %v", err)
	}
	gotICO, err := os.ReadFile(filepath.Join(dir, "output", "favicon.ico"))
	if err != nil {
		t.Fatalf("read output favicon.ico: %v", err)
	}
	if !bytes.Equal(gotICO, wantICO) {
		t.Errorf("output favicon.ico = % x, want the default fallback", gotICO[:4])
	}
}
