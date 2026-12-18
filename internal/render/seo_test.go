package render

import (
	"strings"
	"testing"
	"time"

	"github.com/vladimirponomarev/gostaticblog/internal/content"
	"github.com/vladimirponomarev/gostaticblog/internal/theme"
)

// newSEORenderer builds a renderer with a feed and the given SEO defaults.
func newSEORenderer(t *testing.T, baseURL string, seo SEOInfo) *Renderer {
	t.Helper()

	site := NewSiteInfo("Test Blog", baseURL).
		WithFeed("https://example.com/feed.xml").
		WithSEO(seo)
	renderer, err := New(theme.DefaultTemplates(), site)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return renderer
}

// renderToString runs one render function and returns the document.
func renderToString(t *testing.T, render func(*strings.Builder) error) string {
	t.Helper()

	var out strings.Builder
	if err := render(&out); err != nil {
		t.Fatalf("render: %v", err)
	}
	return out.String()
}

func TestAbsoluteURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		ref     string
		want    string
	}{
		{name: "empty ref", baseURL: "https://example.com", ref: "", want: ""},
		{name: "relative", baseURL: "https://example.com", ref: "og.png", want: "https://example.com/og.png"},
		{name: "relative in subpath", baseURL: "https://example.com/blog", ref: "og.png", want: "https://example.com/blog/og.png"},
		{name: "relative in subpath with slash", baseURL: "https://example.com/blog/", ref: "covers/x.png", want: "https://example.com/blog/covers/x.png"},
		{name: "site absolute", baseURL: "https://example.com/blog", ref: "/og.png", want: "https://example.com/og.png"},
		{name: "full url", baseURL: "https://example.com/blog", ref: "https://cdn.example.com/x.png", want: "https://cdn.example.com/x.png"},
		{name: "no base url", baseURL: "", ref: "og.png", want: "og.png"},
		{name: "whitespace", baseURL: " https://example.com ", ref: " og.png ", want: "https://example.com/og.png"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AbsoluteURL(tt.baseURL, tt.ref); got != tt.want {
				t.Errorf("AbsoluteURL(%q, %q) = %q, want %q", tt.baseURL, tt.ref, got, tt.want)
			}
		})
	}
}

func TestSiteURL(t *testing.T) {
	tests := map[string]string{
		"":                         "/",
		"https://example.com":      "https://example.com/",
		"https://example.com/":     "https://example.com/",
		"https://example.com///":   "https://example.com/",
		"https://example.com/blog": "https://example.com/blog/",
	}
	for baseURL, want := range tests {
		if got := SiteURL(baseURL); got != want {
			t.Errorf("SiteURL(%q) = %q, want %q", baseURL, got, want)
		}
	}
}

func TestWithSEO(t *testing.T) {
	site := NewSiteInfo("Blog", "https://example.com/blog").WithSEO(SEOInfo{
		Description:    "  A blog.  ",
		Image:          "og.png",
		Locale:         " ru_RU ",
		TwitterSite:    "site",
		TwitterCreator: "@author",
	})

	if site.SEO.Description != "A blog." || site.SEO.Locale != "ru_RU" {
		t.Errorf("SEO defaults were not trimmed: %+v", site.SEO)
	}
	if site.SEO.Image != "https://example.com/blog/og.png" {
		t.Errorf("Image = %q, want an absolute URL", site.SEO.Image)
	}
	if site.SEO.TwitterSite != "@site" || site.SEO.TwitterCreator != "@author" {
		t.Errorf("handles = %q / %q, want both with @", site.SEO.TwitterSite, site.SEO.TwitterCreator)
	}
	if site.Title != "Blog" || site.BasePath != "/blog/" {
		t.Errorf("WithSEO changed unrelated fields: %+v", site)
	}
}

