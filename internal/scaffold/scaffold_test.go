package scaffold

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vladimirponomarev/gostaticblog/internal/config"
	"github.com/vladimirponomarev/gostaticblog/internal/content"
	"github.com/vladimirponomarev/gostaticblog/internal/theme"
)

func TestInitCreatesHelloWorldProject(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-blog")

	created, err := Init(dir, Options{})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}

	want := []string{
		"config.yaml",
		"content/posts/hello-world.md", "content/posts/markdown-basics.md", "content/posts/front-matter.md",
		"content/posts/code-blocks.md", "content/posts/templates-and-layouts.md",
		"content/posts/drafts-and-publishing.md", "content/posts/feed-sitemap-and-404.md",
		"content/pages/about.md", ".gitignore", "README.md",
		"templates/404.html", "templates/base.html", "templates/index.html", "templates/page.html", "templates/post.html",
		"static/app.js", "static/apple-touch-icon.png", "static/favicon.ico", "static/favicon.svg", "static/style.css",
	}
	if len(created) != len(want) {
		t.Fatalf("Init created %d files, want %d: %v", len(created), len(want), created)
	}
	for _, name := range want {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			t.Errorf("missing %s: %v", name, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("%s is empty", name)
		}
	}

	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	for _, section := range []string{
		"## Как менять тему",
		"templates/base.html",
		"--no-theme",
		"## Сжатие и favicon",
		"## Как заменить favicon",
		"--no-precompress",
		"## Лента (Atom 1.0)",
		"## SEO и соцсети",
		"## Канонические URL",
		"## Пагинация",
		"sitemap.xml",
		"robots.txt",
		"## Страница 404",
	} {
		if !strings.Contains(string(readme), section) {
			t.Errorf("README.md is missing %q", section)
		}
	}

	configText, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatalf("read config.yaml: %v", err)
	}
	for _, key := range []string{"# seo:", "# notFound:", "#   image:", "#   twitter:", "# urls:", "#   extensionless:", "# pagination:", "#   pageSize:"} {
		if !strings.Contains(string(configText), key) {
			t.Errorf("config.yaml is missing the documented %q section", key)
		}
	}

	cfg, err := config.Load(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatalf("load generated config: %v", err)
	}
	if cfg.SiteTitle != "My Blog" || cfg.BaseURL != "https://example.com" {
		t.Errorf("unexpected generated config: %+v", cfg)
	}

	posts, err := content.LoadPosts(filepath.Join(dir, "content", "posts"))
	if err != nil {
		t.Fatalf("load generated posts: %v", err)
	}
	// Seven posts cross the default pagination.pageSize of 6, so the default
	// project renders the pagination navigation without any edits.
	wantSlugs := []string{
		"hello-world", "markdown-basics", "front-matter", "code-blocks",
		"templates-and-layouts", "drafts-and-publishing", "feed-sitemap-and-404",
	}
	if len(posts) != len(wantSlugs) {
		t.Fatalf("generated %d posts, want %d", len(posts), len(wantSlugs))
	}
	for i, slug := range wantSlugs {
		if posts[i].Slug != slug {
			t.Errorf("posts[%d].Slug = %q, want %q", i, posts[i].Slug, slug)
		}
		if posts[i].Draft {
			t.Errorf("generated post %q is a draft", slug)
		}
	}
	if posts[0].Slug != "hello-world" {
		t.Errorf("newest generated post = %q, want hello-world", posts[0].Slug)
	}
	if posts[0].Date.IsZero() {
		t.Error("generated post has no date")
	}
	if !strings.Contains(posts[0].HTML, "This is the first post") {
		t.Errorf("generated post body = %q", posts[0].HTML)
	}
	if got := strings.Join(posts[0].Tags, ","); got != "go,static site" {
		t.Errorf("generated hello-world tags = %q, want the comma-separated tags [go static site]", got)
	}

	pages, err := content.LoadPages(filepath.Join(dir, "content", "pages"))
	if err != nil {
		t.Fatalf("load generated pages: %v", err)
	}
	if len(pages) != 1 || pages[0].Slug != "about" {
		t.Errorf("unexpected generated pages: %+v", pages)
	}

	gitignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("read .gitignore: %v", err)
	}
	if !strings.Contains(string(gitignore), "output/") {
		t.Errorf(".gitignore = %q, want output/ to be ignored", gitignore)
	}
}

// TestInitCopiesTheEmbeddedThemeByteForByte makes sure the scaffolded copies
// are exactly what the build would otherwise take from the binary.
func TestInitCopiesTheEmbeddedThemeByteForByte(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir, Options{}); err != nil {
		t.Fatalf("Init: %v", err)
	}

	for _, source := range []struct {
		dir  string
		fsys fs.FS
	}{
		{"templates", theme.DefaultTemplates()},
		{"static", theme.DefaultStatic()},
	} {
		err := fs.WalkDir(source.fsys, ".", func(name string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			want, err := fs.ReadFile(source.fsys, name)
			if err != nil {
				return err
			}
			got, err := os.ReadFile(filepath.Join(dir, source.dir, filepath.FromSlash(name)))
			if err != nil {
				t.Errorf("missing %s/%s: %v", source.dir, name, err)
				return nil
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s/%s differs from the embedded theme", source.dir, name)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk embedded %s: %v", source.dir, err)
		}
	}
}

func TestInitNoThemeLeavesProjectOnEmbeddedTheme(t *testing.T) {
	dir := t.TempDir()

	created, err := Init(dir, Options{NoTheme: true})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if len(created) != 11 {
		t.Errorf("Init(NoTheme) created %d files, want 11: %v", len(created), created)
	}
	for _, name := range []string{"templates", "static"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s should not exist with NoTheme: %v", name, err)
		}
	}
}

// TestInitConflictLeavesProjectUntouched documents that the existence check
// runs over every target before the first byte is written.
func TestInitConflictLeavesProjectUntouched(t *testing.T) {
	dir := t.TempDir()
	conflict := filepath.Join(dir, "static", "favicon.svg")
	if err := os.MkdirAll(filepath.Dir(conflict), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(conflict, []byte("mine"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if _, err := Init(dir, Options{}); err == nil {
		t.Fatal("expected a conflict error")
	}
	if _, err := os.Stat(filepath.Join(dir, "config.yaml")); !os.IsNotExist(err) {
		t.Errorf("config.yaml was written despite the conflict: %v", err)
	}
	kept, err := os.ReadFile(conflict)
	if err != nil {
		t.Fatalf("read existing favicon: %v", err)
	}
	if string(kept) != "mine" {
		t.Errorf("existing file was changed to %q", kept)
	}
}

func TestInitRefusesToOverwrite(t *testing.T) {
	dir := t.TempDir()

	if _, err := Init(dir, Options{}); err != nil {
		t.Fatalf("first Init: %v", err)
	}
	if _, err := Init(dir, Options{}); err == nil {
		t.Fatal("expected an error when the project already exists")
	}
}

func TestInitIntoExistingEmptyDir(t *testing.T) {
	dir := t.TempDir()

	if _, err := Init(dir, Options{}); err != nil {
		t.Fatalf("Init into an empty existing directory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.yaml")); err != nil {
		t.Errorf("config.yaml not created: %v", err)
	}
}

func TestInitDefaultsToCurrentDirectory(t *testing.T) {
	dir := t.TempDir()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previous); err != nil {
			t.Fatalf("restore working directory: %v", err)
		}
	})

	if _, err := Init("", Options{}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "content", "posts", "hello-world.md")); err != nil {
		t.Errorf("hello-world.md not created: %v", err)
	}
}
