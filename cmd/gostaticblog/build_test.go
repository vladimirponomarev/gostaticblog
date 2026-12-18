package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vladimirponomarev/gostaticblog/internal/build"
	"github.com/vladimirponomarev/gostaticblog/internal/config"
	"github.com/vladimirponomarev/gostaticblog/internal/scaffold"
)

// scaffoldBlog creates a Hello World blog and returns its directory.
func scaffoldBlog(t *testing.T) string {
	t.Helper()

	dir := filepath.Join(t.TempDir(), "blog")
	if _, err := scaffold.Init(dir, scaffold.Options{}); err != nil {
		t.Fatalf("scaffold blog: %v", err)
	}
	return dir
}

// testConfig points every path at the given blog directory.
func testConfig(dir string) *config.Config {
	return &config.Config{
		SiteTitle:    "My Blog",
		BaseURL:      "https://example.com",
		ContentDir:   filepath.Join(dir, "content"),
		TemplatesDir: filepath.Join(dir, "templates"),
		StaticDir:    filepath.Join(dir, "static"),
		OutputDir:    filepath.Join(dir, "output"),
	}
}

func writeSiteFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create dir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readOutputFile(t *testing.T, dir, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, "output", filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf("read output %s: %v", name, err)
	}
	return string(data)
}

// readTree reads every file under root into a map keyed by slash path.
func readTree(t *testing.T, root string) map[string][]byte {
	t.Helper()

	files := make(map[string][]byte)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	return files
}

// TestInitThemeCopyDoesNotChangeTheOutput guards the promise that ejecting the
// theme is invisible: a scaffold with copies in templates/ and static/ has to
// render byte for byte like a scaffold that uses the embedded theme.
func TestInitThemeCopyDoesNotChangeTheOutput(t *testing.T) {
	embedded := filepath.Join(t.TempDir(), "embedded")
	if _, err := scaffold.Init(embedded, scaffold.Options{NoTheme: true}); err != nil {
		t.Fatalf("scaffold embedded: %v", err)
	}
	ejected := filepath.Join(t.TempDir(), "ejected")
	if _, err := scaffold.Init(ejected, scaffold.Options{}); err != nil {
		t.Fatalf("scaffold ejected: %v", err)
	}

	for _, dir := range []string{embedded, ejected} {
		if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
			t.Fatalf("build.Site(%s): %v", dir, err)
		}
	}

	want := readTree(t, filepath.Join(embedded, "output"))
	got := readTree(t, filepath.Join(ejected, "output"))
	if len(got) != len(want) {
		t.Errorf("ejected build wrote %d files, embedded build wrote %d", len(got), len(want))
	}
	for name, data := range want {
		other, ok := got[name]
		if !ok {
			t.Errorf("ejected build is missing %s", name)
			continue
		}
		if !bytes.Equal(data, other) {
			t.Errorf("%s differs between the embedded and ejected builds", name)
		}
	}
}

func TestBuildScaffoldedSite(t *testing.T) {
	dir := scaffoldBlog(t)

	result, err := build.Site(testConfig(dir), build.DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	if result.Posts != 7 || result.Pages != 1 || result.Assets != 5 || result.Pagination != 2 {
		t.Errorf("build result = %+v, want 7 posts, 1 page, 5 assets, 2 pagination pages", result)
	}

	index := readOutputFile(t, dir, "index.html")
	for _, want := range []string{
		"Hello, world",
		"href=/posts/hello-world.html",
		"The first post on a brand-new blog.",
		"<time class=post-date",
		"href=/style.css",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("index.html missing %q:\n%s", want, index)
		}
	}

	post := readOutputFile(t, dir, "posts/hello-world.html")
	for _, want := range []string{"This is the first post", "href=/style.css", "src=/app.js"} {
		if !strings.Contains(post, want) {
			t.Errorf("posts/hello-world.html missing %q:\n%s", want, post)
		}
	}

	// The scaffolded front matter post carries an updated date, so the default
	// theme demonstrates both timestamps on a fresh project.
	frontMatter := readOutputFile(t, dir, "posts/front-matter.html")
	for _, want := range []string{"class=post-updated", "datetime=2020-01-07", "Updated January 7, 2020"} {
		if !strings.Contains(frontMatter, want) {
			t.Errorf("posts/front-matter.html missing %q:\n%s", want, frontMatter)
		}
	}

	about := readOutputFile(t, dir, "about.html")
	for _, want := range []string{"About", "class=page-content"} {
		if !strings.Contains(about, want) {
			t.Errorf("about.html missing %q:\n%s", want, about)
		}
	}

	css := readOutputFile(t, dir, "style.css")
	if !strings.Contains(css, ".post-list") || strings.Contains(css, "\n  ") {
		t.Errorf("style.css does not look minified:\n%s", css)
	}

	js := readOutputFile(t, dir, "app.js")
	if !strings.Contains(js, "getElementById") {
		t.Errorf("app.js missing the default script:\n%s", js)
	}
}

