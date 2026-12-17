// Package build turns a content repository into a static site: it loads the
// Markdown and YAML sources, renders them with the theme and writes the output
// directory. The command in cmd/gostaticblog is a thin CLI on top of it.
package build

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/vladimirponomarev/gostaticblog/internal/assets"
	"github.com/vladimirponomarev/gostaticblog/internal/config"
	"github.com/vladimirponomarev/gostaticblog/internal/content"
	"github.com/vladimirponomarev/gostaticblog/internal/feed"
	"github.com/vladimirponomarev/gostaticblog/internal/precompress"
	"github.com/vladimirponomarev/gostaticblog/internal/render"
	"github.com/vladimirponomarev/gostaticblog/internal/robots"
	"github.com/vladimirponomarev/gostaticblog/internal/sitemap"
	"github.com/vladimirponomarev/gostaticblog/internal/siteurl"
	"github.com/vladimirponomarev/gostaticblog/internal/theme"
)

// Options control the compression steps applied after rendering.
type Options struct {
	// Minify minifies HTML, CSS and JavaScript.
	Minify bool
	// Precompress lists the algorithms used to write .gz/.br next to every
	// text file. An empty slice disables pre-compression.
	Precompress []precompress.Algo
}

// DefaultOptions enables every compression step.
func DefaultOptions() Options {
	return Options{Minify: true, Precompress: precompress.Algorithms()}
}

// Result reports what a build wrote.
type Result struct {
	Posts  int
	Pages  int
	Assets int
	// Pagination is the number of numbered post-list pages written to
	// posts/1.html ... posts/<N>.html. Zero when the listing is not paginated.
	Pagination int
	// Files holds the size of every written file sorted by path. It feeds the
	// "gostaticblog build --report" table.
	Files []assets.File
}

