package build

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vladimirponomarev/gostaticblog/internal/config"
)

// addPosts writes count extra posts into the scaffolded blog. The dates are in
// January 2024, so the scaffolded hello-world post (dated today) stays newest,
// the extra posts land above the six scaffolded posts from 2020 and sort
// deterministically: post-count is the newest extra one and post-1 is the
// oldest.
func addPosts(t *testing.T, dir string, count int) {
	t.Helper()

	for i := 1; i <= count; i++ {
		slug := fmt.Sprintf("post-%d", i)
		body := fmt.Sprintf("---\ntitle: \"Post %d\"\ndate: 2024-01-%02d\nslug: %s\n---\n\nBody of post %d.\n",
			i, i, slug, i)
		target := filepath.Join(dir, "content", "posts", slug+".md")
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("create dir for %s: %v", target, err)
		}
		if err := os.WriteFile(target, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", target, err)
		}
	}
}

// setPageSize pins pagination.pageSize in a test config.
func setPageSize(cfg *config.Config, size int) *config.Config {
	cfg.Pagination.PageSize = new(size)
	return cfg
}

// readGenerated reads a generated file from the output directory as text.
func readGenerated(t *testing.T, dir, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, "output", filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf("read output %s: %v", name, err)
	}
	return string(data)
}

