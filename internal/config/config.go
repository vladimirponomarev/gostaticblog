// Package config loads the gostaticblog site configuration and applies
// command line overrides.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/vladimirponomarev/gostaticblog/internal/siteurl"
)

// Config describes a content repository, as stored in config.yaml.
type Config struct {
	SiteTitle    string           `yaml:"siteTitle"`
	BaseURL      string           `yaml:"baseURL"`
	ContentDir   string           `yaml:"contentDir"`
	TemplatesDir string           `yaml:"templatesDir"`
	StaticDir    string           `yaml:"staticDir"`
	OutputDir    string           `yaml:"outputDir"`
	Feed         FeedConfig       `yaml:"feed"`
	SEO          SEOConfig        `yaml:"seo"`
	NotFound     NotFoundConfig   `yaml:"notFound"`
	Pagination   PaginationConfig `yaml:"pagination"`
	URLs         URLsConfig       `yaml:"urls"`
}

// DefaultPaginationPageSize is the number of posts on one listing page when
// "pagination.pageSize" is missing from config.yaml.
const DefaultPaginationPageSize = 6

// PaginationConfig is the "pagination:" section of config.yaml. The listing
// stays on index.html as long as every published post fits on one page; a
// longer listing continues at output/posts/1.html, output/posts/2.html and so
// on, while links to page 1 point at the home page.
type PaginationConfig struct {
	// PageSize is the number of posts on one listing page. A nil pointer means
	// the default (6); zero disables pagination and lists every post on the
	// home page; negative values are rejected by Validate.
	PageSize *int `yaml:"pageSize"`
}

// Size returns the number of posts per listing page. Zero means "no
// pagination": every published post stays on index.html.
func (p PaginationConfig) Size() int {
	if p.PageSize == nil {
		return DefaultPaginationPageSize
	}
	if *p.PageSize < 0 {
		return 0
	}
	return *p.PageSize
}

// validate checks the pagination section.
func (p PaginationConfig) validate() error {
	if p.PageSize != nil && *p.PageSize < 0 {
		return errors.New("pagination.pageSize must not be negative (use 0 to disable pagination)")
	}
	return nil
}

// URLsConfig is the "urls:" section of config.yaml: how page addresses are
// written, not what the build writes.
type URLsConfig struct {
	// Extensionless publishes pages without the ".html" suffix: /about and
	// /posts/hello-world instead of /about.html and /posts/hello-world.html.
	// The files keep their names, so the web server must map the address to
	// the file and redirect ".html" to it; without such a rule the address is
	// a 404, which is why the default keeps the suffix.
	Extensionless bool `yaml:"extensionless"`
}

// Style returns the address style the build must use for the canonical links,
// og:url, the Atom feed, sitemap.xml and the links between pages.
func (u URLsConfig) Style() siteurl.Style {
	return siteurl.StyleOf(u.Extensionless)
}

// Feed settings used when the matching key is missing from config.yaml.
const (
	// DefaultFeedFilename is the feed file name relative to outputDir.
	DefaultFeedFilename = "feed.xml"
	// DefaultFeedLimit is the number of newest posts in the feed.
	DefaultFeedLimit = 20
)

// FeedConfig is the "feed:" section of config.yaml. Only Atom 1.0 is
// generated; RSS is deliberately not supported.
type FeedConfig struct {
	// Enabled turns the feed and its autodiscovery link on or off. A nil
	// pointer means "not configured" and defaults to true.
	Enabled *bool `yaml:"enabled"`
	// Filename is the feed path relative to outputDir.
	Filename string `yaml:"filename"`
	// Limit is the maximum number of posts in the feed. A nil pointer means
	// the default; zero includes every post, negative values are rejected by
	// Validate.
	Limit *int `yaml:"limit"`
	// Author is the feed-level author used when a post has no "author".
	Author string `yaml:"author"`
	// ID overrides the feed id. Empty means baseURL + "/" + filename.
	ID string `yaml:"id"`
	// Format must be "atom" (or empty). Anything else, for example "rss",
	// is rejected with a clear error instead of being ignored.
	Format string `yaml:"format"`
}

// IsEnabled reports whether the feed should be generated. The feed is on by
// default, so only an explicit "feed.enabled: false" turns it off.
func (f FeedConfig) IsEnabled() bool {
	return f.Enabled == nil || *f.Enabled
}

// OutputPath returns the feed path relative to the output directory.
func (f FeedConfig) OutputPath() string {
	if name := strings.TrimSpace(f.Filename); name != "" {
		return name
	}
	return DefaultFeedFilename
}

// MaxEntries returns how many posts the feed may contain. Zero means "no
// limit": every published post ends up in the feed.
func (f FeedConfig) MaxEntries() int {
	if f.Limit == nil {
		return DefaultFeedLimit
	}
	if *f.Limit < 0 {
		return 0
	}
	return *f.Limit
}

