package precompress

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andybalholm/brotli"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create dir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func gunzip(t *testing.T, path string) string {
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
	return string(data)
}

func unBrotli(t *testing.T, path string) string {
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
	return string(data)
}

func TestFileWritesGzipAndBrotli(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	content := strings.Repeat(`<p class="post">Hello, compressed world!</p>`+"\n", 40)
	writeFile(t, path, content)

	sizes, err := File(path, Algorithms())
	if err != nil {
		t.Fatalf("File: %v", err)
	}
	if sizes.Gzip == 0 || sizes.Brotli == 0 {
		t.Fatalf("sizes = %+v, want both algorithms applied", sizes)
	}
	if sizes.Gzip >= int64(len(content)) || sizes.Brotli >= int64(len(content)) {
		t.Errorf("compressed sizes = %+v, want both smaller than %d bytes", sizes, len(content))
	}

	for name, size := range map[string]int64{"index.html.gz": sizes.Gzip, "index.html.br": sizes.Brotli} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("stat %s: %v", name, err)
		}
		if info.Size() != size {
			t.Errorf("%s is %d bytes, File reported %d", name, info.Size(), size)
		}
	}

	if got := gunzip(t, path+".gz"); got != content {
		t.Errorf("gunzip(.gz) = %q, want the original", got)
	}
	if got := unBrotli(t, path+".br"); got != content {
		t.Errorf("brotli(.br) = %q, want the original", got)
	}
}

func TestFileWritesOnlyRequestedAlgorithms(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "style.css")
	writeFile(t, path, strings.Repeat("body{margin:0}\n", 40))

	sizes, err := File(path, []Algo{Gzip})
	if err != nil {
		t.Fatalf("File: %v", err)
	}
	if sizes.Gzip == 0 {
		t.Errorf("sizes = %+v, want a gzip size", sizes)
	}
	if _, err := os.Stat(path + ".br"); !os.IsNotExist(err) {
		t.Errorf("unexpected .br file: %v", err)
	}
}

func TestFileSkipsVariantNotSmallerThanOriginal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tiny.txt")
	// Three bytes cannot pay for the gzip header or the brotli stream framing,
	// so both variants would be bigger than the original.
	writeFile(t, path, "hi\n")

	sizes, err := File(path, Algorithms())
	if err != nil {
		t.Fatalf("File: %v", err)
	}
	if sizes.Gzip != 0 || sizes.Brotli != 0 {
		t.Errorf("sizes = %+v, want both variants skipped", sizes)
	}
	for _, name := range []string{path + ".gz", path + ".br"} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Errorf("unexpected variant %s: %v", filepath.Base(name), err)
		}
	}
}

func TestFileRemovesStaleVariantWhenSkipped(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tiny.txt")
	writeFile(t, path, "hi\n")
	writeFile(t, path+".gz", "stale gzip twin")
	writeFile(t, path+".br", "stale brotli twin")

	sizes, err := File(path, Algorithms())
	if err != nil {
		t.Fatalf("File: %v", err)
	}
	if sizes.Gzip != 0 || sizes.Brotli != 0 {
		t.Errorf("sizes = %+v, want both variants skipped", sizes)
	}
	for _, name := range []string{path + ".gz", path + ".br"} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Errorf("stale variant %s was not removed: %v", filepath.Base(name), err)
		}
	}
}

func TestFileIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.js")
	writeFile(t, path, strings.Repeat("console.log('hello');\n", 20))

	if _, err := File(path, Algorithms()); err != nil {
		t.Fatalf("first File: %v", err)
	}
	gzFirst, err := os.ReadFile(path + ".gz")
	if err != nil {
		t.Fatalf("read .gz: %v", err)
	}
	brFirst, err := os.ReadFile(path + ".br")
	if err != nil {
		t.Fatalf("read .br: %v", err)
	}

	if _, err := File(path, Algorithms()); err != nil {
		t.Fatalf("second File: %v", err)
	}
	gzSecond, err := os.ReadFile(path + ".gz")
	if err != nil {
		t.Fatalf("read .gz: %v", err)
	}
	brSecond, err := os.ReadFile(path + ".br")
	if err != nil {
		t.Fatalf("read .br: %v", err)
	}

	if !bytes.Equal(gzFirst, gzSecond) {
		t.Error(".gz changed between runs")
	}
	if !bytes.Equal(brFirst, brSecond) {
		t.Error(".br changed between runs")
	}
}

func TestFileRefusesToCompressCompressedFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html.gz")
	writeFile(t, path, "already compressed")

	sizes, err := File(path, Algorithms())
	if err != nil {
		t.Fatalf("File: %v", err)
	}
	if sizes.Gzip != 0 || sizes.Brotli != 0 {
		t.Errorf("sizes = %+v, want zero sizes", sizes)
	}
	if _, err := os.Stat(path + ".gz"); !os.IsNotExist(err) {
		t.Errorf("unexpected .gz.gz file: %v", err)
	}
}
