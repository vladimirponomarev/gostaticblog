package precompress

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsCompressible(t *testing.T) {
	for _, name := range []string{
		"index.html", "style.css", "app.js", "favicon.svg",
		"sitemap.xml", "robots.txt", "data.json", "app.js.map",
	} {
		if !IsCompressible(name) {
			t.Errorf("IsCompressible(%q) = false, want true", name)
		}
	}

	for _, name := range []string{
		"favicon.ico", "logo.png", "photo.jpg", "image.webp",
		"font.woff2", "old.gz", "old.br",
	} {
		if IsCompressible(name) {
			t.Errorf("IsCompressible(%q) = true, want false", name)
		}
	}
}

func TestDirSkipsBinaryFilesAndIsIdempotent(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "index.html"), strings.Repeat("<p>hello</p>", 20))
	writeFile(t, filepath.Join(root, "style.css"), strings.Repeat("body{margin:0}", 20))
	writeFile(t, filepath.Join(root, "posts", "one.html"), strings.Repeat("<p>one</p>", 20))
	writeFile(t, filepath.Join(root, "favicon.ico"), "\x00\x00\x01\x00binary")
	writeFile(t, filepath.Join(root, "logo.png"), "\x89PNG binary")

	sizes, err := Dir(root, Algorithms())
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}
	want := []string{"index.html", "posts/one.html", "style.css"}
	if len(sizes) != len(want) {
		t.Fatalf("Dir compressed %d files, want %d: %v", len(sizes), len(want), sizes)
	}
	for _, name := range want {
		if sizes[name].Gzip == 0 || sizes[name].Brotli == 0 {
			t.Errorf("%s sizes = %+v, want both algorithms applied", name, sizes[name])
		}
	}

	for _, name := range []string{
		"favicon.ico.gz", "favicon.ico.br",
		"logo.png.gz", "logo.png.br",
		"index.html.gz.gz", "index.html.br.br",
	} {
		if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Errorf("unexpected file %s: %v", name, err)
		}
	}

	// A second pass must not change anything: the .gz/.br files are skipped
	// because they are not compressible extensions.
	first, err := os.ReadFile(filepath.Join(root, "index.html.gz"))
	if err != nil {
		t.Fatalf("read .gz: %v", err)
	}
	if _, err := Dir(root, Algorithms()); err != nil {
		t.Fatalf("second Dir: %v", err)
	}
	second, err := os.ReadFile(filepath.Join(root, "index.html.gz"))
	if err != nil {
		t.Fatalf("read .gz: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Error("index.html.gz changed between runs")
	}
}

func TestDirWithoutAlgorithmsWritesNothing(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "index.html"), "<p>hello</p>")

	sizes, err := Dir(root, nil)
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}
	if len(sizes) != 0 {
		t.Errorf("sizes = %v, want none", sizes)
	}
	if _, err := os.Stat(filepath.Join(root, "index.html.gz")); !os.IsNotExist(err) {
		t.Errorf("unexpected .gz file: %v", err)
	}
}

func TestParseAlgos(t *testing.T) {
	tests := []struct {
		value string
		want  []Algo
	}{
		{value: "", want: nil},
		{value: "   ", want: nil},
		{value: "gzip", want: []Algo{Gzip}},
		{value: "gzip,br", want: []Algo{Gzip, Brotli}},
		{value: " br , gzip ", want: []Algo{Brotli, Gzip}},
		{value: "gzip,gzip,br", want: []Algo{Gzip, Brotli}},
	}

	for _, tt := range tests {
		got, err := ParseAlgos(tt.value)
		if err != nil {
			t.Fatalf("ParseAlgos(%q): %v", tt.value, err)
		}
		if len(got) != len(tt.want) {
			t.Fatalf("ParseAlgos(%q) = %v, want %v", tt.value, got, tt.want)
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("ParseAlgos(%q) = %v, want %v", tt.value, got, tt.want)
			}
		}
	}

	if _, err := ParseAlgos("zstd"); err == nil {
		t.Error("expected an error for an unknown algorithm")
	}
}
