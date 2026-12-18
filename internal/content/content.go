// Package content parses Markdown files with YAML front matter and loads them
// as posts and pages.
package content

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"gopkg.in/yaml.v3"
)

// Layout names used when the front matter does not set one.
const (
	DefaultPostLayout = "post"
	DefaultPageLayout = "page"
)

// FrontMatter is the YAML metadata stored at the top of a Markdown file.
type FrontMatter struct {
	Title       string `yaml:"title"`
	Date        Date   `yaml:"date"`
	Updated     Date   `yaml:"updated"`
	Slug        string `yaml:"slug"`
	Draft       bool   `yaml:"draft"`
	Description string `yaml:"description"`
	Author      string `yaml:"author"`
	Tags        Tags   `yaml:"tags"`
	Image       string `yaml:"image"`
	Twitter     string `yaml:"twitter"`
	Layout      string `yaml:"layout"`
}

// Date accepts the date formats commonly found in front matter:
// RFC 3339 timestamps as well as plain YYYY-MM-DD dates, quoted or not.
type Date struct {
	time.Time
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (d *Date) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.AliasNode && value.Alias != nil {
		value = value.Alias
	}
	if value.Kind != yaml.ScalarNode {
		return fmt.Errorf("date: expected a scalar value, got %s", value.ShortTag())
	}

	raw := strings.TrimSpace(value.Value)
	if raw == "" || raw == "null" || raw == "~" {
		d.Time = time.Time{}
		return nil
	}

	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if parsed, err := time.Parse(layout, raw); err == nil {
			d.Time = parsed
			return nil
		}
	}
	return fmt.Errorf("date: cannot parse %q, expected YYYY-MM-DD", raw)
}

// Tags is the list of tags in front matter. UnmarshalYAML accepts both the
// YAML sequence syntax and a single comma-separated string:
//
//	tags: ["go", "static site"]
//	tags: go, static site
type Tags []string

// UnmarshalYAML implements yaml.Unmarshaler.
func (t *Tags) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.AliasNode && value.Alias != nil {
		value = value.Alias
	}

	var tags []string
	switch value.Kind {
	case yaml.ScalarNode:
		if value.Tag != "!!null" {
			tags = splitTags(value.Value)
		}
	case yaml.SequenceNode:
		for _, item := range value.Content {
			if item.Kind == yaml.AliasNode && item.Alias != nil {
				item = item.Alias
			}
			if item.Kind != yaml.ScalarNode {
				return fmt.Errorf("tags: expected strings, got %s", item.ShortTag())
			}
			if item.Tag == "!!null" {
				continue
			}
			tags = append(tags, splitTags(item.Value)...)
		}
	default:
		return fmt.Errorf("tags: expected a list or a comma-separated string, got %s", value.ShortTag())
	}

	*t = tags
	return nil
}

