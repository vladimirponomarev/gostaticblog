package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"

	"github.com/vladimirponomarev/gostaticblog/internal/build"
	"github.com/vladimirponomarev/gostaticblog/internal/config"
)

// parseMetaTags returns every <meta> tag of an HTML document, keyed by its
// property (Open Graph, article:*) or name (description, robots, twitter:*).
// A key maps to a list because article:tag is repeated once per tag.
func parseMetaTags(t *testing.T, doc string) map[string][]string {
	t.Helper()

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}

	tags := make(map[string][]string)
	var walk func(node *html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "meta" {
			var key, content string
			for _, attr := range node.Attr {
				switch attr.Key {
				case "property", "name":
					key = attr.Val
				case "content":
					content = attr.Val
				}
			}
			if key != "" {
				tags[key] = append(tags[key], content)
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return tags
}

// metaValue returns the single value of a meta tag and fails the test when the
// tag is missing or repeated.
func metaValue(t *testing.T, doc, key string) string {
	t.Helper()

	values := parseMetaTags(t, doc)[key]
	if len(values) != 1 {
		t.Fatalf("meta %q appears %d times in the document, want exactly once:\n%s", key, len(values), doc)
	}
	return values[0]
}

// metaValues returns every value of a repeated meta tag.
func metaValues(t *testing.T, doc, key string) []string {
	t.Helper()
	return parseMetaTags(t, doc)[key]
}

// wantMeta fails when the meta tag does not hold the expected value.
func wantMeta(t *testing.T, doc, key, want string) {
	t.Helper()

	if got := metaValue(t, doc, key); got != want {
		t.Errorf("meta %q = %q, want %q", key, got, want)
	}
}

// wantNoMeta fails when the meta tag is present: empty tags must never be
// rendered.
func wantNoMeta(t *testing.T, doc, key string) {
	t.Helper()

	if values, ok := parseMetaTags(t, doc)[key]; ok {
		t.Errorf("meta %q = %q, want the tag to be omitted", key, values)
	}
}

// canonicalHref returns the href of the canonical link, or "" when there is
// none.
func canonicalHref(t *testing.T, doc string) string {
	t.Helper()

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}

	href := ""
	var walk func(node *html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "link" && href == "" {
			var rel, linkHref string
			for _, attr := range node.Attr {
				switch attr.Key {
				case "rel":
					rel = attr.Val
				case "href":
					linkHref = attr.Val
				}
			}
			if rel == "canonical" {
				href = linkHref
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return href
}

func TestBuildAddsOpenGraphToEveryPage(t *testing.T) {
	dir := scaffoldBlog(t)

	result, err := build.Site(testConfig(dir), build.DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	// The 404 page is generated chrome: it must not inflate the page count.
	if result.Pages != 1 {
		t.Errorf("result.Pages = %d, want 1", result.Pages)
	}

	index := readOutputFile(t, dir, "index.html")
	wantMeta(t, index, "og:type", "website")
	wantMeta(t, index, "og:title", "My Blog")
	wantMeta(t, index, "og:url", "https://example.com/")
	wantMeta(t, index, "og:site_name", "My Blog")
	wantMeta(t, index, "twitter:card", "summary")
	wantMeta(t, index, "twitter:title", "My Blog")
	// No seo section and no front matter description: the tags are omitted.
	wantNoMeta(t, index, "og:description")
	wantNoMeta(t, index, "twitter:description")
	wantNoMeta(t, index, "description")
	wantNoMeta(t, index, "og:image")
	wantNoMeta(t, index, "og:locale")
	wantNoMeta(t, index, "twitter:site")
	wantNoMeta(t, index, "article:published_time")
	wantNoMeta(t, index, "article:modified_time")
	if got := canonicalHref(t, index); got != "https://example.com/" {
		t.Errorf("canonical = %q", got)
	}

	post := readOutputFile(t, dir, "posts/hello-world.html")
	wantMeta(t, post, "og:type", "article")
	wantMeta(t, post, "og:title", "Hello, world")
	wantMeta(t, post, "og:url", "https://example.com/posts/hello-world.html")
	wantMeta(t, post, "og:site_name", "My Blog")
	wantMeta(t, post, "og:description", "The first post on a brand-new blog.")
	wantMeta(t, post, "description", "The first post on a brand-new blog.")
	wantMeta(t, post, "twitter:description", "The first post on a brand-new blog.")
	published := metaValue(t, post, "article:published_time")
	if _, err := time.Parse(time.RFC3339, published); err != nil {
		t.Errorf("article:published_time is not RFC 3339: %v", err)
	}
	modified := metaValue(t, post, "article:modified_time")
	if _, err := time.Parse(time.RFC3339, modified); err != nil {
		t.Errorf("article:modified_time is not RFC 3339: %v", err)
	}
	if modified != published {
		t.Errorf("article:modified_time = %q, want the publication date %q when updated is not set", modified, published)
	}
	wantNoMeta(t, post, "article:author")
	if got := metaValues(t, post, "article:tag"); !reflect.DeepEqual(got, []string{"go", "static site"}) {
		t.Errorf("article:tag = %v, want [go static site]", got)
	}
	if got := canonicalHref(t, post); got != "https://example.com/posts/hello-world.html" {
		t.Errorf("canonical = %q", got)
	}

	// A post without tags emits no article:tag.
	untagged := readOutputFile(t, dir, "posts/drafts-and-publishing.html")
	wantNoMeta(t, untagged, "article:tag")

	about := readOutputFile(t, dir, "about.html")
	wantMeta(t, about, "og:type", "website")
	wantMeta(t, about, "og:title", "About")
	wantMeta(t, about, "og:url", "https://example.com/about.html")
	wantNoMeta(t, about, "article:published_time")
	wantNoMeta(t, about, "article:modified_time")
	wantNoMeta(t, about, "article:author")
	wantNoMeta(t, about, "description")
	if got := canonicalHref(t, about); got != "https://example.com/about.html" {
		t.Errorf("canonical = %q", got)
	}
}

// loadConfig loads config.yaml from a scaffolded blog and points every path at
// it, the way "gostaticblog build" does.
func loadConfig(t *testing.T, dir string) *config.Config {
	t.Helper()

	cfg, err := config.Load(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	cfg.Apply(config.Overrides{
		ContentDir:   filepath.Join(dir, "content"),
		TemplatesDir: filepath.Join(dir, "templates"),
		StaticDir:    filepath.Join(dir, "static"),
		OutputDir:    filepath.Join(dir, "output"),
	})
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate config: %v", err)
	}
	return cfg
}

func TestBuildAppliesSEOSection(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "config.yaml"), `siteTitle: "My Blog"
baseURL: "https://example.com/blog"
seo:
  description: "Site description."
  image: "og-default.png"
  locale: "en_US"
  twitter:
    site: "@site"
    creator: "@creator"
`)

	if _, err := build.Site(loadConfig(t, dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	index := readOutputFile(t, dir, "index.html")
	wantMeta(t, index, "og:url", "https://example.com/blog/")
	wantMeta(t, index, "og:description", "Site description.")
	wantMeta(t, index, "description", "Site description.")
	wantMeta(t, index, "og:image", "https://example.com/blog/og-default.png")
	wantMeta(t, index, "twitter:image", "https://example.com/blog/og-default.png")
	wantMeta(t, index, "og:locale", "en_US")
	wantMeta(t, index, "twitter:card", "summary_large_image")
	wantMeta(t, index, "twitter:site", "@site")
	wantMeta(t, index, "twitter:creator", "@creator")

	// The front matter description wins; the image still comes from seo.
	post := readOutputFile(t, dir, "posts/hello-world.html")
	wantMeta(t, post, "og:url", "https://example.com/blog/posts/hello-world.html")
	wantMeta(t, post, "og:description", "The first post on a brand-new blog.")
	wantMeta(t, post, "og:image", "https://example.com/blog/og-default.png")
	wantMeta(t, post, "twitter:creator", "@creator")

	about := readOutputFile(t, dir, "about.html")
	wantMeta(t, about, "og:url", "https://example.com/blog/about.html")
	wantMeta(t, about, "og:description", "Site description.")
}

func TestBuildFrontMatterOverridesSEO(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "rich.md"), `---
title: "Rich & <Post>"
date: 2024-05-06
updated: 2024-06-07
slug: rich
description: "Post description."
image: "covers/rich.png"
author: "Jane Doe"
twitter: "janedoe"
tags: ["go", "ssg"]
---

Body.
`)

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	post := readOutputFile(t, dir, "posts/rich.html")
	wantMeta(t, post, "og:type", "article")
	wantMeta(t, post, "og:title", "Rich & <Post>")
	wantMeta(t, post, "twitter:title", "Rich & <Post>")
	wantMeta(t, post, "og:description", "Post description.")
	wantMeta(t, post, "og:image", "https://example.com/covers/rich.png")
	wantMeta(t, post, "twitter:image", "https://example.com/covers/rich.png")
	wantMeta(t, post, "twitter:card", "summary_large_image")
	wantMeta(t, post, "twitter:creator", "@janedoe")
	wantMeta(t, post, "article:author", "Jane Doe")
	wantMeta(t, post, "article:published_time", "2024-05-06T00:00:00Z")
	wantMeta(t, post, "article:modified_time", "2024-06-07T00:00:00Z")
	if got := metaValues(t, post, "article:tag"); !reflect.DeepEqual(got, []string{"go", "ssg"}) {
		t.Errorf("article:tag = %v, want [go ssg]", got)
	}

	// html/template escapes the title and the minifier keeps the escaping
	// valid: the parser reads the original title back unchanged (see the
	// wantMeta calls above) and the text stays escaped.
	if !strings.Contains(post, "&lt;Post>") {
		t.Errorf("escaped title is missing from the document:\n%s", post)
	}
}

func TestBuildRendersPostDates(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "dated.md"), `---
title: "Dated post"
date: 2024-05-06
updated: 2024-06-07
slug: dated
---

Body.
`)

	if _, err := build.Site(testConfig(dir), build.Options{}); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	post := readOutputFile(t, dir, "posts/dated.html")
	for _, want := range []string{
		`<time class="post-date" datetime="2024-05-06">May 6, 2024</time>`,
		`<time class="post-updated" datetime="2024-06-07">Updated June 7, 2024</time>`,
	} {
		if !strings.Contains(post, want) {
			t.Errorf("posts/dated.html missing %q:\n%s", want, post)
		}
	}

	index := readOutputFile(t, dir, "index.html")
	for _, want := range []string{
		`<time class="post-date" datetime="2024-05-06">May 6, 2024</time>`,
		`<time class="post-updated" datetime="2024-06-07">Updated June 7, 2024</time>`,
	} {
		if !strings.Contains(index, want) {
			t.Errorf("index.html missing %q:\n%s", want, index)
		}
	}
}

func TestBuildRejectsEmptyBaseURL(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "config.yaml"), "siteTitle: \"My Blog\"\n")
	useDir(t, dir)

	var stdout, stderr strings.Builder
	err := run([]string{"build"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected an error for an empty baseURL")
	}
	if !strings.Contains(err.Error(), "baseURL") {
		t.Errorf("error = %v, want it to mention baseURL", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "output")); !os.IsNotExist(statErr) {
		t.Errorf("the build should stop before writing output: %v", statErr)
	}
}

