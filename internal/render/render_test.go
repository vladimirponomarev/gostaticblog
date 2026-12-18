package render

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/vladimirponomarev/gostaticblog/internal/content"
	"github.com/vladimirponomarev/gostaticblog/internal/theme"
)

func newTestRenderer(t *testing.T, baseURL string) *Renderer {
	t.Helper()

	renderer, err := New(theme.DefaultTemplates(), NewSiteInfo("Test Blog", baseURL))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return renderer
}

func TestRenderPost(t *testing.T) {
	renderer := newTestRenderer(t, "https://example.com/blog")
	post := &content.Post{
		Title:   "Hello & World",
		Slug:    "hello",
		Layout:  content.DefaultPostLayout,
		Date:    time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
		Updated: time.Date(2024, time.February, 20, 0, 0, 0, 0, time.UTC),
		HTML:    "<p>Body <strong>text</strong></p>\n",
	}

	var out strings.Builder
	if err := renderer.RenderPost(&out, post); err != nil {
		t.Fatalf("RenderPost: %v", err)
	}
	page := out.String()

	for _, want := range []string{
		"<title>Hello &amp; World · Test Blog</title>",
		`href="/blog/style.css"`,
		`src="/blog/app.js"`,
		`datetime="2024-01-15"`,
		"January 15, 2024",
		`class="post-updated" datetime="2024-02-20"`,
		"Updated February 20, 2024",
		"<p>Body <strong>text</strong></p>",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("post output missing %q:\n%s", want, page)
		}
	}
}

func TestRenderPostWithoutDate(t *testing.T) {
	renderer := newTestRenderer(t, "")
	post := &content.Post{Title: "Undated", Slug: "undated", HTML: "<p>Text</p>"}

	var out strings.Builder
	if err := renderer.RenderPost(&out, post); err != nil {
		t.Fatalf("RenderPost: %v", err)
	}
	if strings.Contains(out.String(), "<time") {
		t.Errorf("undated post rendered a <time> element:\n%s", out.String())
	}
}

func TestRenderPostWithoutUpdated(t *testing.T) {
	renderer := newTestRenderer(t, "")
	post := &content.Post{
		Title: "Published",
		Slug:  "published",
		Date:  time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
		HTML:  "<p>Text</p>",
	}

	var out strings.Builder
	if err := renderer.RenderPost(&out, post); err != nil {
		t.Fatalf("RenderPost: %v", err)
	}
	page := out.String()
	if !strings.Contains(page, `datetime="2024-01-15"`) {
		t.Errorf("post without updated lost its publication date:\n%s", page)
	}
	if strings.Contains(page, "post-updated") || strings.Contains(page, "Updated ") {
		t.Errorf("post without updated rendered an update date:\n%s", page)
	}
}

func TestRenderPage(t *testing.T) {
	renderer := newTestRenderer(t, "https://example.com")
	page := &content.Page{
		Title: "О проекте",
		Slug:  "about",
		HTML:  "<p>About us</p>\n",
		// Layout is empty on purpose: the renderer must fall back to "page".
	}

	var out strings.Builder
	if err := renderer.RenderPage(&out, page); err != nil {
		t.Fatalf("RenderPage: %v", err)
	}
	rendered := out.String()

	for _, want := range []string{
		"<title>О проекте · Test Blog</title>",
		`<h1 class="page-title">О проекте</h1>`,
		`<div class="page-content">`,
		"<p>About us</p>",
		`href="/style.css"`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("page output missing %q:\n%s", want, rendered)
		}
	}
	if strings.Contains(rendered, "post-content") {
		t.Errorf("page rendered with the post layout:\n%s", rendered)
	}
}

