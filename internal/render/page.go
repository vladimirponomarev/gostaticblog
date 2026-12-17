package render

import (
	"html/template"
	"strings"
	"time"

	"github.com/vladimirponomarev/gostaticblog/internal/content"
)

// PageInfo describes the document being rendered as {{.Page}}.
type PageInfo struct {
	Title       string
	Description string
	Slug        string
	Layout      string
	URL         string
	Date        string // human readable, empty when the document has no date
	DateISO     string // YYYY-MM-DD, empty when the document has no date
	IsPost      bool
}

// PostSummary is one entry of the post list rendered by the index template.
type PostSummary struct {
	Title       string
	Description string
	URL         string
	Date        string
	DateISO     string
}

// Context is the value passed to templates. It exposes exactly the fields the
// default theme uses: .Site, .Page, .SEO, .Posts, .Pagination, .Content and
// .Message.
type Context struct {
	Site  SiteInfo
	Page  PageInfo
	SEO   SEO
	Posts []PostSummary
	// Pagination is the navigation of a numbered post-list page. It is nil
	// when the listing fits on one page, so templates can skip it with
	// {{if .Pagination}}.
	Pagination *Pagination
	Content    template.HTML
	// Message is the explanation rendered by the 404 template when the page
	// has no Markdown body of its own.
	Message string
}

// NotFound describes output/404.html: the configured title and message, and the
// optional content/pages/404.md document that overrides them.
type NotFound struct {
	Title   string
	Message string
	Page    *content.Page
}

func (r *Renderer) postSummary(post *content.Post) PostSummary {
	return PostSummary{
		Title:       post.Title,
		Description: post.Description,
		URL:         r.postURL(post.Slug),
		Date:        formatDate(post.Date),
		DateISO:     isoDate(post.Date),
	}
}

func (r *Renderer) pageInfo(title, description, slug, layout string, date time.Time, isPost bool) PageInfo {
	pageURL := r.pageURL(slug)
	if isPost {
		pageURL = r.postURL(slug)
	}
	return PageInfo{
		Title:       title,
		Description: description,
		Slug:        slug,
		Layout:      layout,
		URL:         pageURL,
		Date:        formatDate(date),
		DateISO:     isoDate(date),
		IsPost:      isPost,
	}
}

// pageURL is the site-relative address of a static page, in the site's style:
// "/about.html" or "/about".
func (r *Renderer) pageURL(slug string) string {
	return r.site.BasePath + slug + r.site.suffix()
}

// postURL is the site-relative address of a post, in the site's style:
// "/posts/hello-world.html" or "/posts/hello-world".
func (r *Renderer) postURL(slug string) string {
	return r.site.BasePath + "posts/" + slug + r.site.suffix()
}

const (
	dateFormat = "January 2, 2006"
	isoFormat  = "2006-01-02"
)

func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(dateFormat)
}

func isoDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(isoFormat)
}

func layoutOrDefault(layout, fallback string) string {
	layout = strings.TrimSpace(layout)
	if layout == "" {
		return fallback
	}
	return layout
}