func TestBuildWrites404Page(t *testing.T) {
	dir := scaffoldBlog(t)

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	page := readOutputFile(t, dir, "404.html")
	wantMeta(t, page, "og:type", "website")
	wantMeta(t, page, "og:title", "404 — Page Not Found")
	wantMeta(t, page, "og:url", "https://example.com/404.html")
	wantMeta(t, page, "og:site_name", "My Blog")
	wantMeta(t, page, "robots", "noindex")
	wantMeta(t, page, "twitter:card", "summary")
	wantNoMeta(t, page, "article:published_time")
	wantNoMeta(t, page, "article:modified_time")
	// 404.html is noindex: a canonical link would only mislead search engines.
	if got := canonicalHref(t, page); got != "" {
		t.Errorf("canonical = %q, want no canonical on the noindex 404 page", got)
	}

	// Same base.html as every other page: favicon, feed autodiscovery, theme.
	for _, want := range []string{
		"favicon.svg",
		"application/atom+xml",
		"https://example.com/feed.xml",
		"style.css",
		"← Back to home",
		"The page you are looking for does not exist. Try the home page.",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("404.html missing %q:\n%s", want, page)
		}
	}

	for _, name := range []string{"404.html.gz", "404.html.br"} {
		if _, err := os.Stat(filepath.Join(dir, "output", name)); err != nil {
			t.Errorf("missing pre-compressed %s: %v", name, err)
		}
	}

	// The 404 page is not content: it stays out of the Atom feed.
	feed, raw := readAtomFeed(t, dir)
	for _, entry := range feed.Entries {
		if entry.ID == "https://example.com/404.html" {
			t.Errorf("404.html leaked into the feed:\n%s", raw)
		}
	}
}

