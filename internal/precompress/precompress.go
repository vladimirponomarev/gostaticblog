// Package precompress writes gzip and brotli variants of text files next to
// the originals, so a web server can serve them as-is instead of compressing
// every request on the fly.
package precompress

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andybalholm/brotli"
)

// Algo identifies one pre-compression algorithm.
type Algo string

const (
	// Gzip produces <file>.gz with gzip.BestCompression.
	Gzip Algo = "gzip"
	// Brotli produces <file>.br with brotli.BestCompression.
	Brotli Algo = "br"
)

// Algorithms returns the supported algorithms in the order they are applied.
func Algorithms() []Algo { return []Algo{Gzip, Brotli} }

// ParseAlgos turns a comma separated flag value such as "gzip,br" into the
// algorithms to use. An empty string means "no algorithms".
func ParseAlgos(value string) ([]Algo, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	var algos []Algo
	for part := range strings.SplitSeq(value, ",") {
		name := Algo(strings.ToLower(strings.TrimSpace(part)))
		switch name {
		case "":
			continue
		case Gzip, Brotli:
		default:
			return nil, fmt.Errorf("unknown compression algorithm %q (supported: gzip, br)", part)
		}
		// "gzip,gzip" compresses once: the flag value is user input and the
		// list is short, so a linear scan replaces a set.
		if !slices.Contains(algos, name) {
			algos = append(algos, name)
		}
	}
	return algos, nil
}

// Sizes reports the number of bytes written for one file. A zero value means
// the algorithm was not applied: either it was not requested, or its variant
// would not have been smaller than the original.
type Sizes struct {
	Gzip   int64
	Brotli int64
}

// compressible lists the text extensions that are worth compressing. Binary
// formats and already compressed files are skipped: compressing them again
// only wastes space.
var compressible = map[string]bool{
	".html":        true,
	".htm":         true,
	".css":         true,
	".js":          true,
	".mjs":         true,
	".svg":         true,
	".xml":         true,
	".txt":         true,
	".json":        true,
	".map":         true,
	".webmanifest": true,
}

// IsCompressible reports whether a file name has a text extension that
// benefits from gzip or brotli.
func IsCompressible(name string) bool {
	return compressible[strings.ToLower(filepath.Ext(name))]
}

// File writes the requested pre-compressed variants of path next to it and
// returns their sizes. The caller is responsible for skipping binary files
// (see IsCompressible); File itself does not care about extensions but refuses
// to compress a .gz or .br file again so repeated runs stay idempotent.
//
// A variant is written only when it is smaller than the original: both formats
// carry a fixed header, so on tiny files the "compressed" copy is bigger and
// serving it would cost bytes instead of saving them (a 65-byte robots.txt
// gzips to 82 bytes). Such a variant is skipped, its size stays zero and a
// stale copy left by an earlier build is removed.
func File(path string, algos []Algo) (Sizes, error) {
	var sizes Sizes

	switch strings.ToLower(filepath.Ext(path)) {
	case ".gz", ".br", ".zst", ".zip":
		return sizes, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return sizes, fmt.Errorf("read %s: %w", path, err)
	}

	for _, algo := range algos {
		switch algo {
		case Gzip:
			size, err := writeGzip(path+".gz", data)
			if err != nil {
				return sizes, err
			}
			sizes.Gzip = size
		case Brotli:
			size, err := writeBrotli(path+".br", data)
			if err != nil {
				return sizes, err
			}
			sizes.Brotli = size
		default:
			return sizes, fmt.Errorf("unknown compression algorithm %q", algo)
		}
	}
	return sizes, nil
}

// writeGzip writes data to target when the compressed result is smaller than
// data and returns the number of bytes written (zero when skipped). The gzip
// header is left at its zero value, which keeps the output byte-for-byte
// deterministic between builds.
func writeGzip(target string, data []byte) (int64, error) {
	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return 0, fmt.Errorf("gzip %s: %w", target, err)
	}
	if _, err := writer.Write(data); err != nil {
		return 0, fmt.Errorf("gzip %s: %w", target, err)
	}
	if err := writer.Close(); err != nil {
		return 0, fmt.Errorf("gzip %s: %w", target, err)
	}
	return writeVariant(target, buf.Bytes(), len(data))
}

// writeBrotli writes data to target when the compressed result is smaller than
// data and returns the number of bytes written (zero when skipped).
func writeBrotli(target string, data []byte) (int64, error) {
	var buf bytes.Buffer
	writer := brotli.NewWriterLevel(&buf, brotli.BestCompression)
	if _, err := writer.Write(data); err != nil {
		return 0, fmt.Errorf("brotli %s: %w", target, err)
	}
	if err := writer.Close(); err != nil {
		return 0, fmt.Errorf("brotli %s: %w", target, err)
	}
	return writeVariant(target, buf.Bytes(), len(data))
}

// writeVariant stores compressed at target if it is smaller than the original
// data and reports how many bytes were written. A variant that is not smaller
// is not worth serving, so nothing is written and a stale copy from an earlier
// build is removed; the returned size stays zero to tell the caller the
// algorithm was skipped.
func writeVariant(target string, compressed []byte, originalSize int) (int64, error) {
	if len(compressed) >= originalSize {
		if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return 0, fmt.Errorf("remove %s: %w", target, err)
		}
		return 0, nil
	}
	if err := os.WriteFile(target, compressed, 0o644); err != nil {
		return 0, fmt.Errorf("write %s: %w", target, err)
	}
	return int64(len(compressed)), nil
}

// Dir pre-compresses every compressible regular file under root and returns
// the sizes keyed by slash-separated relative path. A file whose compressed
// form is not smaller than the original keeps a zero size for that algorithm
// and gets no variant. The directory is walked
// once, beforehand, so files created during the walk are never compressed
// again (the .gz/.br variants are not compressible by extension either).
func Dir(root string, algos []Algo) (map[string]Sizes, error) {
	results := make(map[string]Sizes)
	if len(algos) == 0 {
		return results, nil
	}

	// Walking os.DirFS reports names relative to root in slash form already, so
	// the walk needs no filepath.Rel and no filepath.ToSlash afterwards.
	var paths []string
	err := fs.WalkDir(os.DirFS(root), ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !entry.Type().IsRegular() || !IsCompressible(entry.Name()) {
			return nil
		}
		paths = append(paths, name)
		return nil
	})
	if err != nil {
		return results, fmt.Errorf("scan %s: %w", root, err)
	}

	// WalkDir sorts each directory it visits, not the whole tree: sorting the
	// complete list keeps the report order deterministic.
	slices.Sort(paths)
	for _, rel := range paths {
		sizes, err := File(filepath.Join(root, filepath.FromSlash(rel)), algos)
		if err != nil {
			return results, fmt.Errorf("pre-compress %s: %w", rel, err)
		}
		results[rel] = sizes
	}
	return results, nil
}