// splitTags splits a comma-separated tag string and drops empty entries.
func splitTags(raw string) []string {
	parts := strings.Split(raw, ",")
	tags := make([]string, 0, len(parts))
	for _, part := range parts {
		if tag := strings.TrimSpace(part); tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

// Post is a blog post parsed from content/posts.
type Post struct {
	Title       string
	Slug        string
	Description string
	Layout      string
	Author      string
	Tags        []string
	Image       string
	Twitter     string
	Date        time.Time
	Updated     time.Time
	Draft       bool
	HTML        string
	SourcePath  string
}

// UpdatedAt returns the modification time used in machine-readable output
// (Atom <updated>, Open Graph article:modified_time): the "updated" front
// matter key when present, otherwise the publication date.
func (p *Post) UpdatedAt() time.Time {
	if !p.Updated.IsZero() {
		return p.Updated
	}
	return p.Date
}

// Page is a standalone page parsed from content/pages.
type Page struct {
	Title       string
	Slug        string
	Description string
	Layout      string
	Image       string
	Twitter     string
	HTML        string
	SourcePath  string
}

// Site is everything loaded from a content directory.
type Site struct {
	Posts []*Post
	Pages []*Page
}

// markdown is the single Markdown converter used by the loader. Goldmark is
// configured with GitHub flavoured Markdown, stable heading anchors and raw
// HTML passthrough, so authors can use <div> when Markdown is not enough.
var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
)

// MarkdownToHTML converts Markdown into an HTML fragment.
func MarkdownToHTML(src []byte) (string, error) {
	var buf bytes.Buffer
	if err := markdown.Convert(src, &buf); err != nil {
		return "", fmt.Errorf("markdown: %w", err)
	}
	return buf.String(), nil
}

// ParseFrontMatter splits a document into YAML front matter and Markdown body.
// A document without front matter is valid and returns an empty FrontMatter.
func ParseFrontMatter(src []byte) (FrontMatter, []byte, error) {
	var fm FrontMatter

	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	meta, body, ok, err := splitFrontMatter(src)
	if err != nil {
		return fm, nil, err
	}
	if !ok {
		return fm, src, nil
	}
	if len(bytes.TrimSpace(meta)) > 0 {
		if err := yaml.Unmarshal(meta, &fm); err != nil {
			return fm, nil, fmt.Errorf("front matter: %w", err)
		}
	}
	return fm, body, nil
}

const frontMatterDelimiter = "---"

// splitFrontMatter reports whether src starts with a "---" line and, if so,
// returns the YAML block and the body that follows the closing delimiter.
func splitFrontMatter(src []byte) (meta, body []byte, ok bool, err error) {
	if !bytes.HasPrefix(src, []byte(frontMatterDelimiter)) {
		return nil, nil, false, nil
	}

	lines := bytes.Split(src, []byte("\n"))
	if !isDelimiterLine(lines[0]) {
		return nil, nil, false, nil
	}
	for i := 1; i < len(lines); i++ {
		if isDelimiterLine(lines[i]) {
			meta = bytes.Join(lines[1:i], []byte("\n"))
			body = bytes.Join(lines[i+1:], []byte("\n"))
			return meta, body, true, nil
		}
	}
	return nil, nil, false, fmt.Errorf("front matter: missing closing %q delimiter", frontMatterDelimiter)
}

func isDelimiterLine(line []byte) bool {
	return string(bytes.TrimRight(line, " \t\r")) == frontMatterDelimiter
}

// ParsePost parses a single post. name is used for the slug fallback and for
// error messages, and may be a full path.
func ParsePost(name string, src []byte) (*Post, error) {
	fm, body, err := ParseFrontMatter(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	slug := strings.TrimSpace(fm.Slug)
	if slug == "" {
		slug = SlugFromFilename(name)
	}
	if err := ValidateSlug(slug); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	html, err := MarkdownToHTML(body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	layout := strings.TrimSpace(fm.Layout)
	if layout == "" {
		layout = DefaultPostLayout
	}

	return &Post{
		Title:       fm.Title,
		Slug:        slug,
		Description: fm.Description,
		Layout:      layout,
		Author:      strings.TrimSpace(fm.Author),
		Tags:        normalizeTags(fm.Tags),
		Image:       strings.TrimSpace(fm.Image),
		Twitter:     strings.TrimSpace(fm.Twitter),
		Date:        fm.Date.Time,
		Updated:     fm.Updated.Time,
		Draft:       fm.Draft,
		HTML:        html,
		SourcePath:  name,
	}, nil
}

// ParsePage parses a single static page. name is used for the slug fallback
// and for error messages, and may be a full path.
func ParsePage(name string, src []byte) (*Page, error) {
	fm, body, err := ParseFrontMatter(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	slug := strings.TrimSpace(fm.Slug)
	if slug == "" {
		slug = SlugFromFilename(name)
	}
	if err := ValidateSlug(slug); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	html, err := MarkdownToHTML(body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	layout := strings.TrimSpace(fm.Layout)
	if layout == "" {
		layout = DefaultPageLayout
	}

	return &Page{
		Title:       fm.Title,
		Slug:        slug,
		Description: fm.Description,
		Layout:      layout,
		Image:       strings.TrimSpace(fm.Image),
		Twitter:     strings.TrimSpace(fm.Twitter),
		HTML:        html,
		SourcePath:  name,
	}, nil
}

// normalizeTags trims the front matter tags, drops empty entries and
// duplicates, so the feed never emits a <category> without a term and the tags
// page never lists the same post twice under one tag.
func normalizeTags(tags Tags) []string {
	normalized := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		normalized = append(normalized, tag)
	}
	if len(normalized) == 0 {
		return nil
	}
	return normalized
}

// LoadSite loads posts and pages from a content directory containing the
// "posts" and "pages" subdirectories. Posts are sorted newest first. Drafts
// are loaded but not filtered here; use Published to drop them.
func LoadSite(contentDir string) (*Site, error) {
	info, err := os.Stat(contentDir)
	if err != nil {
		return nil, fmt.Errorf("content directory %s: %w", contentDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("content path %s is not a directory", contentDir)
	}

	posts, err := LoadPosts(filepath.Join(contentDir, "posts"))
	if err != nil {
		return nil, err
	}
	pages, err := LoadPages(filepath.Join(contentDir, "pages"))
	if err != nil {
		return nil, err
	}
	return &Site{Posts: posts, Pages: pages}, nil
}

// LoadPosts reads every Markdown file directly inside dir. A missing
// directory yields no posts and no error, so an empty repository still builds.
func LoadPosts(dir string) ([]*Post, error) {
	files, err := markdownFiles(dir)
	if err != nil {
		return nil, err
	}

	posts := make([]*Post, 0, len(files))
	seen := make(map[string]string, len(files))
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("read post %s: %w", name, err)
		}
		post, err := ParsePost(name, src)
		if err != nil {
			return nil, err
		}
		if prev, ok := seen[post.Slug]; ok {
			return nil, fmt.Errorf("duplicate post slug %q in %s and %s", post.Slug, prev, name)
		}
		seen[post.Slug] = name
		posts = append(posts, post)
	}

	SortPosts(posts)
	return posts, nil
}

// LoadPages reads every Markdown file directly inside dir and sorts pages by
// slug. A missing directory yields no pages and no error.
func LoadPages(dir string) ([]*Page, error) {
	files, err := markdownFiles(dir)
	if err != nil {
		return nil, err
	}

	pages := make([]*Page, 0, len(files))
	seen := make(map[string]string, len(files))
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("read page %s: %w", name, err)
		}
		page, err := ParsePage(name, src)
		if err != nil {
			return nil, err
		}
		if prev, ok := seen[page.Slug]; ok {
			return nil, fmt.Errorf("duplicate page slug %q in %s and %s", page.Slug, prev, name)
		}
		seen[page.Slug] = name
		pages = append(pages, page)
	}

	slices.SortStableFunc(pages, func(a, b *Page) int { return cmp.Compare(a.Slug, b.Slug) })
	return pages, nil
}

// SortPosts orders posts newest first, breaking ties by slug so builds are
// deterministic.
func SortPosts(posts []*Post) {
	slices.SortStableFunc(posts, func(a, b *Post) int {
		if c := b.Date.Compare(a.Date); c != 0 {
			return c
		}
		return cmp.Compare(a.Slug, b.Slug)
	})
}

// Published returns the posts that are not drafts, preserving the order of
// the input (LoadPosts sorts newest first).
func Published(posts []*Post) []*Post {
	published := make([]*Post, 0, len(posts))
	for _, post := range posts {
		if post != nil && !post.Draft {
			published = append(published, post)
		}
	}
	return published
}

func markdownFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read directory %s: %w", dir, err)
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !isMarkdown(entry.Name()) {
			continue
		}
		files = append(files, filepath.Join(dir, entry.Name()))
	}
	return files, nil
}