// TestRenderExtensionlessAddresses checks that urls.extensionless renames a page
// everywhere it appears: the canonical link, og:url and the links the index
// lists. The server then serves one address per page and redirects ".html" to
// it instead of the other way round.
func TestRenderExtensionlessAddresses(t *testing.T) {
	site := NewSiteInfo("Test Blog", "https://example.com/blog").WithExtensionless(true)
	renderer, err := New(theme.DefaultTemplates(), site)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	post := &content.Post{
		Title: "Hello, World",
		Slug:  "hello-world",
		Date:  time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
		HTML:  "<p>Body</p>\n",
	}

	postPage := renderToString(t, func(w *strings.Builder) error { return renderer.RenderPost(w, post) })
	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/blog/posts/hello-world">`,
		`<meta property="og:url" content="https://example.com/blog/posts/hello-world">`,
	} {
		if !strings.Contains(postPage, want) {
			t.Errorf("post output missing %q:\n%s", want, postPage)
		}
	}
	if strings.Contains(postPage, ".html") {
		t.Errorf("post output still mentions an .html address:\n%s", postPage)
	}

	page := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderPage(w, &content.Page{Title: "About", Slug: "about"})
	})
	if want := `<link rel="canonical" href="https://example.com/blog/about">`; !strings.Contains(page, want) {
		t.Errorf("page output missing %q:\n%s", want, page)
	}

	index := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderIndex(w, []*content.Post{post})
	})
	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/blog/">`,
		`href="/blog/posts/hello-world"`, // the link the index lists
	} {
		if !strings.Contains(index, want) {
			t.Errorf("index output missing %q:\n%s", want, index)
		}
	}
	if strings.Contains(index, "hello-world.html") {
		t.Errorf("index still links to the .html address:\n%s", index)
	}
}

func TestRenderPostOpenGraph(t *testing.T) {
	renderer := newSEORenderer(t, "https://example.com/blog", SEOInfo{
		Description:    "Site description.",
		Image:          "og-default.png",
		Locale:         "en_US",
		TwitterSite:    "@site",
		TwitterCreator: "@sitecreator",
	})
	post := &content.Post{
		Title:       "Hello & <World>",
		Slug:        "hello",
		Description: "Post description.",
		Image:       "covers/hello.png",
		Author:      "Jane Doe",
		Twitter:     "janedoe",
		Tags:        []string{"go", "ssg"},
		Date:        time.Date(2024, time.January, 15, 10, 30, 0, 0, time.UTC),
		Updated:     time.Date(2024, time.February, 20, 12, 0, 0, 0, time.UTC),
		Layout:      content.DefaultPostLayout,
		HTML:        "<p>Body</p>\n",
	}

	page := renderToString(t, func(w *strings.Builder) error { return renderer.RenderPost(w, post) })

	for _, want := range []string{
		`<meta property="og:type" content="article">`,
		`<meta property="og:title" content="Hello &amp; &lt;World&gt;">`,
		`<meta property="og:url" content="https://example.com/blog/posts/hello.html">`,
		`<meta property="og:site_name" content="Test Blog">`,
		`<meta property="og:description" content="Post description.">`,
		`<meta property="og:image" content="https://example.com/blog/covers/hello.png">`,
		`<meta property="og:locale" content="en_US">`,
		`<meta property="article:published_time" content="2024-01-15T10:30:00Z">`,
		`<meta property="article:modified_time" content="2024-02-20T12:00:00Z">`,
		`<meta property="article:author" content="Jane Doe">`,
		`<meta property="article:tag" content="go">`,
		`<meta property="article:tag" content="ssg">`,
		`<meta name="description" content="Post description.">`,
		`<link rel="canonical" href="https://example.com/blog/posts/hello.html">`,
		`<meta name="twitter:card" content="summary_large_image">`,
		`<meta name="twitter:title" content="Hello &amp; &lt;World&gt;">`,
		`<meta name="twitter:description" content="Post description.">`,
		`<meta name="twitter:image" content="https://example.com/blog/covers/hello.png">`,
		`<meta name="twitter:site" content="@site">`,
		`<meta name="twitter:creator" content="@janedoe">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("post output missing %q:\n%s", want, page)
		}
	}
	if got := strings.Count(page, `property="article:tag"`); got != 2 {
		t.Errorf("article:tag appears %d times, want one per tag (2)", got)
	}
}

func TestRenderPostModifiedTimeFallsBackToPublished(t *testing.T) {
	renderer := newSEORenderer(t, "https://example.com", SEOInfo{})
	post := &content.Post{
		Title: "Hello",
		Slug:  "hello",
		Date:  time.Date(2024, time.January, 15, 10, 30, 0, 0, time.UTC),
		HTML:  "<p>Body</p>\n",
	}

	page := renderToString(t, func(w *strings.Builder) error { return renderer.RenderPost(w, post) })

	want := `<meta property="article:modified_time" content="2024-01-15T10:30:00Z">`
	if !strings.Contains(page, want) {
		t.Errorf("post output missing %q:\n%s", want, page)
	}
}

func TestRenderPostSEOFallsBackToSiteDefaults(t *testing.T) {
	renderer := newSEORenderer(t, "https://example.com", SEOInfo{
		Description:    "Site description.",
		Image:          "og.png",
		TwitterCreator: "@sitecreator",
	})
	post := &content.Post{Title: "Hello", Slug: "hello", HTML: "<p>Body</p>\n"}

	page := renderToString(t, func(w *strings.Builder) error { return renderer.RenderPost(w, post) })

	for _, want := range []string{
		`<meta property="og:description" content="Site description.">`,
		`<meta name="twitter:description" content="Site description.">`,
		`<meta property="og:image" content="https://example.com/og.png">`,
		`<meta name="twitter:card" content="summary_large_image">`,
		`<meta name="twitter:creator" content="@sitecreator">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("post output missing %q:\n%s", want, page)
		}
	}
	// An undated post has no article:published_time or modified_time, and
	// without tags there is no article:tag.
	for _, unwanted := range []string{"article:published_time", "article:modified_time", "article:tag", "article:author"} {
		if strings.Contains(page, unwanted) {
			t.Errorf("post output contains %q:\n%s", unwanted, page)
		}
	}
}

