package render

import (
	"fmt"
	"io"
	"strconv"

	"github.com/vladimirponomarev/gostaticblog/internal/content"
	"github.com/vladimirponomarev/gostaticblog/internal/siteurl"
)

// PageLink is one numbered entry of the pagination navigation.
type PageLink struct {
	// Number is the 1-based page number shown in the link.
	Number int
	// URL is the site-relative address of the page, already in the site's
	// address style ("/posts/2.html" or "/posts/2"). Page 1 points at the
	// home page ("/" or the base path) instead of /posts/1.html.
	URL string
	// Current marks the page being rendered: the template shows it as text
	// instead of a link.
	Current bool
}

// Pagination is the navigation rendered on a numbered post-list page as
// {{.Pagination}}. It is nil when the listing is not paginated (one page or
// fewer), so a template can skip the whole <nav> with {{if .Pagination}}.
type Pagination struct {
	// Current is the 1-based number of the page being rendered.
	Current int
	// Total is the number of listing pages.
	Total int
	// PrevURL is the address of the previous (newer) page; empty on page 1.
	PrevURL string
	// NextURL is the address of the next (older) page; empty on the last page.
	NextURL string
	// Pages lists every page in order, for the numbered links.
	Pages []PageLink
}

// RenderIndexPage renders page current of total of the paginated post list.
// Page 1 is the home page: it keeps the site title and the canonical URL of
// the site root, so index.html and its numbered copy posts/1.html are
// byte-identical and both point search engines at "/"; pagination links to
// page 1 also point at the home page. Pages 2..N add a
// "Page N" title, point their canonical and og:url at themselves and carry the
// pagination navigation. total <= 1 renders the unpaginated index, and current
// is clamped to the valid range. Drafts are expected to be filtered out by the
// caller (see content.Published).
func (r *Renderer) RenderIndexPage(w io.Writer, posts []*content.Post, current, total int) error {
	current, total = normalizePage(current, total)

	summaries := make([]PostSummary, 0, len(posts))
	for _, post := range posts {
		summaries = append(summaries, r.postSummary(post))
	}

	ctx := Context{
		Site:       r.site,
		Posts:      summaries,
		Pagination: r.pagination(current, total),
	}
	if current <= 1 {
		ctx.SEO = r.seoFor(TypeWebsite, r.site.Title, "", "", "", r.site.canonical(siteurl.Index, ""))
	} else {
		title := fmt.Sprintf("Page %d", current)
		ctx.Page = PageInfo{
			Title:  title,
			Slug:   "posts/" + strconv.Itoa(current),
			Layout: IndexLayout,
			URL:    r.listPageURL(current),
		}
		ctx.SEO = r.seoFor(TypeWebsite, title, "", "", "", r.listPageCanonical(current))
	}
	return r.Render(w, IndexLayout, ctx)
}

// pagination builds the navigation of page current out of total. It returns
// nil for a listing that fits on one page, which is how the template knows to
// omit the <nav> altogether.
func (r *Renderer) pagination(current, total int) *Pagination {
	if total <= 1 {
		return nil
	}

	p := &Pagination{
		Current: current,
		Total:   total,
		Pages:   make([]PageLink, 0, total),
	}
	for number := 1; number <= total; number++ {
		p.Pages = append(p.Pages, PageLink{
			Number:  number,
			URL:     r.listPageURL(number),
			Current: number == current,
		})
	}
	if current > 1 {
		p.PrevURL = r.listPageURL(current - 1)
	}
	if current < total {
		p.NextURL = r.listPageURL(current + 1)
	}
	return p
}

// listPageURL is the site-relative address of numbered post-list page number,
// in the site's address style: "/posts/2.html" or "/posts/2". Page 1 is the
// home page, so its links point at the site root (or the base path) instead of
// /posts/1.html.
func (r *Renderer) listPageURL(number int) string {
	if number <= 1 {
		return r.site.BasePath
	}
	return r.site.BasePath + "posts/" + strconv.Itoa(number) + r.site.suffix()
}

// listPageCanonical is the absolute canonical URL of numbered list page
// number. Pages 2..N are canonical to themselves, exactly like a post at
// /posts/<slug>; page 1 repeats the home page, whose canonical is the site
// root, so the numbered copy points there instead of competing with it.
func (r *Renderer) listPageCanonical(number int) string {
	if number <= 1 {
		return r.site.canonical(siteurl.Index, "")
	}
	return r.site.canonical(siteurl.Post, strconv.Itoa(number))
}

// normalizePage keeps the page numbers inside the valid range, so a template
// never renders an empty page by accident.
func normalizePage(current, total int) (int, int) {
	if total < 1 {
		total = 1
	}
	if current < 1 {
		current = 1
	}
	if current > total {
		current = total
	}
	return current, total
}