func TestRenderIndex(t *testing.T) {
	renderer := newTestRenderer(t, "https://example.com")
	posts := []*content.Post{
		{
			Title:       "Newest post",
			Slug:        "newest",
			Description: "The newest post.",
			Date:        time.Date(2024, time.February, 2, 0, 0, 0, 0, time.UTC),
			Updated:     time.Date(2024, time.February, 20, 0, 0, 0, 0, time.UTC),
		},
		{
			Title: "Older post",
			Slug:  "older",
			Date:  time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	var out strings.Builder
	if err := renderer.RenderIndex(&out, posts); err != nil {
		t.Fatalf("RenderIndex: %v", err)
	}
	index := out.String()

	for _, want := range []string{
		`<h1 class="index-title">Test Blog</h1>`,
		`href="/posts/newest.html"`,
		`href="/posts/older.html"`,
		"The newest post.",
		"February 2, 2024",
		`datetime="2024-02-20"`,
		"Updated February 20, 2024",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("index output missing %q:\n%s", want, index)
		}
	}

	newest := strings.Index(index, "Newest post")
	older := strings.Index(index, "Older post")
	if newest < 0 || older < 0 || newest > older {
		t.Errorf("posts are not in the given order:\n%s", index)
	}
}

func TestRenderIndexWithoutPosts(t *testing.T) {
	renderer := newTestRenderer(t, "")

	var out strings.Builder
	if err := renderer.RenderIndex(&out, nil); err != nil {
		t.Fatalf("RenderIndex: %v", err)
	}
	if !strings.Contains(out.String(), "No posts yet") {
		t.Errorf("empty index has no placeholder:\n%s", out.String())
	}
}

func TestRenderUnknownLayout(t *testing.T) {
	renderer := newTestRenderer(t, "")

	var out strings.Builder
	err := renderer.Render(&out, "missing", Context{})
	if err == nil {
		t.Fatal("expected an error for an unknown layout")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error = %v, want a helpful message", err)
	}
}

func TestNewRejectsTemplatesWithoutBase(t *testing.T) {
	if _, err := New(theme.DefaultStatic(), SiteInfo{}); err == nil {
		t.Fatal("expected an error when base.html is missing")
	}
}

// newTagRenderer builds a renderer whose templates print the tags of the
// document, so the tests can check what {{.Page.Tags}} and {{.Posts}} carry.
func newTagRenderer(t *testing.T, layout, contentTemplate string) *Renderer {
	t.Helper()

	templates := fstest.MapFS{
		"base.html": {Data: []byte(`{{define "base"}}{{template "content" .}}{{end}}`)},
		layout + ".html": {
			Data: []byte(`{{define "content"}}` + contentTemplate + `{{end}}`),
		},
	}
	renderer, err := New(templates, NewSiteInfo("Test Blog", ""))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return renderer
}

func TestRenderPostExposesTags(t *testing.T) {
	renderer := newTagRenderer(t, PostLayout, `{{range .Page.Tags}}#{{.}} {{end}}`)
	post := &content.Post{Title: "Tagged", Slug: "tagged", Tags: []string{"go", "static site"}}

	var out strings.Builder
	if err := renderer.RenderPost(&out, post); err != nil {
		t.Fatalf("RenderPost: %v", err)
	}
	if got, want := out.String(), "#go #static site "; got != want {
		t.Errorf("post tags = %q, want %q", got, want)
	}
}

func TestRenderIndexExposesTags(t *testing.T) {
	renderer := newTagRenderer(t, IndexLayout, `{{range .Posts}}{{range .Tags}}#{{.}} {{end}}{{end}}`)
	posts := []*content.Post{
		{Title: "Newest", Slug: "newest", Tags: []string{"go"}},
		{Title: "Older", Slug: "older"},
	}

	var out strings.Builder
	if err := renderer.RenderIndex(&out, posts); err != nil {
		t.Fatalf("RenderIndex: %v", err)
	}
	if got, want := out.String(), "#go "; got != want {
		t.Errorf("index tags = %q, want %q", got, want)
	}
}

func TestRenderPageHasNoTags(t *testing.T) {
	renderer := newTagRenderer(t, PageLayout, `{{if .Page.Tags}}has tags{{else}}no tags{{end}}`)
	page := &content.Page{Title: "About", Slug: "about"}

	var out strings.Builder
	if err := renderer.RenderPage(&out, page); err != nil {
		t.Fatalf("RenderPage: %v", err)
	}
	if got, want := out.String(), "no tags"; got != want {
		t.Errorf("page tags = %q, want %q", got, want)
	}
}