func TestRenderWithoutAnySEO(t *testing.T) {
	renderer := newSEORenderer(t, "https://example.com", SEOInfo{})
	post := &content.Post{Title: "Hello", Slug: "hello", HTML: "<p>Body</p>\n"}

	page := renderToString(t, func(w *strings.Builder) error { return renderer.RenderPost(w, post) })

	for _, unwanted := range []string{
		`name="description"`,
		"og:description",
		"twitter:description",
		"og:image",
		"twitter:image",
		"og:locale",
		"twitter:site",
		"twitter:creator",
	} {
		if strings.Contains(page, unwanted) {
			t.Errorf("post output contains an empty %q tag:\n%s", unwanted, page)
		}
	}
	if !strings.Contains(page, `<meta name="twitter:card" content="summary">`) {
		t.Errorf("twitter:card is not summary without an image:\n%s", page)
	}
}

func TestRenderPageOpenGraph(t *testing.T) {
	renderer := newSEORenderer(t, "https://example.com/blog", SEOInfo{Description: "Site description."})
	page := &content.Page{Title: "About", Slug: "about", HTML: "<p>About us</p>\n"}

	about := renderToString(t, func(w *strings.Builder) error { return renderer.RenderPage(w, page) })

	for _, want := range []string{
		`<meta property="og:type" content="website">`,
		`<meta property="og:title" content="About">`,
		`<meta property="og:url" content="https://example.com/blog/about.html">`,
		`<meta property="og:description" content="Site description.">`,
		`<link rel="canonical" href="https://example.com/blog/about.html">`,
	} {
		if !strings.Contains(about, want) {
			t.Errorf("page output missing %q:\n%s", want, about)
		}
	}
	for _, unwanted := range []string{"article:published_time", "article:modified_time", "article:author", "article:tag"} {
		if strings.Contains(about, unwanted) {
			t.Errorf("page output contains %q:\n%s", unwanted, about)
		}
	}
}

func TestRenderIndexOpenGraph(t *testing.T) {
	renderer := newSEORenderer(t, "https://example.com/blog", SEOInfo{Description: "Site description."})

	index := renderToString(t, func(w *strings.Builder) error { return renderer.RenderIndex(w, nil) })

	for _, want := range []string{
		`<meta property="og:type" content="website">`,
		`<meta property="og:title" content="Test Blog">`,
		`<meta property="og:url" content="https://example.com/blog/">`,
		`<meta property="og:site_name" content="Test Blog">`,
		`<meta property="og:description" content="Site description.">`,
		`<link rel="canonical" href="https://example.com/blog/">`,
	} {
		if !strings.Contains(index, want) {
			t.Errorf("index output missing %q:\n%s", want, index)
		}
	}
}

