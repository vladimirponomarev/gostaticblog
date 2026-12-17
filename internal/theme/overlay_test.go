package theme

import (
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestOverlayReadFilePrefersPrimary(t *testing.T) {
	primary := fstest.MapFS{"post.html": {Data: []byte("user")}}
	fallback := fstest.MapFS{"post.html": {Data: []byte("default")}}

	fsys := newOverlay(primary, fallback)
	got, err := fs.ReadFile(fsys, "post.html")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != "user" {
		t.Errorf("ReadFile = %q, want %q", got, "user")
	}
}

func TestOverlayOpen(t *testing.T) {
	primary := fstest.MapFS{"post.html": {Data: []byte("user")}}
	fallback := fstest.MapFS{
		"post.html":  {Data: []byte("default")},
		"index.html": {Data: []byte("index")},
	}
	fsys := newOverlay(primary, fallback)

	tests := []struct {
		name string
		want string
	}{
		{name: "post.html", want: "user"},   // present in both: the primary wins
		{name: "index.html", want: "index"}, // missing from the primary: the fallback serves it
	}
	for _, test := range tests {
		file, err := fsys.Open(test.name)
		if err != nil {
			t.Fatalf("Open(%q): %v", test.name, err)
		}
		got, err := io.ReadAll(file)
		if err != nil {
			t.Fatalf("read %q: %v", test.name, err)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("close %q: %v", test.name, err)
		}
		if string(got) != test.want {
			t.Errorf("Open(%q) = %q, want %q", test.name, got, test.want)
		}
	}

	if _, err := fsys.Open("missing.html"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open(missing.html) error = %v, want fs.ErrNotExist", err)
	}
}

func TestOverlayReadDirMergesAndDedupes(t *testing.T) {
	primary := fstest.MapFS{
		"post.html": {Data: []byte("user")},
		"extra.css": {Data: []byte("body{}")},
	}
	fallback := fstest.MapFS{
		"post.html":  {Data: []byte("default")},
		"index.html": {Data: []byte("index")},
	}

	entries, err := fs.ReadDir(newOverlay(primary, fallback), ".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if got, want := strings.Join(names, ","), "extra.css,index.html,post.html"; got != want {
		t.Errorf("entries = %q, want %q", got, want)
	}
}

func TestReadFileFallsBack(t *testing.T) {
	fallback := fstest.MapFS{"a.txt": {Data: []byte("fallback")}}

	got, err := readFile(nil, fallback, "a.txt")
	if err != nil {
		t.Fatalf("readFile: %v", err)
	}
	if string(got) != "fallback" {
		t.Errorf("readFile = %q", got)
	}

	if _, err := readFile(fstest.MapFS{}, fallback, "missing.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("readFile error = %v, want fs.ErrNotExist", err)
	}
}

func TestOverlayStatFallsBack(t *testing.T) {
	fallback := fstest.MapFS{"a.txt": {Data: []byte("fallback")}}

	info, err := fs.Stat(newOverlay(fstest.MapFS{}, fallback), "a.txt")
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Name() != "a.txt" {
		t.Errorf("info.Name() = %q", info.Name())
	}
}