func TestBuildExcludesDrafts(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "draft.md"),
		"---\ntitle: Draft Post\ndate: 2024-03-01\nslug: draft-post\ndraft: true\n---\nHidden\n")

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "output", "posts", "draft-post.html")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("draft page stat error = %v, want fs.ErrNotExist", err)
	}
	if index := readOutputFile(t, dir, "index.html"); strings.Contains(index, "Draft Post") {
		t.Errorf("draft leaked into index.html:\n%s", index)
	}
}

func TestBuildHonoursUserOverrides(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "templates", "post.html"),
		`{{define "content"}}<p id="user-post">{{.Page.Title}}</p>{{end}}`)
	writeSiteFile(t, filepath.Join(dir, "static", "style.css"), "body { background: #000; }\n")
	writeSiteFile(t, filepath.Join(dir, "static", "logo.svg"), "<svg></svg>")

	result, err := build.Site(testConfig(dir), build.DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	if result.Assets != 6 {
		t.Errorf("assets = %d, want 6", result.Assets)
	}

	post := readOutputFile(t, dir, "posts/hello-world.html")
	if !strings.Contains(post, `<p id=user-post>Hello, world</p>`) {
		t.Errorf("user post.html was not used:\n%s", post)
	}
	if index := readOutputFile(t, dir, "index.html"); !strings.Contains(index, "class=post-list") {
		t.Errorf("index.html should still come from the default theme:\n%s", index)
	}
	if about := readOutputFile(t, dir, "about.html"); !strings.Contains(about, "class=page-content") {
		t.Errorf("about.html should still come from the default theme:\n%s", about)
	}

	if css := readOutputFile(t, dir, "style.css"); !strings.Contains(css, "background:#000") {
		t.Errorf("user style.css was not copied: %q", css)
	}
	if js := readOutputFile(t, dir, "app.js"); !strings.Contains(js, "getElementById") {
		t.Errorf("default app.js is missing: %q", js)
	}
	if svg := readOutputFile(t, dir, "logo.svg"); svg != "<svg></svg>" {
		t.Errorf("logo.svg = %q, want a byte-for-byte copy", svg)
	}
}

func TestBuildReplacesStaleOutput(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "output", "stale.html"), "old build")

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "output", "stale.html")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stale.html stat error = %v, want fs.ErrNotExist", err)
	}
}

func TestBuildRejectsInvalidFrontMatter(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "broken.md"), "---\ntitle: [oops\n---\nBody\n")

	_, err := build.Site(testConfig(dir), build.DefaultOptions())
	if err == nil {
		t.Fatal("expected an error for broken front matter")
	}
	if !strings.Contains(err.Error(), "broken.md") {
		t.Errorf("error = %v, want it to name the broken file", err)
	}
}

func TestBuildWorksWithoutTemplatesAndStatic(t *testing.T) {
	dir := t.TempDir()
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "hello.md"), "---\ntitle: Hello\ndate: 2024-01-01\n---\nHi\n")
	writeSiteFile(t, filepath.Join(dir, "content", "pages", "about.md"), "---\ntitle: About\n---\nAbout\n")

	result, err := build.Site(testConfig(dir), build.DefaultOptions())
	if err != nil {
		t.Fatalf("build.Site: %v", err)
	}
	if result.Posts != 1 || result.Pages != 1 || result.Assets != 5 {
		t.Errorf("build result = %+v", result)
	}
	for _, name := range []string{
		"index.html", "posts/hello.html", "about.html",
		"style.css", "app.js",
		"favicon.svg", "favicon.ico", "apple-touch-icon.png",
	} {
		if _, err := os.Stat(filepath.Join(dir, "output", filepath.FromSlash(name))); err != nil {
			t.Errorf("missing output %s: %v", name, err)
		}
	}
}

func TestRunBuildReportsPaginationPages(t *testing.T) {
	dir := scaffoldBlog(t)
	for i := 1; i <= 6; i++ {
		writeSiteFile(t, filepath.Join(dir, "content", "posts", fmt.Sprintf("extra-%d.md", i)),
			fmt.Sprintf("---\ntitle: \"Extra %d\"\ndate: 2024-01-%02d\nslug: extra-%d\n---\n\nBody.\n", i, i, i))
	}
	useDir(t, dir)

	var stdout, stderr strings.Builder
	if err := run([]string{"build"}, &stdout, &stderr); err != nil {
		t.Fatalf("run build: %v", err)
	}

	out := stdout.String()
	if want := "Built 13 post(s), 1 page(s), 5 asset(s), 3 pagination page(s) into ./output"; !strings.Contains(out, want) {
		t.Errorf("build output = %q, want it to contain %q", out, want)
	}
	for _, name := range []string{"posts/1.html", "posts/2.html", "posts/3.html"} {
		if _, err := os.Stat(filepath.Join(dir, "output", filepath.FromSlash(name))); err != nil {
			t.Errorf("missing output %s: %v", name, err)
		}
	}
}
