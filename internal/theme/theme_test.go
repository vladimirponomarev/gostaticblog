package theme

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeThemeFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create dir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestDefaultThemeIsComplete(t *testing.T) {
	templates := DefaultTemplates()
	for _, name := range []string{"base.html", "index.html", "post.html", "page.html"} {
		data, err := fs.ReadFile(templates, name)
		if err != nil {
			t.Errorf("missing template %s: %v", name, err)
			continue
		}
		if len(data) == 0 {
			t.Errorf("template %s is empty", name)
		}
	}

	base, err := fs.ReadFile(templates, "base.html")
	if err != nil {
		t.Fatalf("read base.html: %v", err)
	}
	for _, want := range []string{`{{block "content" .}}`, `style.css`, `app.js`} {
		if !strings.Contains(string(base), want) {
			t.Errorf("base.html does not reference %q", want)
		}
	}

	static := DefaultStatic()
	for _, name := range []string{"style.css", "app.js"} {
		if _, err := fs.ReadFile(static, name); err != nil {
			t.Errorf("missing static file %s: %v", name, err)
		}
	}

	appJS, err := fs.ReadFile(static, "app.js")
	if err != nil {
		t.Fatalf("read app.js: %v", err)
	}
	if !strings.Contains(string(appJS), "getElementById") {
		t.Error("app.js does not look like the expected script")
	}
}

func TestResolveTemplatesOverridesOnlyGivenFile(t *testing.T) {
	userDir := t.TempDir()
	custom := `{{define "content"}}<p id="user-post">custom</p>{{end}}`
	writeThemeFile(t, filepath.Join(userDir, "post.html"), custom)

	fsys, err := ResolveTemplates(userDir)
	if err != nil {
		t.Fatalf("ResolveTemplates: %v", err)
	}

	got, err := fs.ReadFile(fsys, "post.html")
	if err != nil {
		t.Fatalf("read user post.html: %v", err)
	}
	if string(got) != custom {
		t.Errorf("post.html = %q, want the user override", got)
	}

	defaultIndex, err := fs.ReadFile(DefaultTemplates(), "index.html")
	if err != nil {
		t.Fatalf("read default index.html: %v", err)
	}
	gotIndex, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		t.Fatalf("read merged index.html: %v", err)
	}
	if string(gotIndex) != string(defaultIndex) {
		t.Error("index.html was changed by a post.html override")
	}

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if strings.Join(names, ",") != "404.html,base.html,index.html,page.html,post.html" {
		t.Errorf("merged templates = %v", names)
	}
}

func TestResolveTemplatesFallsBackWhenDirMissing(t *testing.T) {
	fsys, err := ResolveTemplates(filepath.Join(t.TempDir(), "missing"))
	if err != nil {
		t.Fatalf("ResolveTemplates: %v", err)
	}

	got, err := fs.ReadFile(fsys, "post.html")
	if err != nil {
		t.Fatalf("read post.html: %v", err)
	}
	want, err := fs.ReadFile(DefaultTemplates(), "post.html")
	if err != nil {
		t.Fatalf("read default post.html: %v", err)
	}
	if string(got) != string(want) {
		t.Error("missing user directory did not fall back to the default theme")
	}
}

func TestResolveTemplatesEmptyDirUsesDefault(t *testing.T) {
	fsys, err := ResolveTemplates(t.TempDir())
	if err != nil {
		t.Fatalf("ResolveTemplates: %v", err)
	}

	got, err := fs.ReadFile(fsys, "base.html")
	if err != nil {
		t.Fatalf("read base.html: %v", err)
	}
	want, err := fs.ReadFile(DefaultTemplates(), "base.html")
	if err != nil {
		t.Fatalf("read default base.html: %v", err)
	}
	if string(got) != string(want) {
		t.Error("empty user directory did not fall back to the default theme")
	}
}

func TestResolveTemplatesRejectsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "templates")
	writeThemeFile(t, path, "not a directory")

	if _, err := ResolveTemplates(path); err == nil {
		t.Fatal("expected an error when the templates path is a file")
	}
}

func TestResolveStaticOverridesOnlyGivenFile(t *testing.T) {
	userDir := t.TempDir()
	customCSS := "body { background: #000; }\n"
	writeThemeFile(t, filepath.Join(userDir, "style.css"), customCSS)

	fsys, err := ResolveStatic(userDir)
	if err != nil {
		t.Fatalf("ResolveStatic: %v", err)
	}

	gotCSS, err := fs.ReadFile(fsys, "style.css")
	if err != nil {
		t.Fatalf("read style.css: %v", err)
	}
	if string(gotCSS) != customCSS {
		t.Errorf("style.css = %q, want the user override", gotCSS)
	}

	gotJS, err := fs.ReadFile(fsys, "app.js")
	if err != nil {
		t.Fatalf("read app.js: %v", err)
	}
	wantJS, err := fs.ReadFile(DefaultStatic(), "app.js")
	if err != nil {
		t.Fatalf("read default app.js: %v", err)
	}
	if string(gotJS) != string(wantJS) {
		t.Error("app.js should still come from the default theme")
	}
}
