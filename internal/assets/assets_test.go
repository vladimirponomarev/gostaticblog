package assets

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestMinifyCSS(t *testing.T) {
	out, err := MinifyCSS([]byte("/* comment */\nbody {\n  color: red;\n}\n"))
	if err != nil {
		t.Fatalf("MinifyCSS: %v", err)
	}
	if got, want := string(out), "body{color:red}"; got != want {
		t.Errorf("MinifyCSS = %q, want %q", got, want)
	}
}

func TestMinifyJS(t *testing.T) {
	out, err := MinifyJS([]byte("// relative time\nconst year = 2024;\nconsole.log(year);\n"))
	if err != nil {
		t.Fatalf("MinifyJS: %v", err)
	}
	if strings.Contains(string(out), "relative time") {
		t.Errorf("MinifyJS kept the comment: %q", out)
	}
	if !strings.Contains(string(out), "console.log") {
		t.Errorf("MinifyJS dropped code: %q", out)
	}
}

func TestCopyMinifiesAndPreservesFiles(t *testing.T) {
	dst := t.TempDir()
	src := fstest.MapFS{
		"style.css":        {Data: []byte("body {\n  margin: 0;\n}\n")},
		"app.js":           {Data: []byte("// comment\nwindow.alert(\"hi\");\n")},
		"logo.svg":         {Data: []byte("<svg></svg>")},
		"nested/data.json": {Data: []byte("{ \"a\": 1 }")},
		".DS_Store":        {Data: []byte("junk")},
	}

	written, err := Copy(dst, src, Options{Minify: true})
	if err != nil {
		t.Fatalf("Copy: %v", err)
	}
	if len(written) != 4 {
		t.Errorf("Copy wrote %d files, want 4 (hidden files are skipped)", len(written))
	}

	readFile := func(name string) string {
		t.Helper()

		data, err := os.ReadFile(filepath.Join(dst, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return string(data)
	}

	if css := readFile("style.css"); css != "body{margin:0}" {
		t.Errorf("style.css = %q, want minified CSS", css)
	}
	if js := readFile("app.js"); strings.Contains(js, "comment") || !strings.Contains(js, "window.alert") {
		t.Errorf("app.js = %q, want minified JS", js)
	}
	if svg := readFile("logo.svg"); svg != "<svg></svg>" {
		t.Errorf("logo.svg = %q, want a byte-for-byte copy", svg)
	}
	if json := readFile("nested/data.json"); json != `{ "a": 1 }` {
		t.Errorf("nested/data.json = %q, want a byte-for-byte copy", json)
	}

	if _, err := os.Stat(filepath.Join(dst, ".DS_Store")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf(".DS_Store stat error = %v, want fs.ErrNotExist", err)
	}
}

func TestCopyKeepsSourcesWhenMinifyIsOff(t *testing.T) {
	dst := t.TempDir()
	src := fstest.MapFS{
		"style.css": {Data: []byte("body {\n  margin: 0;\n}\n")},
		"page.html": {Data: []byte("<!-- keep --><p class=\"x\"> hi </p>")},
	}

	if _, err := Copy(dst, src, Options{}); err != nil {
		t.Fatalf("Copy: %v", err)
	}

	for name, want := range map[string]string{
		"style.css": "body {\n  margin: 0;\n}\n",
		"page.html": "<!-- keep --><p class=\"x\"> hi </p>",
	} {
		data, err := os.ReadFile(filepath.Join(dst, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if string(data) != want {
			t.Errorf("%s = %q, want the original %q", name, data, want)
		}
	}
}

func TestCopyReportsFileSizes(t *testing.T) {
	dst := t.TempDir()
	src := fstest.MapFS{
		"style.css":   {Data: []byte("body {\n  margin: 0;\n}\n")},
		"favicon.ico": {Data: []byte{0, 0, 1, 0}},
	}

	written, err := Copy(dst, src, Options{Minify: true})
	if err != nil {
		t.Fatalf("Copy: %v", err)
	}

	byPath := make(map[string]File, len(written))
	for _, file := range written {
		byPath[file.Path] = file
	}

	css, ok := byPath["style.css"]
	if !ok {
		t.Fatalf("style.css missing from %v", written)
	}
	if css.Original != int64(len("body {\n  margin: 0;\n}\n")) || css.Minified >= css.Original {
		t.Errorf("style.css stats = %+v, want a smaller minified size", css)
	}
	ico, ok := byPath["favicon.ico"]
	if !ok {
		t.Fatalf("favicon.ico missing from %v", written)
	}
	if ico.Original != ico.Minified || ico.Original != 4 {
		t.Errorf("favicon.ico stats = %+v, want Original == Minified == 4", ico)
	}
}

func TestCopyHTMLIsMinified(t *testing.T) {
	dst := t.TempDir()
	src := fstest.MapFS{
		"extra/page.html": {Data: []byte("<html>\n<body>\n<!-- drop me -->\n<p class=\"a\">Hi</p>\n</body>\n</html>\n")},
	}

	if _, err := Copy(dst, src, Options{Minify: true}); err != nil {
		t.Fatalf("Copy: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dst, "extra", "page.html"))
	if err != nil {
		t.Fatalf("read page.html: %v", err)
	}
	if strings.Contains(string(data), "drop me") {
		t.Errorf("page.html = %q, want the comment removed", data)
	}
	if strings.Contains(string(data), "\n") {
		t.Errorf("page.html = %q, want the whitespace collapsed", data)
	}
}

func TestCopyCreatesDestination(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "deep", "output")

	if _, err := Copy(dst, fstest.MapFS{"a.txt": {Data: []byte("a")}}, Options{}); err != nil {
		t.Fatalf("Copy: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "a.txt")); err != nil {
		t.Errorf("a.txt not written: %v", err)
	}
}
