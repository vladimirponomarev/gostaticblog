package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vladimirponomarev/gostaticblog/internal/build"
)

func TestRunBuildNoMinify(t *testing.T) {
	dir := scaffoldBlog(t)
	useDir(t, dir)

	var stdout, stderr strings.Builder
	if err := run([]string{"build", "--no-minify"}, &stdout, &stderr); err != nil {
		t.Fatalf("run build: %v", err)
	}

	index := readOutputFile(t, dir, "index.html")
	if !strings.Contains(index, `href="/style.css"`) || !strings.Contains(index, "\n") {
		t.Errorf("index.html looks minified:\n%s", index)
	}
	if css := readOutputFile(t, dir, "style.css"); !strings.Contains(css, "\n  ") {
		t.Errorf("style.css looks minified:\n%s", css)
	}

	// Pre-compression is independent from minification and still runs.
	gz := gunzipFile(t, filepath.Join(dir, "output", "index.html.gz"))
	if string(gz) != index {
		t.Error("index.html.gz does not match the unminified index.html")
	}
}

func TestRunBuildNoPrecompress(t *testing.T) {
	dir := scaffoldBlog(t)
	useDir(t, dir)

	var stdout, stderr strings.Builder
	if err := run([]string{"build", "--no-precompress"}, &stdout, &stderr); err != nil {
		t.Fatalf("run build: %v", err)
	}

	if names := compressedFiles(t, filepath.Join(dir, "output")); len(names) != 0 {
		t.Errorf("unexpected pre-compressed files: %v", names)
	}
	if index := readOutputFile(t, dir, "index.html"); strings.Contains(index, `href="/style.css"`) {
		t.Errorf("index.html should still be minified:\n%s", index)
	}
}

func TestRunBuildPrecompressAlgosGzipOnly(t *testing.T) {
	dir := scaffoldBlog(t)
	useDir(t, dir)

	var stdout, stderr strings.Builder
	if err := run([]string{"build", "--precompress-algos=gzip"}, &stdout, &stderr); err != nil {
		t.Fatalf("run build: %v", err)
	}

	names := compressedFiles(t, filepath.Join(dir, "output"))
	if len(names) == 0 {
		t.Fatal("no pre-compressed files were written")
	}
	for _, name := range names {
		if !strings.HasSuffix(name, ".gz") {
			t.Errorf("unexpected file %s, want gzip only", name)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "output", "index.html.gz")); err != nil {
		t.Errorf("index.html.gz missing: %v", err)
	}
}

func TestRunBuildRejectsUnknownAlgo(t *testing.T) {
	dir := scaffoldBlog(t)
	useDir(t, dir)

	var stdout, stderr strings.Builder
	err := run([]string{"build", "--precompress-algos=gzip,zstd"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected an error for an unknown algorithm")
	}
	if !strings.Contains(err.Error(), "unknown compression algorithm") {
		t.Errorf("error = %v, want it to name the unknown algorithm", err)
	}
}

func TestRunBuildReport(t *testing.T) {
	dir := scaffoldBlog(t)
	useDir(t, dir)

	var stdout, stderr strings.Builder
	if err := run([]string{"build", "--report"}, &stdout, &stderr); err != nil {
		t.Fatalf("run build: %v", err)
	}

	out := stdout.String()
	for _, want := range []string{
		"Built 7 post(s), 1 page(s), 5 asset(s), 2 pagination page(s)",
		"Compression report",
		"FILE",
		"ORIGINAL",
		"MINIFIED",
		"GZIP",
		"BROTLI",
		"index.html",
		"posts/hello-world.html",
		"style.css",
		"TOTAL",
		"%",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report missing %q:\n%s", want, out)
		}
	}
}

func TestRunBuildPageSizeFlag(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "second.md"),
		"---\ntitle: \"Second\"\ndate: 2024-01-02\nslug: second\n---\n\nBody.\n")
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "third.md"),
		"---\ntitle: \"Third\"\ndate: 2024-01-03\nslug: third\n---\n\nBody.\n")
	useDir(t, dir)

	var stdout, stderr strings.Builder
	if err := run([]string{"build", "--page-size=2"}, &stdout, &stderr); err != nil {
		t.Fatalf("run build: %v", err)
	}

	if out := stdout.String(); !strings.Contains(out, "5 pagination page(s)") {
		t.Errorf("build output = %q, want it to report 5 pagination pages", out)
	}
	for _, name := range []string{"posts/1.html", "posts/2.html", "posts/5.html"} {
		if _, err := os.Stat(filepath.Join(dir, "output", filepath.FromSlash(name))); err != nil {
			t.Errorf("missing output %s: %v", name, err)
		}
	}
}

func TestRunBuildPageSizeFlagOverridesConfig(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "content", "posts", "second.md"),
		"---\ntitle: \"Second\"\ndate: 2024-01-02\nslug: second\n---\n\nBody.\n")

	configPath := filepath.Join(dir, "config.yaml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read config.yaml: %v", err)
	}
	writeSiteFile(t, configPath, string(data)+"\npagination:\n  pageSize: 1\n")
	useDir(t, dir)

	var stdout, stderr strings.Builder
	if err := run([]string{"build"}, &stdout, &stderr); err != nil {
		t.Fatalf("run build: %v", err)
	}
	if out := stdout.String(); !strings.Contains(out, "8 pagination page(s)") {
		t.Errorf("config pageSize=1 output = %q, want 8 pagination pages", out)
	}

	stdout.Reset()
	stderr.Reset()
	if err := run([]string{"build", "--page-size=0"}, &stdout, &stderr); err != nil {
		t.Fatalf("run build --page-size=0: %v", err)
	}
	if out := stdout.String(); strings.Contains(out, "pagination page(s)") {
		t.Errorf("--page-size=0 output = %q, want no pagination pages", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "output", "posts", "1.html")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("posts/1.html should not exist with --page-size=0: %v", err)
	}
}

func TestRunBuildPageSizeFlagRejectsNegative(t *testing.T) {
	dir := scaffoldBlog(t)
	useDir(t, dir)

	var stdout, stderr strings.Builder
	err := run([]string{"build", "--page-size=-1"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected an error for a negative page size")
	}
	if !strings.Contains(err.Error(), "pagination.pageSize must not be negative") {
		t.Errorf("error = %v, want it to mention pagination.pageSize", err)
	}
}

func TestBuildNamesPageThatFailsMinification(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "templates", "base.html"), `{{define "base"}}<!DOCTYPE html>
<html><head><title>{{.Site.Title}}</title></head>
<body>{{block "content" .}}{{end}}<script>var broken = ;</script></body>
</html>{{end}}`)

	// Without minification the broken inline script is written as-is.
	if _, err := build.Site(testConfig(dir), build.Options{}); err != nil {
		t.Fatalf("build.Site without minification: %v", err)
	}

	_, err := build.Site(testConfig(dir), build.DefaultOptions())
	if err == nil {
		t.Fatal("expected an error for the invalid inline script")
	}
	if !strings.Contains(err.Error(), "index.html") {
		t.Errorf("error = %v, want it to name the page", err)
	}
	if !strings.Contains(err.Error(), "minify") {
		t.Errorf("error = %v, want it to mention minification", err)
	}
}
