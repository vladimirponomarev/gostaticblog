// Package render turns parsed content into HTML using the theme templates.
package render

import (
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/vladimirponomarev/gostaticblog/internal/content"
	"github.com/vladimirponomarev/gostaticblog/internal/siteurl"
)

// Default template names. A document can pick another template through the
// "layout" front matter key.
const (
	IndexLayout    = "index"
	PostLayout     = "post"
	PageLayout     = "page"
	NotFoundLayout = "404"
)

// Renderer holds one parsed template set per layout, each combining base.html
// with the page template that defines the "content" block.
type Renderer struct {
	site    SiteInfo
	layouts map[string]*template.Template
}

// New parses the templates in fsys. base.html must define the "base"
// template; every other *.html file provides a layout named after the file and
// may define the "content" block.
func New(fsys fs.FS, site SiteInfo) (*Renderer, error) {
	baseSrc, err := fs.ReadFile(fsys, "base.html")
	if err != nil {
		return nil, fmt.Errorf("theme: read base.html: %w", err)
	}

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("theme: list templates: %w", err)
	}

	r := &Renderer{site: site, layouts: make(map[string]*template.Template, len(entries))}
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == "base.html" || !strings.HasSuffix(entry.Name(), ".html") {
			continue
		}

		src, err := fs.ReadFile(fsys, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("theme: read template %s: %w", entry.Name(), err)
		}

		name := strings.TrimSuffix(entry.Name(), ".html")
		tmpl := template.New(name)
		if _, err := tmpl.Parse(string(baseSrc)); err != nil {
			return nil, fmt.Errorf("theme: parse base.html: %w", err)
		}
		if _, err := tmpl.Parse(string(src)); err != nil {
			return nil, fmt.Errorf("theme: parse template %s: %w", entry.Name(), err)
		}
		r.layouts[name] = tmpl
	}

	if len(r.layouts) == 0 {
		return nil, errors.New("theme: no page templates found")
	}
	return r, nil
}

// Layouts returns the available layout names in alphabetical order.
func (r *Renderer) Layouts() []string {
	// maps.Keys is an iterator and slices.Sorted collects and sorts it, so the
	// layout list stays deterministic without a hand-written loop.
	return slices.Sorted(maps.Keys(r.layouts))
}

// Render executes the "base" template of the given layout.
func (r *Renderer) Render(w io.Writer, layout string, ctx Context) error {
	tmpl, ok := r.layouts[layout]
	if !ok {
		return fmt.Errorf("theme: layout %q not found (available: %s)", layout, strings.Join(r.Layouts(), ", "))
	}
	if tmpl.Lookup("base") == nil {
		return errors.New(`theme: base.html must define template "base"`)
	}
	if err := tmpl.ExecuteTemplate(w, "base", ctx); err != nil {
		return fmt.Errorf("theme: render layout %q: %w", layout, err)
	}
	return nil
}

// RenderIndex renders the whole post list on the home page. It is the
// unpaginated form of RenderIndexPage; drafts are expected to be filtered out
// by the caller (see content.Published).
func (r *Renderer) RenderIndex(w io.Writer, posts []*content.Post) error {
	return r.RenderIndexPage(w, posts, 1, 1)
}

// RenderPost renders a single post with its "post" layout (unless the front
// matter selected another one). The page is described as an Open Graph
// "article" with its publication and modification times, author and tags.
func (r *Renderer) RenderPost(w io.Writer, post *content.Post) error {
	layout := layoutOrDefault(post.Layout, PostLayout)
	seo := r.seoFor(TypeArticle, post.Title, post.Description, post.Image, post.Twitter,
		r.site.canonical(siteurl.Post, post.Slug))
	if !post.Date.IsZero() {
		seo.PublishedTime = post.Date.Format(time.RFC3339)
	}
	if modified := post.UpdatedAt(); !modified.IsZero() {
		seo.ModifiedTime = modified.Format(time.RFC3339)
	}
	seo.Author = strings.TrimSpace(post.Author)
	seo.Tags = post.Tags

	return r.Render(w, layout, Context{
		Site:    r.site,
		Page:    r.pageInfo(post.Title, post.Description, post.Slug, layout, post.Date, post.Updated, true, post.Tags),
		SEO:     seo,
		Content: template.HTML(post.HTML),
	})
}

// RenderPage renders a static page with its "page" layout (unless the front
// matter selected another one).
func (r *Renderer) RenderPage(w io.Writer, page *content.Page) error {
	layout := layoutOrDefault(page.Layout, PageLayout)
	return r.Render(w, layout, Context{
		Site: r.site,
		Page: r.pageInfo(page.Title, page.Description, page.Slug, layout, time.Time{}, time.Time{}, false, nil),
		SEO: r.seoFor(TypeWebsite, page.Title, page.Description, page.Image, page.Twitter,
			r.site.canonical(siteurl.Page, page.Slug)),
		Content: template.HTML(page.HTML),
	})
}

// RenderNotFound renders output/404.html. The page uses the same base template
// as every other page, so it gets the favicon, the feed autodiscovery link and
// the Open Graph tags, plus <meta name="robots" content="noindex">. No
// canonical link is emitted: a noindex page must not claim a canonical URL.
//
// When a content/pages/404.md exists, its title, description, image and HTML
// body replace the configured title and message; its layout selects the
// template. Without it the "404" template renders the configured message.
func (r *Renderer) RenderNotFound(w io.Writer, nf NotFound) error {
	layout := NotFoundLayout
	title := strings.TrimSpace(nf.Title)
	description, image, twitter := "", "", ""
	var content template.HTML

	if page := nf.Page; page != nil {
		layout = layoutOrDefault(page.Layout, NotFoundLayout)
		if pageTitle := strings.TrimSpace(page.Title); pageTitle != "" {
			title = pageTitle
		}
		description, image, twitter = page.Description, page.Image, page.Twitter
		content = template.HTML(page.HTML)
	}
	if title == "" {
		title = r.site.Title
	}

	// 404.html keeps its file name in both address styles: it is the file the
	// server falls back to, and the page is noindex, so the URL never ends up in
	// a canonical link (which is skipped) or in og:url of an indexable page.
	seo := r.seoFor(TypeWebsite, title, description, image, twitter,
		siteurl.Canonical(r.site.BaseURL, siteurl.Page, "404"))
	seo.NoIndex = true

	message := ""
	if content == "" {
		message = strings.TrimSpace(nf.Message)
	}

	return r.Render(w, layout, Context{
		Site: r.site,
		Page: PageInfo{
			Title:       title,
			Description: description,
			Slug:        "404",
			Layout:      layout,
			URL:         r.site.BasePath + "404.html",
		},
		SEO:     seo,
		Content: content,
		Message: message,
	})
}
