package main

import (
	"github.com/vladimirponomarev/gostaticblog/internal/build"

	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andybalholm/brotli"
	"golang.org/x/net/html"
)

// useDir makes dir the working directory for the rest of the test, because
// config paths are resolved relative to it.
func useDir(t *testing.T, dir string) {
	t.Helper()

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
}

func gunzipFile(t *testing.T, path string) []byte {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer file.Close()

	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatalf("gzip reader for %s: %v", path, err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func brotliFile(t *testing.T, path string) []byte {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer file.Close()

	data, err := io.ReadAll(brotli.NewReader(file))
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

// snapshot maps every regular file under root to its content hash.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()

	// os.DirFS reports names relative to root in slash form, so no path joins
	// are needed inside the walk.
	fsys := os.DirFS(root)
	files := make(map[string]string)
	err := fs.WalkDir(fsys, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		files[name] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot %s: %v", root, err)
	}
	return files
}

// compressedFiles lists every .gz/.br file under root.
func compressedFiles(t *testing.T, root string) []string {
	t.Helper()

	var names []string
	err := fs.WalkDir(os.DirFS(root), ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		switch {
		case entry.IsDir():
		case strings.HasSuffix(name, ".gz"), strings.HasSuffix(name, ".br"):
			names = append(names, name)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	slices.Sort(names)
	return names
}

func TestBuildPrecompressesTextFiles(t *testing.T) {
	dir := scaffoldBlog(t)
	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	outputDir := filepath.Join(dir, "output")
	original, err := os.ReadFile(filepath.Join(outputDir, "index.html"))
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}

	if gz := gunzipFile(t, filepath.Join(outputDir, "index.html.gz")); !bytes.Equal(gz, original) {
		t.Error("index.html.gz does not decompress to index.html")
	}
	if br := brotliFile(t, filepath.Join(outputDir, "index.html.br")); !bytes.Equal(br, original) {
		t.Error("index.html.br does not decompress to index.html")
	}

	for _, name := range []string{"index.html.gz", "index.html.br"} {
		compressed, err := os.ReadFile(filepath.Join(outputDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if len(compressed) >= len(original) {
			t.Errorf("%s = %d bytes, want fewer than the %d byte original", name, len(compressed), len(original))
		}
	}

	// Every text file gets both variants; the favicons keep theirs because the
	// SVG is text and the ICO is binary.
	for _, name := range []string{
		"index.html.gz", "index.html.br",
		"about.html.gz", "about.html.br",
		"posts/hello-world.html.gz", "posts/hello-world.html.br",
		"style.css.gz", "style.css.br",
		"app.js.gz", "app.js.br",
		"favicon.svg.gz", "favicon.svg.br",
	} {
		if _, err := os.Stat(filepath.Join(outputDir, filepath.FromSlash(name))); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
}

// TestBuildNeverWritesVariantLargerThanOriginal guards the rule that a
// pre-compressed twin is only useful when it is smaller than the original.
func TestBuildNeverWritesVariantLargerThanOriginal(t *testing.T) {
	dir := scaffoldBlog(t)
	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	outputDir := filepath.Join(dir, "output")
	for _, name := range compressedFiles(t, outputDir) {
		plain := strings.TrimSuffix(strings.TrimSuffix(name, ".gz"), ".br")
		compressed, err := os.Stat(filepath.Join(outputDir, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("stat %s: %v", name, err)
		}
		original, err := os.Stat(filepath.Join(outputDir, filepath.FromSlash(plain)))
		if err != nil {
			t.Fatalf("stat %s: %v", plain, err)
		}
		if compressed.Size() >= original.Size() {
			t.Errorf("%s = %d bytes, want fewer than the %s original (%d bytes)", name, compressed.Size(), plain, original.Size())
		}
	}

	// robots.txt is 65 bytes, so the gzip header alone makes the twin bigger
	// and only brotli still wins.
	if _, err := os.Stat(filepath.Join(outputDir, "robots.txt.gz")); !os.IsNotExist(err) {
		t.Errorf("robots.txt.gz should be skipped: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outputDir, "robots.txt.br")); err != nil {
		t.Errorf("robots.txt.br missing: %v", err)
	}
}

func TestBuildPrecompressSkipsBinaryAssets(t *testing.T) {
	dir := scaffoldBlog(t)
	writeSiteFile(t, filepath.Join(dir, "static", "logo.png"), "\x89PNG\r\n\x1a\nbinary")

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("build.Site: %v", err)
	}

	for _, name := range []string{"favicon.ico.gz", "favicon.ico.br", "logo.png.gz", "logo.png.br"} {
		if _, err := os.Stat(filepath.Join(dir, "output", filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("unexpected compressed binary %s: %v", name, err)
		}
	}
}

func TestBuildIsIdempotent(t *testing.T) {
	dir := scaffoldBlog(t)

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("first build.Site: %v", err)
	}
	first := snapshot(t, filepath.Join(dir, "output"))

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("second build.Site: %v", err)
	}
	second := snapshot(t, filepath.Join(dir, "output"))

	if len(first) != len(second) {
		t.Fatalf("second build wrote %d files, first wrote %d", len(second), len(first))
	}
	for name, sum := range first {
		if second[name] != sum {
			t.Errorf("%s changed between builds", name)
		}
	}
}

func TestBuildMinifiedPageIsSmallerAndValid(t *testing.T) {
	dir := scaffoldBlog(t)

	if _, err := build.Site(testConfig(dir), build.Options{}); err != nil {
		t.Fatalf("unminified build.Site: %v", err)
	}
	plain := readOutputFile(t, dir, "posts/hello-world.html")

	if _, err := build.Site(testConfig(dir), build.DefaultOptions()); err != nil {
		t.Fatalf("minified build.Site: %v", err)
	}
	minified := readOutputFile(t, dir, "posts/hello-world.html")

	if len(minified) >= len(plain) {
		t.Errorf("minified post is %d bytes, want fewer than %d", len(minified), len(plain))
	}
	if _, err := html.Parse(strings.NewReader(minified)); err != nil {
		t.Errorf("minified post does not parse: %v", err)
	}
	if !strings.Contains(minified, "src=/app.js") {
		t.Errorf("minified post lost the script tag:\n%s", minified)
	}
}