func isMarkdown(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown":
		return true
	default:
		return false
	}
}

// SlugFromFilename derives a URL slug from a Markdown file name, for example
// "2024-01-15-my-post.md" becomes "2024-01-15-my-post".
func SlugFromFilename(name string) string {
	base := filepath.Base(name)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	base = strings.ToLower(strings.TrimSpace(base))

	var b strings.Builder
	lastDash := false
	for _, r := range base {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		case r == '-' || r == '_' || r == '.':
			b.WriteRune(r)
			lastDash = r == '-'
		case unicode.IsSpace(r):
			if !lastDash {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-._")
}

// ValidateSlug rejects slugs that cannot be used as a safe relative output
// path, for example "../escape" or "/absolute".
func ValidateSlug(slug string) error {
	if slug == "" {
		return errors.New("slug is empty")
	}
	if strings.HasPrefix(slug, "/") || strings.HasSuffix(slug, "/") {
		return fmt.Errorf("slug %q must not start or end with %q", slug, "/")
	}
	for part := range strings.SplitSeq(slug, "/") {
		switch {
		case part == "" || part == "." || part == "..":
			return fmt.Errorf("slug %q contains an invalid path segment %q", slug, part)
		case strings.ContainsAny(part, "\\?#%\t\n\r "):
			return fmt.Errorf("slug %q contains forbidden characters", slug)
		}
	}
	return nil
}
