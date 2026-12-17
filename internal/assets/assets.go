// Package assets copies static files into the output directory, minifies
// HTML, CSS and JavaScript along the way and reports the size of every file it
// wrote.
package assets

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Options control how Copy transforms the files it copies.
type Options struct {
	// Minify enables HTML, CSS and JavaScript minification. Everything else is
	// copied byte for byte.
	Minify bool
}

// File records one written file together with the sizes the build report
// needs. Path is slash-separated and relative to the output directory.
type File struct {
	Path     string
	Original int64 // bytes read from the theme
	Minified int64 // bytes written; equal to Original when minification is off
	Gzip     int64 // bytes of <Path>.gz, zero when no .gz was written
	Brotli   int64 // bytes of <Path>.br, zero when no .br was written
}

// Copy writes every regular file from src into dstDir, preserving relative
// paths. Files with a .css, .js or .html extension are minified when
// opts.Minify is set; everything else is copied byte for byte. Hidden files
// (for example .DS_Store) are skipped.
func Copy(dstDir string, src fs.FS, opts Options) ([]File, error) {
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return nil, fmt.Errorf("create output directory %s: %w", dstDir, err)
	}

	files := make([]File, 0, 8)
	err := fs.WalkDir(src, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") {
			return nil
		}

		data, err := fs.ReadFile(src, name)
		if err != nil {
			return fmt.Errorf("read static file %s: %w", name, err)
		}
		original := len(data)

		if opts.Minify {
			data, err = minifyByExtension(name, data)
			if err != nil {
				return fmt.Errorf("static file %s: %w", name, err)
			}
		}

		target := filepath.Join(dstDir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("create directory for %s: %w", target, err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return fmt.Errorf("write static file %s: %w", target, err)
		}

		files = append(files, File{Path: name, Original: int64(original), Minified: int64(len(data))})
		return nil
	})
	if err != nil {
		return files, err
	}
	return files, nil
}

// minifyByExtension minifies the text formats the generator understands.
func minifyByExtension(name string, data []byte) ([]byte, error) {
	switch strings.ToLower(path.Ext(name)) {
	case ".css":
		return MinifyCSS(data)
	case ".js":
		return MinifyJS(data)
	case ".html", ".htm":
		return MinifyHTML(data)
	default:
		return data, nil
	}
}