// Site generates the whole site described by cfg:
//
//	output/index.html               post list (drafts excluded), page 1
//	output/posts/1.html ...         numbered post-list pages, only when the
//	output/posts/<N>.html           posts do not fit on one page
//	output/posts/<slug>.html        every published post
//	output/<slug>.html              every page
//	output/404.html                 not-found page (unless notFound.enabled is false)
//	output/sitemap.xml              every indexable page, as canonical URLs
//	output/robots.txt               crawl rules plus the Sitemap: line
//	output/feed.xml                 Atom 1.0 feed (unless feed.enabled is false)
//	output/style.css, app.js, ...   the merged static files, text ones minified
//	output/<text file>.gz/.br       pre-compressed copies (only when smaller)
func Site(cfg *config.Config, opts Options) (Result, error) {
	var result Result

	if err := PrepareOutput(cfg.OutputDir, cfg.ContentDir, cfg.TemplatesDir, cfg.StaticDir); err != nil {
		return result, err
	}

	site, err := content.LoadSite(cfg.ContentDir)
	if err != nil {
		return result, err
	}
	templates, err := theme.ResolveTemplates(cfg.TemplatesDir)
	if err != nil {
		return result, err
	}
	staticFiles, err := theme.ResolveStatic(cfg.StaticDir)
	if err != nil {
		return result, err
	}

	siteInfo := render.NewSiteInfo(cfg.SiteTitle, cfg.BaseURL)
	siteInfo = siteInfo.WithExtensionless(cfg.URLs.Extensionless)
	if cfg.Feed.IsEnabled() {
		siteInfo = siteInfo.WithFeed(feed.FeedURL(cfg.BaseURL, cfg.Feed.OutputPath()))
	}
	siteInfo = siteInfo.WithSEO(render.SEOInfo{
		Description:    cfg.SEO.Description,
		Image:          cfg.SEO.Image,
		Locale:         cfg.SEO.Locale,
		TwitterSite:    cfg.SEO.Twitter.Site,
		TwitterCreator: cfg.SEO.Twitter.Creator,
	})
	renderer, err := render.New(templates, siteInfo)
	if err != nil {
		return result, err
	}

	// Static files are written first so that generated pages always win if a
	// user happens to ship a file with the same name.
	staticStats, err := assets.Copy(cfg.OutputDir, staticFiles, assets.Options{Minify: opts.Minify})
	if err != nil {
		return result, err
	}
	result.Assets = len(staticStats)
	result.Files = append(result.Files, staticStats...)

	posts := content.Published(site.Posts)
	plan := newPaginationPlan(cfg.Pagination.Size(), len(posts))
	if err := plan.collision(posts); err != nil {
		return result, err
	}
	written := make(map[string]struct{}, len(posts)+len(site.Pages)+plan.total+2)
	writePage := func(name string, renderPage func(io.Writer) error) error {
		if _, ok := written[name]; ok {
			return fmt.Errorf("duplicate output page %q", name)
		}
		written[name] = struct{}{}

		var buf bytes.Buffer
		if err := renderPage(&buf); err != nil {
			return err
		}

		page := buf.Bytes()
		if opts.Minify {
			page, err = assets.MinifyHTML(page)
			if err != nil {
				return fmt.Errorf("minify page %s: %w", name, err)
			}
		}

		target := filepath.Join(cfg.OutputDir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("create directory for %s: %w", target, err)
		}
		if err := os.WriteFile(target, page, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}

		result.Files = append(result.Files, assets.File{
			Path:     name,
			Original: int64(buf.Len()),
			Minified: int64(len(page)),
		})
		return nil
	}

	// renderList renders page number of the post listing. Without pagination
	// index.html is the whole list; once the posts do not fit on one page,
	// index.html and posts/1.html both carry page 1 and the navigation links
	// to the numbered pages.
	renderList := func(w io.Writer, number int) error {
		if !plan.paginated() {
			return renderer.RenderIndex(w, posts)
		}
		return renderer.RenderIndexPage(w, plan.page(posts, number), number, plan.total)
	}

	if err := writePage("index.html", func(w io.Writer) error {
		return renderList(w, 1)
	}); err != nil {
		return result, err
	}

	for _, post := range posts {
		if err := writePage("posts/"+post.Slug+".html", func(w io.Writer) error {
			return renderer.RenderPost(w, post)
		}); err != nil {
			return result, err
		}
		result.Posts++
	}

	// Numbered listing pages live next to the posts as posts/1.html ...
	// posts/<N>.html; plan.collision guaranteed no post uses those names.
	for number := 1; number <= plan.total; number++ {
		listPage := plan.page(posts, number)
		if err := writePage("posts/"+strconv.Itoa(number)+".html", func(w io.Writer) error {
			return renderer.RenderIndexPage(w, listPage, number, plan.total)
		}); err != nil {
			return result, err
		}
		result.Pagination++
	}

	for _, page := range site.Pages {
		// content/pages/404.md is rendered as output/404.html below, never as
		// an ordinary page: it is the not-found page, not content.
		if page.Slug == notFoundSlug {
			continue
		}
		if err := writePage(page.Slug+".html", func(w io.Writer) error {
			return renderer.RenderPage(w, page)
		}); err != nil {
			return result, err
		}
		result.Pages++
	}

	if cfg.NotFound.IsEnabled() {
		notFound := render.NotFound{
			Title:   cfg.NotFound.TitleText(),
			Message: cfg.NotFound.MessageText(),
			Page:    notFoundPage(site),
		}
		if err := writePage(notFoundSlug+".html", func(w io.Writer) error {
			return renderer.RenderNotFound(w, notFound)
		}); err != nil {
			return result, err
		}
	}

	// sitemap.xml and robots.txt describe the same canonical URLs the pages
	// and the feed use. The 404 page is noindex and stays out of both.
	sitemapURL, err := writeSitemap(cfg, site, posts, plan, &result)
	if err != nil {
		return result, err
	}
	if err := writeRobots(cfg, staticFiles, sitemapURL, &result); err != nil {
		return result, err
	}

	if cfg.Feed.IsEnabled() {
		// One timestamp for the whole build: it is only used for posts
		// without a date and for an empty feed, so dated content stays
		// byte-identical between builds.
		if err := writeFeed(cfg, posts, time.Now(), &result); err != nil {
			return result, err
		}
	}

	if len(opts.Precompress) > 0 {
		sizes, err := precompress.Dir(cfg.OutputDir, opts.Precompress)
		if err != nil {
			return result, err
		}
		for i := range result.Files {
			if pre, ok := sizes[result.Files[i].Path]; ok {
				result.Files[i].Gzip = pre.Gzip
				result.Files[i].Brotli = pre.Brotli
			}
		}
	}

	slices.SortFunc(result.Files, func(a, b assets.File) int { return cmp.Compare(a.Path, b.Path) })
	return result, nil
}

// notFoundSlug is the reserved slug of output/404.html. A content/pages/404.md
// file with this slug customises the page instead of becoming a normal page.
const notFoundSlug = "404"