func TestBuild404UsesContentPage(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "content", "pages", "404.md"), `---
title: "Lost?"
description: "Nothing here."
---

Custom **404** body.
`)

	result, err := build.Site(testConfig(dir), build.DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	if result.Pages != 1 {
		t.Errorf("result.Pages = %d, want 1: 404.md is not a content page", result.Pages)
	}

	page := readOutputFile(t, dir, "404.html")
	wantMeta(t, page, "og:type", "website")
	wantMeta(t, page, "og:title", "Lost?")
	wantMeta(t, page, "og:description", "Nothing here.")
	wantMeta(t, page, "robots", "noindex")
	for _, want := range []string{"Custom <strong>404</strong> body.", ">Lost?<"} {
		if !strings.Contains(page, want) {
			t.Errorf("404.html missing %q:\n%s", want, page)
		}
	}
	for _, unwanted := range []string{"404 — Page Not Found", "The page you are looking for does not exist"} {
		if strings.Contains(page, unwanted) {
			t.Errorf("404.html still contains the configured default %q:\n%s", unwanted, page)
		}
	}
}

func TestBuild404Disabled(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	disabled := false
	cfg.NotFound.Enabled = &disabled

	if _, err := build.Site(cfg, build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "output", "404.html")); !os.IsNotExist(err) {
		t.Errorf("404.html exists although notFound.enabled is false: %v", err)
	}
	// The rest of the site is unaffected.
	readOutputFile(t, dir, "index.html")
}

func TestBuildHTMLIsDeterministic(t *testing.T) {
	dir := scaffoldBlog(t)
	names := []string{"index.html", "posts/hello-world.html", "about.html", "404.html", "sitemap.xml", "robots.txt"}

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("first build.Site: %v", err)
	}
	first := make(map[string]string, len(names))
	for _, name := range names {
		first[name] = readOutputFile(t, dir, name)
	}

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("second build.Site: %v", err)
	}
	for _, name := range names {
		if got := readOutputFile(t, dir, name); got != first[name] {
			t.Errorf("%s changed between two builds", name)
		}
	}
}