func TestRenderNotFound(t *testing.T) {
	renderer := newSEORenderer(t, "https://example.com/blog", SEOInfo{})

	page := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderNotFound(w, NotFound{Title: "404 — Page Not Found", Message: "Nothing here."})
	})

	for _, want := range []string{
		`<meta name="robots" content="noindex">`,
		`<meta property="og:type" content="website">`,
		`<meta property="og:title" content="404 — Page Not Found">`,
		`<meta property="og:url" content="https://example.com/blog/404.html">`,
		`<meta name="twitter:card" content="summary">`,
		`<h1 class="page-title">404 — Page Not Found</h1>`,
		"<p>Nothing here.</p>",
		`href="/blog/"`,
		"← Back to home",
		"application/atom+xml",
		`href="/blog/favicon.svg"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("404 output missing %q:\n%s", want, page)
		}
	}
	// A noindex page carries no canonical link: it must not claim to be the
	// canonical address of anything.
	if strings.Contains(page, `rel="canonical"`) {
		t.Errorf("404 output contains a canonical link:\n%s", page)
	}
	if strings.Contains(page, "article:") {
		t.Errorf("404 output contains article metadata:\n%s", page)
	}
}

func TestRenderNotFoundUsesContentPage(t *testing.T) {
	renderer := newSEORenderer(t, "https://example.com", SEOInfo{Image: "og.png"})
	page := &content.Page{
		Title:       "Lost?",
		Slug:        "404",
		Description: "Custom description.",
		Image:       "custom.png",
		Layout:      NotFoundLayout,
		HTML:        "<p>Custom body.</p>\n",
	}

	out := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderNotFound(w, NotFound{Title: "Configured", Message: "Configured message.", Page: page})
	})

	for _, want := range []string{
		`<meta property="og:title" content="Lost?">`,
		`<meta property="og:description" content="Custom description.">`,
		`<meta property="og:image" content="https://example.com/custom.png">`,
		`<meta name="robots" content="noindex">`,
		"<p>Custom body.</p>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("404 output missing %q:\n%s", want, out)
		}
	}
	for _, unwanted := range []string{"Configured message.", `<h1 class="page-title">Configured</h1>`} {
		if strings.Contains(out, unwanted) {
			t.Errorf("404 output still contains %q:\n%s", unwanted, out)
		}
	}
	if strings.Contains(out, `rel="canonical"`) {
		t.Errorf("404 output contains a canonical link even though it is noindex:\n%s", out)
	}
}

// TestRenderCanonicalEscapesAmpersand makes sure a baseURL with "&" in its path
// cannot break the document: html/template escapes the href, so the attribute
// stays valid and the parser reads the original URL back.
func TestRenderCanonicalEscapesAmpersand(t *testing.T) {
	renderer := newSEORenderer(t, "https://example.com/a&b", SEOInfo{})
	page := &content.Page{Title: "About", Slug: "about", HTML: "<p>About us</p>\n"}

	out := renderToString(t, func(w *strings.Builder) error { return renderer.RenderPage(w, page) })

	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/a&amp;b/about.html">`,
		`<meta property="og:url" content="https://example.com/a&amp;b/about.html">`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("page output missing %q:\n%s", want, out)
		}
	}
}

func TestRenderNotFoundPageUsesItsLayout(t *testing.T) {
	renderer := newSEORenderer(t, "https://example.com", SEOInfo{})
	page := &content.Page{Title: "Lost?", Slug: "404", Layout: PageLayout, HTML: "<p>Custom body.</p>\n"}

	out := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderNotFound(w, NotFound{Title: "Configured", Message: "Configured message.", Page: page})
	})

	if !strings.Contains(out, `<div class="page-content">`) {
		t.Errorf("404 page did not use the page layout:\n%s", out)
	}
	if strings.Contains(out, "← Back to home") {
		t.Errorf("the page layout should not render the 404 back link:\n%s", out)
	}
}
