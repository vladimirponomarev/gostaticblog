package theme

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// ResolveTemplates returns the template filesystem for a content repository:
// the user's templates directory layered over the embedded default theme.
//
// An empty, missing or file-less user directory simply yields the default
// theme. A path that exists but is not a directory is an error.
func ResolveTemplates(userDir string) (fs.FS, error) {
	return resolveOverlay(userDir, DefaultTemplates(), "templates")
}

// ResolveStatic returns the static filesystem for a content repository, using
// the same overlay rules as ResolveTemplates.
func ResolveStatic(userDir string) (fs.FS, error) {
	return resolveOverlay(userDir, DefaultStatic(), "static")
}

func resolveOverlay(userDir string, fallback fs.FS, kind string) (fs.FS, error) {
	userDir = strings.TrimSpace(userDir)
	if userDir == "" {
		return fallback, nil
	}

	info, err := os.Stat(userDir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fallback, nil
	case err != nil:
		return nil, fmt.Errorf("theme: stat %s directory %q: %w", kind, userDir, err)
	case !info.IsDir():
		return nil, fmt.Errorf("theme: %s path %q is not a directory", kind, userDir)
	}

	return newOverlay(os.DirFS(userDir), fallback), nil
}