// notFoundPage returns content/pages/404.md when the repository provides one.
func notFoundPage(site *content.Site) *content.Page {
	for _, page := range site.Pages {
		if page.Slug == notFoundSlug {
			return page
		}
	}
	return nil
}

// writeFeed renders the Atom feed and records it in the size report. The feed
// is written byte for byte as rendered: XML is never minified, because the
// savings are tiny and a validator complaint is easier to read in indented XML.
func writeFeed(cfg *config.Config, posts []*content.Post, now time.Time, result *Result) error {
	name := cfg.Feed.OutputPath()

	data, err := feed.Render(posts, feed.Options{
		Title:         cfg.SiteTitle,
		BaseURL:       cfg.BaseURL,
		Filename:      name,
		ID:            cfg.Feed.ID,
		Author:        cfg.Feed.Author,
		Limit:         cfg.Feed.MaxEntries(),
		Extensionless: cfg.URLs.Extensionless,
	}, now)
	if err != nil {
		return fmt.Errorf("feed %s: %w", name, err)
	}
	return writeGeneratedFile(cfg.OutputDir, name, data, result)
}

// Paths of the generated sitemap and robots.txt, relative to outputDir.
const (
	sitemapPath = "sitemap.xml"
	robotsPath  = "robots.txt"
)

// writeSitemap writes output/sitemap.xml and returns the absolute URL of the
// file, which robots.txt advertises. The <loc> entries are exactly the
// canonical URLs of the indexable pages — in the address style selected by
// urls.extensionless, because the canonical link uses the same one: the home
// page (which is also listing page 1), listing pages 2..N when the posts are
// paginated, every published post and every page except the noindex 404.
// Drafts never reach posts.
func writeSitemap(cfg *config.Config, site *content.Site, posts []*content.Post, plan paginationPlan, result *Result) (string, error) {
	style := cfg.URLs.Style()

	urls := make([]string, 0, len(posts)+len(site.Pages)+plan.total+1)
	urls = append(urls, siteurl.CanonicalFor(cfg.BaseURL, style, siteurl.Index, ""))
	// Listing page 1 repeats the home page and shares its canonical URL, so it
	// is already listed above; pages 2..N are canonical to themselves.
	for number := 2; number <= plan.total; number++ {
		urls = append(urls, siteurl.CanonicalFor(cfg.BaseURL, style, siteurl.Post, strconv.Itoa(number)))
	}
	for _, post := range posts {
		urls = append(urls, siteurl.CanonicalFor(cfg.BaseURL, style, siteurl.Post, post.Slug))
	}
	for _, page := range site.Pages {
		// content/pages/404.md is the noindex not-found page: it has no
		// canonical URL, so it must not be listed.
		if page.Slug == notFoundSlug {
			continue
		}
		urls = append(urls, siteurl.CanonicalFor(cfg.BaseURL, style, siteurl.Page, page.Slug))
	}

	data, err := sitemap.Render(urls)
	if err != nil {
		return "", fmt.Errorf("sitemap %s: %w", sitemapPath, err)
	}
	if err := writeGeneratedFile(cfg.OutputDir, sitemapPath, data, result); err != nil {
		return "", err
	}
	return siteurl.Join(cfg.BaseURL, sitemapPath), nil
}

// writeRobots writes output/robots.txt with the Sitemap: line. A
// static/robots.txt ships the user's own crawl rules: it is kept as written
// and only gains the Sitemap: line when it has none.
func writeRobots(cfg *config.Config, staticFiles fs.FS, sitemapURL string, result *Result) error {
	existing, err := fs.ReadFile(staticFiles, robotsPath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read static %s: %w", robotsPath, err)
	}
	return writeGeneratedFile(cfg.OutputDir, robotsPath, robots.Render(existing, sitemapURL), result)
}

// writeGeneratedFile writes a generated non-HTML file (feed.xml, sitemap.xml,
// robots.txt) and records it in the size report. XML and plain text are never
// minified. The generated file wins over a static file with the same name, so
// the report lists the path once.
func writeGeneratedFile(outputDir, name string, data []byte, result *Result) error {
	target := filepath.Join(outputDir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("create directory for %s: %w", target, err)
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	// A generated file replaces the same-named static file, so the report lists
	// the path once, with the size that is actually on disk.
	result.Files = slices.DeleteFunc(result.Files, func(file assets.File) bool {
		return file.Path == name
	})
	result.Files = append(result.Files, assets.File{
		Path:     name,
		Original: int64(len(data)),
		Minified: int64(len(data)),
	})
	return nil
}
