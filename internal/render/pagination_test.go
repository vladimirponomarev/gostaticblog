package render

import (
	"strings"
	"testing"
	"time"

	"github.com/vladimirponomarev/gostaticblog/internal/content"
	"github.com/vladimirponomarev/gostaticblog/internal/theme"
)

// paginationPosts returns three posts in the order page 1 lists them.
func paginationPosts() []*content.Post {
	return []*content.Post{
		{Title: "Newest", Slug: "newest", Date: time.Date(2024, time.March, 3, 0, 0, 0, 0, time.UTC)},
		{Title: "Middle", Slug: "middle", Date: time.Date(2024, time.February, 2, 0, 0, 0, 0, time.UTC)},
		{Title: "Oldest", Slug: "oldest", Date: time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)},
	}
}

func TestRenderIndexPageNavigation(t *testing.T) {
	renderer := newTestRenderer(t, "https://example.com")

	page := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderIndexPage(w, paginationPosts()[1:], 2, 3)
	})

	for _, want := range []string{
		"<title>Page 2 · Test Blog</title>",
		`<link rel="canonical" href="https://example.com/posts/2.html">`,
		`<meta property="og:url" content="https://example.com/posts/2.html">`,
		`aria-label="Pagination"`,
		`href="/" rel="prev"`,
		`href="/posts/3.html" rel="next"`,
		`<span class="pagination-current" aria-current="page">2</span>`,
		`<a class="pagination-link" href="/">1</a>`,
		`<a class="pagination-link" href="/posts/3.html">3</a>`,
		"Middle",
		"Oldest",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page 2 output missing %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, "Newest") {
		t.Errorf("page 2 lists a post from page 1:\n%s", page)
	}
	if strings.Contains(page, `<a class="pagination-link" href="/posts/2.html">`) {
		t.Errorf("current page 2 is rendered as a link:\n%s", page)
	}
	if strings.Contains(page, "/posts/1.html") {
		t.Errorf("pagination links to /posts/1.html instead of the home page:\n%s", page)
	}
}

func TestRenderIndexPageOneIsHome(t *testing.T) {
	renderer := newTestRenderer(t, "https://example.com")

	page := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderIndexPage(w, paginationPosts()[:2], 1, 3)
	})

	for _, want := range []string{
		"<title>Test Blog</title>",
		`<link rel="canonical" href="https://example.com/">`,
		`<meta property="og:url" content="https://example.com/">`,
		`<span class="pagination-current" aria-current="page">1</span>`,
		`href="/posts/2.html" rel="next"`,
		`<a class="pagination-link" href="/posts/3.html">3</a>`,
		"Newest",
		"Middle",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page 1 output missing %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, `rel="prev"`) {
		t.Errorf("page 1 has a prev link:\n%s", page)
	}
	if strings.Contains(page, "Page 1") {
		t.Errorf("page 1 repeats the home page and must keep the site title:\n%s", page)
	}
	if strings.Contains(page, "Oldest") {
		t.Errorf("page 1 lists a post from another page:\n%s", page)
	}
}

func TestRenderIndexPageExtensionless(t *testing.T) {
	site := NewSiteInfo("Test Blog", "https://example.com/blog").WithExtensionless(true)
	renderer, err := New(theme.DefaultTemplates(), site)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	page := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderIndexPage(w, paginationPosts()[2:], 3, 3)
	})

	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/blog/posts/3">`,
		`<meta property="og:url" content="https://example.com/blog/posts/3">`,
		`href="/blog/posts/2" rel="prev"`,
		`<a class="pagination-link" href="/blog/">1</a>`,
		`href="/blog/posts/oldest"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("extensionless page 3 output missing %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, `rel="next"`) {
		t.Errorf("the last page has a next link:\n%s", page)
	}
	if strings.Contains(page, ".html") {
		t.Errorf("extensionless pagination still mentions .html:\n%s", page)
	}
	if strings.Contains(page, "/posts/1") {
		t.Errorf("extensionless pagination links to /posts/1 instead of the home page:\n%s", page)
	}
}

func TestRenderIndexUnpaginatedHasNoNavigation(t *testing.T) {
	renderer := newTestRenderer(t, "https://example.com")

	page := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderIndex(w, paginationPosts())
	})

	if strings.Contains(page, "pagination") {
		t.Errorf("an unpaginated index rendered pagination navigation:\n%s", page)
	}
	if want := `<link rel="canonical" href="https://example.com/">`; !strings.Contains(page, want) {
		t.Errorf("index output missing %q:\n%s", want, page)
	}
}

func TestRenderIndexPageClampsPageNumbers(t *testing.T) {
	renderer := newTestRenderer(t, "https://example.com")

	last := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderIndexPage(w, paginationPosts()[2:], 9, 3)
	})
	if !strings.Contains(last, "<title>Page 3 · Test Blog</title>") {
		t.Errorf("page number was not clamped to the last page:\n%s", last)
	}

	unpaginated := renderToString(t, func(w *strings.Builder) error {
		return renderer.RenderIndexPage(w, paginationPosts(), 0, 0)
	})
	if strings.Contains(unpaginated, "pagination") {
		t.Errorf("total 0 must render the unpaginated index:\n%s", unpaginated)
	}
}
