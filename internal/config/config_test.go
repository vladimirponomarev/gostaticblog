package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vladimirponomarev/gostaticblog/internal/siteurl"
)

func writeTestConfig(t *testing.T, body string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestLoadFillsDefaults(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, "siteTitle: \"Test Blog\"\nbaseURL: \"https://example.com/blog\"\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.SiteTitle != "Test Blog" {
		t.Errorf("SiteTitle = %q, want %q", cfg.SiteTitle, "Test Blog")
	}
	if cfg.BaseURL != "https://example.com/blog" {
		t.Errorf("BaseURL = %q", cfg.BaseURL)
	}
	if cfg.ContentDir != "./content" || cfg.TemplatesDir != "./templates" ||
		cfg.StaticDir != "./static" || cfg.OutputDir != "./output" {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadNormalizesBaseURL(t *testing.T) {
	tests := map[string]string{
		"https://example.com":       "https://example.com",
		"https://example.com/":      "https://example.com",
		"https://example.com///":    "https://example.com",
		"https://example.com/blog/": "https://example.com/blog",
	}
	for baseURL, want := range tests {
		cfg, err := Load(writeTestConfig(t, "siteTitle: \"Test Blog\"\nbaseURL: \""+baseURL+"\"\n"))
		if err != nil {
			t.Fatalf("Load(%q): %v", baseURL, err)
		}
		if cfg.BaseURL != want {
			t.Errorf("BaseURL after Load(%q) = %q, want %q", baseURL, cfg.BaseURL, want)
		}
	}
}

func TestValidateNormalizesBaseURL(t *testing.T) {
	cfg := Default()
	cfg.BaseURL = " https://example.com/blog/// "

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if cfg.BaseURL != "https://example.com/blog" {
		t.Errorf("BaseURL after Validate = %q, want https://example.com/blog", cfg.BaseURL)
	}
}

func TestLoadReadsAllKeys(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, `siteTitle: "Src"
baseURL: "https://example.com"
contentDir: "./src"
templatesDir: "./theme"
staticDir: "./assets"
outputDir: "./public"
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.ContentDir != "./src" || cfg.TemplatesDir != "./theme" ||
		cfg.StaticDir != "./assets" || cfg.OutputDir != "./public" {
		t.Errorf("config keys not applied: %+v", cfg)
	}
}

func TestLoadEmptyPathUsesDefaults(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.SiteTitle != "My Blog" || cfg.OutputDir != "./output" {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Fatal("expected an error for a missing config file")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	if _, err := Load(writeTestConfig(t, "siteTitle: [unclosed\n")); err == nil {
		t.Fatal("expected an error for invalid YAML")
	}
}

func TestApplyOverrides(t *testing.T) {
	cfg := Default()
	cfg.Apply(Overrides{ContentDir: "src", OutputDir: "public"})

	if cfg.ContentDir != "src" || cfg.OutputDir != "public" {
		t.Errorf("overrides not applied: %+v", cfg)
	}
	if cfg.TemplatesDir != "./templates" || cfg.StaticDir != "./static" {
		t.Errorf("unrelated values changed: %+v", cfg)
	}
}

func TestApplyPageSizeOverride(t *testing.T) {
	cfg := Default()
	cfg.BaseURL = "https://example.com"

	cfg.Apply(Overrides{})
	if got := cfg.Pagination.Size(); got != DefaultPaginationPageSize {
		t.Errorf("page size without override = %d, want %d", got, DefaultPaginationPageSize)
	}

	zero := 0
	cfg.Apply(Overrides{PageSize: &zero})
	if got := cfg.Pagination.Size(); got != 0 {
		t.Errorf("page size with override = %d, want 0", got)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate with page size 0: %v", err)
	}
}

func TestValidateBaseURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		feedOff bool
		wantErr bool
	}{
		{name: "empty", baseURL: "", wantErr: true},
		{name: "empty without feed", baseURL: "", feedOff: true, wantErr: true},
		{name: "https", baseURL: "https://example.com"},
		{name: "subpath", baseURL: "https://example.com/blog"},
		{name: "unsupported scheme", baseURL: "ftp://example.com", wantErr: true},
		{name: "missing scheme", baseURL: "example.com", wantErr: true},
		{name: "query string", baseURL: "https://example.com/?x=1", wantErr: true},
		{name: "broken url", baseURL: "://example.com", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Default()
			cfg.BaseURL = tt.baseURL
			if tt.feedOff {
				disabled := false
				cfg.Feed.Enabled = &disabled
			}

			err := cfg.Validate()
			if tt.wantErr && err == nil {
				t.Fatalf("Validate(%q) = nil, want error", tt.baseURL)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("Validate(%q) = %v, want nil", tt.baseURL, err)
			}
			// Open Graph needs the URL even when the feed is off, so the
			// error must point at baseURL rather than at the feed.
			if tt.wantErr && !strings.Contains(err.Error(), "baseURL") {
				t.Errorf("error = %v, want it to mention baseURL", err)
			}
		})
	}
}

func TestValidateRequiresSiteTitle(t *testing.T) {
	cfg := Default()
	cfg.SiteTitle = " "

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected an error for an empty siteTitle")
	}
}

func TestLoadFeedDefaults(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, "siteTitle: \"Test Blog\"\nbaseURL: \"https://example.com\"\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if !cfg.Feed.IsEnabled() {
		t.Error("the feed should be enabled by default")
	}
	if cfg.Feed.OutputPath() != DefaultFeedFilename {
		t.Errorf("feed filename = %q, want %q", cfg.Feed.OutputPath(), DefaultFeedFilename)
	}
	if cfg.Feed.MaxEntries() != DefaultFeedLimit {
		t.Errorf("feed limit = %d, want %d", cfg.Feed.MaxEntries(), DefaultFeedLimit)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

func TestLoadURLsSection(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "missing section keeps the suffix", body: "siteTitle: \"Test Blog\"\nbaseURL: \"https://example.com\"\n"},
		{name: "explicit false", body: "siteTitle: \"Test Blog\"\nbaseURL: \"https://example.com\"\nurls:\n  extensionless: false\n"},
		{name: "extensionless addresses", body: "siteTitle: \"Test Blog\"\nbaseURL: \"https://example.com\"\nurls:\n  extensionless: true\n", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(writeTestConfig(t, tt.body))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.URLs.Extensionless != tt.want {
				t.Errorf("urls.extensionless = %v, want %v", cfg.URLs.Extensionless, tt.want)
			}
			if err := cfg.Validate(); err != nil {
				t.Errorf("Validate: %v", err)
			}
		})
	}
}

func TestURLsStyle(t *testing.T) {
	if got := (URLsConfig{}).Style(); got != siteurl.HTML {
		t.Errorf("zero URLsConfig style = %v, want HTML", got)
	}
	if got := (URLsConfig{Extensionless: true}).Style(); got != siteurl.Extensionless {
		t.Errorf("extensionless URLsConfig style = %v, want Extensionless", got)
	}
}

func TestLoadFeedSection(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, `siteTitle: "Test Blog"
baseURL: "https://example.com/blog"
feed:
  enabled: false
  filename: "atom.xml"
  limit: 5
  author: "Jane Doe"
  id: "https://example.com/blog/atom.xml"
  format: atom
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Feed.IsEnabled() {
		t.Error("feed.enabled: false was not applied")
	}
	if cfg.Feed.OutputPath() != "atom.xml" {
		t.Errorf("feed filename = %q, want atom.xml", cfg.Feed.OutputPath())
	}
	if cfg.Feed.MaxEntries() != 5 {
		t.Errorf("feed limit = %d, want 5", cfg.Feed.MaxEntries())
	}
	if cfg.Feed.Author != "Jane Doe" || cfg.Feed.ID != "https://example.com/blog/atom.xml" {
		t.Errorf("unexpected feed author/id: %+v", cfg.Feed)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

func TestFeedConfigLimit(t *testing.T) {
	zero, five := 0, 5
	tests := []struct {
		name  string
		limit *int
		want  int
	}{
		{name: "unset", limit: nil, want: DefaultFeedLimit},
		{name: "zero means everything", limit: &zero, want: 0},
		{name: "explicit", limit: &five, want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feed := FeedConfig{Limit: tt.limit}
			if got := feed.MaxEntries(); got != tt.want {
				t.Errorf("MaxEntries() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestValidateFeed(t *testing.T) {
	tests := []struct {
		name    string
		config  string
		wantErr string
	}{
		{
			name: "rss is rejected",
			config: `siteTitle: "Test Blog"
baseURL: "https://example.com"
feed:
  format: rss
`,
			wantErr: "feed.format",
		},
		{
			name: "atom is accepted",
			config: `siteTitle: "Test Blog"
baseURL: "https://example.com"
feed:
  format: atom
`,
		},
		{
			name: "negative limit",
			config: `siteTitle: "Test Blog"
baseURL: "https://example.com"
feed:
  limit: -1
`,
			wantErr: "feed.limit",
		},
		{
			name: "absolute filename",
			config: `siteTitle: "Test Blog"
baseURL: "https://example.com"
feed:
  filename: "/feed.xml"
`,
			wantErr: "feed.filename",
		},
		{
			name: "html filename",
			config: `siteTitle: "Test Blog"
baseURL: "https://example.com"
feed:
  filename: "index.html"
`,
			wantErr: "feed.filename",
		},
		{
			name: "parent directory",
			config: `siteTitle: "Test Blog"
baseURL: "https://example.com"
feed:
  filename: "../feed.xml"
`,
			wantErr: "feed.filename",
		},
		{
			name: "relative feed id",
			config: `siteTitle: "Test Blog"
baseURL: "https://example.com"
feed:
  id: "feed.xml"
`,
			wantErr: "feed.id",
		},
		{
			name: "feed disabled without baseURL",
			config: `siteTitle: "Test Blog"
feed:
  enabled: false
`,
			// baseURL is mandatory even without a feed: the Open Graph tags
			// need absolute URLs.
			wantErr: "baseURL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(writeTestConfig(t, tt.config))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}

			err = cfg.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil, want an error mentioning %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %v, want it to mention %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadSEOSection(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, `siteTitle: "Test Blog"
baseURL: "https://example.com/blog"
seo:
  description: "A blog about Go."
  image: "/static/og.png"
  locale: "ru_RU"
  twitter:
    site: "@site"
    creator: "@author"
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.SEO.Description != "A blog about Go." || cfg.SEO.Image != "/static/og.png" || cfg.SEO.Locale != "ru_RU" {
		t.Errorf("seo section not applied: %+v", cfg.SEO)
	}
	if cfg.SEO.Twitter.Site != "@site" || cfg.SEO.Twitter.Creator != "@author" {
		t.Errorf("seo.twitter not applied: %+v", cfg.SEO.Twitter)
	}
}

func TestLoadWithoutSEOSection(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, "siteTitle: \"Test Blog\"\nbaseURL: \"https://example.com\"\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.SEO.Description != "" || cfg.SEO.Image != "" || cfg.SEO.Locale != "" {
		t.Errorf("seo defaults = %+v, want empty values", cfg.SEO)
	}
	if cfg.SEO.Twitter.Site != "" || cfg.SEO.Twitter.Creator != "" {
		t.Errorf("seo.twitter defaults = %+v, want empty values", cfg.SEO.Twitter)
	}
}

func TestValidateSEOTwitterHandles(t *testing.T) {
	tests := []struct {
		name    string
		section string
		wantErr string
	}{
		{
			name: "valid handles",
			section: `    site: "@site"
    creator: "@author"`,
		},
		{
			name:    "site without at sign",
			section: `    site: "site"`,
			wantErr: "seo.twitter.site",
		},
		{
			name:    "creator without at sign",
			section: `    creator: "author"`,
			wantErr: "seo.twitter.creator",
		},
		{
			name:    "at sign only",
			section: `    site: "@"`,
			wantErr: "seo.twitter.site",
		},
		{
			name:    "handle with a space",
			section: `    creator: "@two words"`,
			wantErr: "seo.twitter.creator",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(writeTestConfig(t, "siteTitle: \"Test Blog\"\nbaseURL: \"https://example.com\"\nseo:\n  twitter:\n"+tt.section+"\n"))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}

			err = cfg.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil, want an error mentioning %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) || !strings.Contains(err.Error(), "@") {
				t.Errorf("error = %v, want it to mention %q and the @ sign", err, tt.wantErr)
			}
		})
	}
}

func TestLoadNotFoundDefaults(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, "siteTitle: \"Test Blog\"\nbaseURL: \"https://example.com\"\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if !cfg.NotFound.IsEnabled() {
		t.Error("the 404 page must be enabled by default")
	}
	if cfg.NotFound.Title != DefaultNotFoundTitle || cfg.NotFound.Message != DefaultNotFoundMessage {
		t.Errorf("notFound defaults = %+v", cfg.NotFound)
	}
}

func TestLoadNotFoundSection(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, `siteTitle: "Test Blog"
baseURL: "https://example.com"
notFound:
  enabled: false
  title: "Lost?"
  message: "Nothing here."
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.NotFound.IsEnabled() {
		t.Error("notFound.enabled: false must disable the page")
	}
	if cfg.NotFound.TitleText() != "Lost?" || cfg.NotFound.MessageText() != "Nothing here." {
		t.Errorf("notFound section not applied: %+v", cfg.NotFound)
	}
}

func TestNotFoundTextFallsBackToDefaults(t *testing.T) {
	nf := NotFoundConfig{}
	if nf.TitleText() != DefaultNotFoundTitle || nf.MessageText() != DefaultNotFoundMessage {
		t.Errorf("empty notFound = %q / %q, want the defaults", nf.TitleText(), nf.MessageText())
	}
	if !nf.IsEnabled() {
		t.Error("a nil enabled pointer means enabled")
	}
}

func TestLoadPaginationDefaults(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, "siteTitle: \"Test Blog\"\nbaseURL: \"https://example.com\"\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Pagination.Size() != DefaultPaginationPageSize {
		t.Errorf("Pagination.Size() = %d, want the default %d", cfg.Pagination.Size(), DefaultPaginationPageSize)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

func TestLoadPaginationSection(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, `siteTitle: "Test Blog"
baseURL: "https://example.com"
pagination:
  pageSize: 4
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Pagination.Size() != 4 {
		t.Errorf("Pagination.Size() = %d, want 4", cfg.Pagination.Size())
	}
}

func TestPaginationDisabledWithZero(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, `siteTitle: "Test Blog"
baseURL: "https://example.com"
pagination:
  pageSize: 0
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Pagination.Size() != 0 {
		t.Errorf("Pagination.Size() = %d, want 0 (pagination disabled)", cfg.Pagination.Size())
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

func TestValidatePaginationRejectsNegative(t *testing.T) {
	cfg := Default()
	cfg.BaseURL = "https://example.com"
	cfg.Pagination.PageSize = new(-1)

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected an error for a negative pagination.pageSize")
	}
	if !strings.Contains(err.Error(), "pagination.pageSize") {
		t.Errorf("error = %v, want it to mention pagination.pageSize", err)
	}
}

func TestPaginationZeroValueUsesDefault(t *testing.T) {
	var p PaginationConfig
	if p.Size() != DefaultPaginationPageSize {
		t.Errorf("zero PaginationConfig Size() = %d, want %d", p.Size(), DefaultPaginationPageSize)
	}
}