// validate checks the feed section. baseURL is validated by Config.Validate,
// because the Open Graph tags need it even when the feed is off.
func (f FeedConfig) validate() error {
	if format := strings.TrimSpace(f.Format); format != "" && !strings.EqualFold(format, "atom") {
		return fmt.Errorf("feed.format %q is not supported: only Atom 1.0 is generated, RSS 2.0 is deliberately not supported; remove feed.format or set it to \"atom\"", f.Format)
	}
	if f.Limit != nil && *f.Limit < 0 {
		return errors.New("feed.limit must not be negative (use 0 for every post)")
	}
	if err := validateFeedFilename(f.OutputPath()); err != nil {
		return fmt.Errorf("feed.filename %q: %w", f.Filename, err)
	}
	if id := strings.TrimSpace(f.ID); id != "" {
		u, err := url.Parse(id)
		if err != nil || !u.IsAbs() || u.Host == "" {
			return fmt.Errorf("feed.id %q must be an absolute URL", f.ID)
		}
	}
	return nil
}

// validateFeedFilename keeps the configured feed path inside outputDir and
// away from the generated HTML pages.
func validateFeedFilename(name string) error {
	if name == "" {
		return errors.New("path is empty")
	}
	if strings.HasPrefix(name, "/") || strings.Contains(name, `\`) {
		return errors.New("must be a relative slash-separated path")
	}
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".html") || strings.HasSuffix(lower, ".htm") {
		return errors.New("must not end with .html: that would overwrite a page")
	}
	for part := range strings.SplitSeq(name, "/") {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("invalid path segment %q", part)
		}
	}
	return nil
}

// SEOConfig is the "seo:" section of config.yaml: site-wide defaults for the
// Open Graph and Twitter Card tags. Every value is optional and every post or
// page may override it through front matter.
type SEOConfig struct {
	// Description is the default description for documents without their own.
	Description string `yaml:"description"`
	// Image is the default social card image: a path relative to the site root
	// (a file in static/), a site-absolute path, or an absolute URL. It is
	// resolved against baseURL before rendering.
	Image string `yaml:"image"`
	// Locale is emitted as og:locale, for example "en_US" or "ru_RU".
	Locale string `yaml:"locale"`
	// Twitter holds the Twitter/X accounts advertised in the cards.
	Twitter TwitterConfig `yaml:"twitter"`
}

// TwitterConfig holds the Twitter/X accounts advertised in the cards. Both
// values must use the "@handle" form; Validate rejects a missing "@" instead of
// silently producing an invalid tag.
type TwitterConfig struct {
	Site    string `yaml:"site"`
	Creator string `yaml:"creator"`
}

// Defaults for the generated 404 page.
const (
	DefaultNotFoundTitle   = "404 — Page Not Found"
	DefaultNotFoundMessage = "The page you are looking for does not exist. Try the home page."
)

// NotFoundConfig is the "notFound:" section of config.yaml. The page is on by
// default; a content/pages/404.md file replaces the configured title and text.
type NotFoundConfig struct {
	// Enabled turns output/404.html on or off. A nil pointer means "not
	// configured" and defaults to true.
	Enabled *bool `yaml:"enabled"`
	// Title is the heading of the 404 page.
	Title string `yaml:"title"`
	// Message is the text shown when no 404.md provides its own body.
	Message string `yaml:"message"`
}

// IsEnabled reports whether output/404.html should be generated. The page is on
// by default, so only an explicit "notFound.enabled: false" turns it off.
func (n NotFoundConfig) IsEnabled() bool {
	return n.Enabled == nil || *n.Enabled
}

// TitleText returns the configured title or the default one.
func (n NotFoundConfig) TitleText() string {
	if title := strings.TrimSpace(n.Title); title != "" {
		return title
	}
	return DefaultNotFoundTitle
}

// MessageText returns the configured message or the default one.
func (n NotFoundConfig) MessageText() string {
	if message := strings.TrimSpace(n.Message); message != "" {
		return message
	}
	return DefaultNotFoundMessage
}

// validate checks the SEO defaults. Handles without "@" are rejected early:
// they would end up in twitter:site and twitter:creator exactly as typed.
func (s SEOConfig) validate() error {
	if err := validateTwitterHandle("seo.twitter.site", s.Twitter.Site); err != nil {
		return err
	}
	if err := validateTwitterHandle("seo.twitter.creator", s.Twitter.Creator); err != nil {
		return err
	}
	if image := strings.TrimSpace(s.Image); image != "" {
		if _, err := url.Parse(image); err != nil {
			return fmt.Errorf("seo.image %q: %w", s.Image, err)
		}
	}
	return nil
}

// validateTwitterHandle enforces the "@handle" form.
func validateTwitterHandle(key, handle string) error {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil
	}
	if !strings.HasPrefix(handle, "@") {
		return fmt.Errorf("%s %q must start with \"@\", for example \"@yourhandle\"", key, handle)
	}
	if len(handle) == 1 || strings.ContainsAny(handle, " \t\n") {
		return fmt.Errorf("%s %q is not a valid handle: use \"@\" followed by the account name", key, handle)
	}
	return nil
}

// Overrides holds the CLI flags that replace configuration values.
// Empty fields leave the configured value untouched.
type Overrides struct {
	ContentDir   string
	TemplatesDir string
	StaticDir    string
	OutputDir    string
	// PageSize overrides pagination.pageSize. A nil pointer keeps the value
	// from config.yaml (0 is a valid override: it disables pagination).
	PageSize *int
}

// Default returns the configuration used for every value that is not set in
// config.yaml. The paths match the repository layout created by
// "gostaticblog init".
func Default() *Config {
	return &Config{
		SiteTitle:    "My Blog",
		ContentDir:   "./content",
		TemplatesDir: "./templates",
		StaticDir:    "./static",
		OutputDir:    "./output",
		Feed: FeedConfig{
			Enabled:  new(true),
			Filename: DefaultFeedFilename,
			Limit:    new(DefaultFeedLimit),
		},
		NotFound: NotFoundConfig{
			Enabled: new(true),
			Title:   DefaultNotFoundTitle,
			Message: DefaultNotFoundMessage,
		},
		Pagination: PaginationConfig{
			PageSize: new(DefaultPaginationPageSize),
		},
	}
}

// Load reads config.yaml. Missing optional keys fall back to Default.
// An empty path returns the default configuration.
func Load(path string) (*Config, error) {
	cfg := Default()
	if strings.TrimSpace(path) == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	cfg.applyDefaults()
	return cfg, nil
}

// Apply replaces configured values with non-empty overrides.
func (c *Config) Apply(o Overrides) {
	if o.ContentDir != "" {
		c.ContentDir = o.ContentDir
	}
	if o.TemplatesDir != "" {
		c.TemplatesDir = o.TemplatesDir
	}
	if o.StaticDir != "" {
		c.StaticDir = o.StaticDir
	}
	if o.OutputDir != "" {
		c.OutputDir = o.OutputDir
	}
	if o.PageSize != nil {
		c.Pagination.PageSize = o.PageSize
	}
}

// Validate checks the values that the build relies on.
func (c *Config) Validate() error {
	if strings.TrimSpace(c.SiteTitle) == "" {
		return errors.New("config: siteTitle must not be empty")
	}

	// Open Graph and Twitter Cards need absolute URLs (og:url, og:image), and
	// the canonical link, the sitemap and robots.txt are built from the same
	// value, so baseURL is mandatory even when the Atom feed is disabled.
	baseURL := strings.TrimSpace(c.BaseURL)
	if baseURL == "" {
		return errors.New("config: baseURL must be set: canonical links, the sitemap and Open Graph tags need absolute URLs (for example https://example.com)")
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		return fmt.Errorf("config: baseURL %q: %w", c.BaseURL, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("config: baseURL %q must be an absolute http(s) URL, for example https://example.com", c.BaseURL)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("config: baseURL %q must not contain a query or a fragment", c.BaseURL)
	}

	// Normalize once: every absolute URL (canonical, og:url, Atom ids, the
	// sitemap and robots.txt) is derived from this value. "https://example.com/"
	// and "https://example.com" must behave identically.
	c.BaseURL = siteurl.Base(baseURL)

	if err := c.SEO.validate(); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	if err := c.Feed.validate(); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	if err := c.Pagination.validate(); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	return nil
}

func (c *Config) applyDefaults() {
	def := Default()
	// A trailing slash is a common typo and would produce "//posts/..." in
	// canonical, sitemap and feed URLs. Normalizing here means Load already
	// returns the value the build uses; Validate repeats it for configs that
	// are assembled in code.
	c.BaseURL = siteurl.Base(c.BaseURL)
	// cmp.Or keeps the first non-zero value: the configured one when set, the
	// default otherwise. It covers strings and the optional pointers alike.
	c.SiteTitle = cmp.Or(c.SiteTitle, def.SiteTitle)
	c.ContentDir = cmp.Or(c.ContentDir, def.ContentDir)
	c.TemplatesDir = cmp.Or(c.TemplatesDir, def.TemplatesDir)
	c.StaticDir = cmp.Or(c.StaticDir, def.StaticDir)
	c.OutputDir = cmp.Or(c.OutputDir, def.OutputDir)
	c.Feed.Enabled = cmp.Or(c.Feed.Enabled, def.Feed.Enabled)
	c.Feed.Limit = cmp.Or(c.Feed.Limit, def.Feed.Limit)
	c.NotFound.Enabled = cmp.Or(c.NotFound.Enabled, def.NotFound.Enabled)
	c.Pagination.PageSize = cmp.Or(c.Pagination.PageSize, def.Pagination.PageSize)

	// These three are blank-tested rather than empty-tested, so a value that is
	// only whitespace also falls back to the default.
	if strings.TrimSpace(c.Feed.Filename) == "" {
		c.Feed.Filename = def.Feed.Filename
	}
	if strings.TrimSpace(c.NotFound.Title) == "" {
		c.NotFound.Title = def.NotFound.Title
	}
	if strings.TrimSpace(c.NotFound.Message) == "" {
		c.NotFound.Message = def.NotFound.Message
	}
}