func TestBuildPaginatesPostsWithDefaultPageSize(t *testing.T) {
	dir := scaffoldBlog(t)
	addPosts(t, dir, 6) // + 7 scaffolded = 13 posts, default 6 per page

	result, err := Site(testConfig(dir), DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	if result.Posts != 13 {
		t.Errorf("result.Posts = %d, want 13", result.Posts)
	}
	if result.Pagination != 3 {
		t.Errorf("result.Pagination = %d, want 3", result.Pagination)
	}

	index := readGenerated(t, dir, "index.html")
	if got := strings.Count(index, "class=post-item"); got != 6 {
		t.Errorf("index.html lists %d posts, want 6:\n%s", got, index)
	}
	for _, want := range []string{"Hello, world", "Post 6", "Post 2"} {
		if !strings.Contains(index, want) {
			t.Errorf("index.html missing %q:\n%s", want, index)
		}
	}
	if strings.Contains(index, ">Post 1<") {
		t.Errorf("index.html lists the oldest post, which belongs to page 2:\n%s", index)
	}
	for _, want := range []string{"aria-label=Pagination", "href=/posts/2.html", "rel=next"} {
		if !strings.Contains(index, want) {
			t.Errorf("index.html missing pagination %q:\n%s", want, index)
		}
	}
	if strings.Contains(index, "rel=prev") {
		t.Errorf("index.html has a prev link on page 1:\n%s", index)
	}

	// posts/1.html repeats the home page byte for byte and points at "/".
	page1 := readGenerated(t, dir, "posts/1.html")
	if page1 != index {
		t.Errorf("posts/1.html differs from index.html:\n%s", page1)
	}

	page2 := readGenerated(t, dir, "posts/2.html")
	for _, want := range []string{
		"Post 1",
		"<title>Page 2 · My Blog</title>",
		"href=https://example.com/posts/2.html",
		"href=/ rel=prev",
		"rel=next",
		"href=/posts/3.html",
	} {
		if !strings.Contains(page2, want) {
			t.Errorf("posts/2.html missing %q:\n%s", want, page2)
		}
	}
	if strings.Contains(page2, "/posts/1.html") {
		t.Errorf("posts/2.html links to /posts/1.html instead of the home page:\n%s", page2)
	}
	if strings.Contains(page2, "Hello, world") {
		t.Errorf("posts/2.html lists a post from page 1:\n%s", page2)
	}

	page3 := readGenerated(t, dir, "posts/3.html")
	for _, want := range []string{
		"Feed, sitemap and 404",
		"<title>Page 3 · My Blog</title>",
		"href=https://example.com/posts/3.html",
		"rel=prev",
	} {
		if !strings.Contains(page3, want) {
			t.Errorf("posts/3.html missing %q:\n%s", want, page3)
		}
	}
	if strings.Contains(page3, "rel=next") {
		t.Errorf("posts/3.html is the last page but has a next link:\n%s", page3)
	}

	sitemap := readGenerated(t, dir, "sitemap.xml")
	for _, want := range []string{
		"<loc>https://example.com/</loc>",
		"<loc>https://example.com/posts/2.html</loc>",
		"<loc>https://example.com/posts/3.html</loc>",
	} {
		if !strings.Contains(sitemap, want) {
			t.Errorf("sitemap.xml missing %q:\n%s", want, sitemap)
		}
	}
	if strings.Contains(sitemap, "<loc>https://example.com/posts/1.html</loc>") {
		t.Errorf("sitemap.xml lists posts/1.html, which repeats the home page:\n%s", sitemap)
	}
}

func TestBuildPaginationCustomPageSize(t *testing.T) {
	dir := scaffoldBlog(t)
	addPosts(t, dir, 6) // 13 posts

	result, err := Site(setPageSize(testConfig(dir), 3), DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	if result.Pagination != 5 {
		t.Fatalf("result.Pagination = %d, want 5", result.Pagination)
	}

	index := readGenerated(t, dir, "index.html")
	if got := strings.Count(index, "class=post-item"); got != 3 {
		t.Errorf("index.html lists %d posts, want 3", got)
	}
	page2 := readGenerated(t, dir, "posts/2.html")
	if !strings.Contains(page2, "href=https://example.com/posts/2.html") {
		t.Errorf("posts/2.html is not canonical to itself:\n%s", page2)
	}
	if !strings.Contains(page2, "rel=prev") || !strings.Contains(page2, "rel=next") {
		t.Errorf("middle page posts/2.html needs both prev and next links:\n%s", page2)
	}
	page5 := readGenerated(t, dir, "posts/5.html")
	if !strings.Contains(page5, "Feed, sitemap and 404") {
		t.Errorf("posts/5.html does not hold the oldest post:\n%s", page5)
	}

	sitemap := readGenerated(t, dir, "sitemap.xml")
	for _, want := range []string{
		"<loc>https://example.com/posts/2.html</loc>",
		"<loc>https://example.com/posts/3.html</loc>",
		"<loc>https://example.com/posts/5.html</loc>",
	} {
		if !strings.Contains(sitemap, want) {
			t.Errorf("sitemap.xml missing %q:\n%s", want, sitemap)
		}
	}
}

func TestBuildPaginationDisabledWithZeroPageSize(t *testing.T) {
	dir := scaffoldBlog(t)
	addPosts(t, dir, 6) // 13 posts

	result, err := Site(setPageSize(testConfig(dir), 0), DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	if result.Pagination != 0 {
		t.Errorf("result.Pagination = %d, want 0 with pageSize 0", result.Pagination)
	}
	if _, err := os.Stat(filepath.Join(dir, "output", "posts", "1.html")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("posts/1.html stat error = %v, want fs.ErrNotExist", err)
	}

	index := readGenerated(t, dir, "index.html")
	if got := strings.Count(index, "class=post-item"); got != 13 {
		t.Errorf("index.html lists %d posts, want all 13", got)
	}
	if strings.Contains(index, "pagination") {
		t.Errorf("disabled pagination still rendered navigation:\n%s", index)
	}
}

func TestBuildNoPaginationWhenPostsFitOnePage(t *testing.T) {
	dir := scaffoldBlog(t)
	addPosts(t, dir, 5) // + 7 scaffolded = 12 posts

	result, err := Site(setPageSize(testConfig(dir), 12), DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	if result.Pagination != 0 {
		t.Errorf("result.Pagination = %d, want 0 when the posts fit on one page", result.Pagination)
	}
	if _, err := os.Stat(filepath.Join(dir, "output", "posts", "1.html")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("posts/1.html stat error = %v, want fs.ErrNotExist", err)
	}
	index := readGenerated(t, dir, "index.html")
	if got := strings.Count(index, "class=post-item"); got != 12 {
		t.Errorf("index.html lists %d posts, want all 12", got)
	}
	if strings.Contains(index, "pagination") {
		t.Errorf("index rendered pagination navigation:\n%s", index)
	}
}

func TestBuildPaginationRejectsNumericSlug(t *testing.T) {
	dir := scaffoldBlog(t)
	addPosts(t, dir, 2)
	// "1" is a valid file stem, but posts/1.html is the first pagination page.
	if err := os.WriteFile(filepath.Join(dir, "content", "posts", "1.md"),
		[]byte("---\ntitle: \"Number one\"\ndate: 2024-02-01\nslug: \"1\"\n---\n\nBody.\n"), 0o644); err != nil {
		t.Fatalf("write numeric post: %v", err)
	}

	_, err := Site(setPageSize(testConfig(dir), 2), DefaultOptions())
	if err == nil {
		t.Fatal("expected an error for a post slug colliding with posts/1.html")
	}
	for _, want := range []string{"slug", "posts/1.html", "pagination.pageSize"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want it to mention %q", err, want)
		}
	}
}

func TestBuildPaginationExtensionless(t *testing.T) {
	dir := scaffoldBlog(t)
	addPosts(t, dir, 6) // 13 posts

	cfg := testConfig(dir)
	cfg.URLs.Extensionless = true
	result, err := Site(cfg, DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	if result.Pagination != 3 {
		t.Fatalf("result.Pagination = %d, want 3", result.Pagination)
	}

	index := readGenerated(t, dir, "index.html")
	if !strings.Contains(index, "href=/posts/2") || strings.Contains(index, "posts/2.html") {
		t.Errorf("index.html pagination is not extensionless:\n%s", index)
	}

	page2 := readGenerated(t, dir, "posts/2.html")
	for _, want := range []string{
		"href=https://example.com/posts/2",
		"href=/ rel=prev",
	} {
		if !strings.Contains(page2, want) {
			t.Errorf("posts/2.html missing %q:\n%s", want, page2)
		}
	}
	if strings.Contains(page2, "/posts/1") {
		t.Errorf("extensionless pagination page links to /posts/1 instead of the home page:\n%s", page2)
	}
	if strings.Contains(page2, ".html") {
		t.Errorf("extensionless pagination page still mentions .html:\n%s", page2)
	}

	sitemap := readGenerated(t, dir, "sitemap.xml")
	if want := "<loc>https://example.com/posts/2</loc>"; !strings.Contains(sitemap, want) {
		t.Errorf("sitemap.xml missing %q:\n%s", want, sitemap)
	}
}
