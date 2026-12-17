package theme

import (
	"cmp"
	"errors"
	"io/fs"
	"slices"
)

// overlayFS layers a primary (user) filesystem over a fallback (embedded)
// filesystem. A file present in primary wins; everything else comes from
// fallback, so overriding one template does not hide the others.
type overlayFS struct {
	primary  fs.FS
	fallback fs.FS
}

var (
	_ fs.FS         = (*overlayFS)(nil)
	_ fs.ReadFileFS = (*overlayFS)(nil)
	_ fs.ReadDirFS  = (*overlayFS)(nil)
	_ fs.StatFS     = (*overlayFS)(nil)
)

func newOverlay(primary, fallback fs.FS) fs.FS {
	if primary == nil {
		return fallback
	}
	return &overlayFS{primary: primary, fallback: fallback}
}

// Open opens name from primary, falling back to fallback when it is missing.
func (o *overlayFS) Open(name string) (fs.File, error) {
	file, err := o.primary.Open(name)
	if err == nil {
		return file, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return o.fallback.Open(name)
}

// ReadFile reads name from primary, falling back to fallback.
func (o *overlayFS) ReadFile(name string) ([]byte, error) {
	return readFile(o.primary, o.fallback, name)
}

// Stat stats name in primary, falling back to fallback.
func (o *overlayFS) Stat(name string) (fs.FileInfo, error) {
	info, err := fs.Stat(o.primary, name)
	if err == nil {
		return info, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return fs.Stat(o.fallback, name)
}

// ReadDir merges the directory listings of primary and fallback. Entries from
// primary win when both filesystems contain the same name.
func (o *overlayFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries := make([]fs.DirEntry, 0, 8)
	seen := make(map[string]struct{}, 8)
	add := func(list []fs.DirEntry) {
		for _, entry := range list {
			if _, ok := seen[entry.Name()]; ok {
				continue
			}
			seen[entry.Name()] = struct{}{}
			entries = append(entries, entry)
		}
	}

	primaryEntries, err := fs.ReadDir(o.primary, name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	add(primaryEntries)

	fallbackEntries, err := fs.ReadDir(o.fallback, name)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) && len(entries) > 0 {
			sortEntries(entries)
			return entries, nil
		}
		return nil, err
	}
	add(fallbackEntries)

	sortEntries(entries)
	return entries, nil
}

// readFile returns the file from primary when it exists, otherwise from
// fallback. A nil primary means "fallback only".
func readFile(primary, fallback fs.FS, name string) ([]byte, error) {
	if primary != nil {
		data, err := fs.ReadFile(primary, name)
		if err == nil {
			return data, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	return fs.ReadFile(fallback, name)
}

func sortEntries(entries []fs.DirEntry) {
	slices.SortFunc(entries, func(a, b fs.DirEntry) int { return cmp.Compare(a.Name(), b.Name()) })
}
