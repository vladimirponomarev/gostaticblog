package sitemap

import (
	"encoding/xml"
	"strings"
	"testing"
)

// parsedSitemap is an independent view of the document: encoding/xml has to
// accept it before the tests look at the entries.
type parsedSitemap struct {
	XMLName xml.Name `xml:"urlset"`
	XMLNS   string   `xml:"xmlns,attr"`
	URLs    []struct {
		Loc string `xml:"loc"`
	} `xml:"url"`
}

func parseSitemap(t *testing.T, data []byte) parsedSitemap {
	t.Helper()

	var doc parsedSitemap
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("sitemap is not well-formed XML: %v\n%s", err, data)
	}
	return doc
}

func TestRender(t *testing.T) {
	data, err := Render([]string{
		"https://example.com/",
		"",
		"https://example.com/posts/hello-world.html",
		"https://example.com/about.html",
	})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}

	doc := parseSitemap(t, data)
	if doc.XMLNS != Namespace {
		t.Errorf("xmlns = %q, want %q", doc.XMLNS, Namespace)
	}

	want := []string{
		"https://example.com/",
		"https://example.com/posts/hello-world.html",
		"https://example.com/about.html",
	}
	if len(doc.URLs) != len(want) {
		t.Fatalf("got %d <url> entries, want %d:\n%s", len(doc.URLs), len(want), data)
	}
	for i, loc := range want {
		if doc.URLs[i].Loc != loc {
			t.Errorf("url[%d] = %q, want %q", i, doc.URLs[i].Loc, loc)
		}
	}
}

func TestRenderEscapesLoc(t *testing.T) {
	data, err := Render([]string{"https://example.com/a&b/about.html"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}

	// The raw document must escape the ampersand; parsers read the original
	// URL back.
	if !strings.Contains(string(data), "https://example.com/a&amp;b/about.html") {
		t.Errorf("sitemap does not escape <loc>:\n%s", data)
	}
	if got := parseSitemap(t, data).URLs[0].Loc; got != "https://example.com/a&b/about.html" {
		t.Errorf("parsed loc = %q", got)
	}
}

func TestRenderIsDeterministic(t *testing.T) {
	urls := []string{"https://example.com/", "https://example.com/about.html"}

	first, err := Render(urls)
	if err != nil {
		t.Fatalf("first Render: %v", err)
	}
	second, err := Render(urls)
	if err != nil {
		t.Fatalf("second Render: %v", err)
	}
	if string(first) != string(second) {
		t.Errorf("two renders of the same URLs differ:\n%s\n---\n%s", first, second)
	}
}
