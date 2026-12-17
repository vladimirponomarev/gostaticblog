package build

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PrepareOutput removes any previous build and recreates the output directory.
// It refuses paths that would delete the site sources: outputDir may not be,
// contain or be contained in one of protectedDirs.
func PrepareOutput(outputDir string, protectedDirs ...string) error {
	abs, err := resolveOutputDir(outputDir)
	if err != nil {
		return err
	}

	for _, dir := range protectedDirs {
		if strings.TrimSpace(dir) == "" {
			continue
		}
		protected, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		if protected == abs || strings.HasPrefix(protected, abs+string(filepath.Separator)) {
			return fmt.Errorf("refusing to use outputDir %q: it contains the source directory %q", outputDir, dir)
		}
	}

	if err := os.RemoveAll(abs); err != nil {
		return fmt.Errorf("clean outputDir %q: %w", outputDir, err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return fmt.Errorf("create outputDir %q: %w", outputDir, err)
	}
	return nil
}

// CleanOutput removes the output directory.
func CleanOutput(outputDir string) error {
	abs, err := resolveOutputDir(outputDir)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(abs); err != nil {
		return fmt.Errorf("remove outputDir %q: %w", outputDir, err)
	}
	return nil
}

// resolveOutputDir validates the output path before anything is deleted.
func resolveOutputDir(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", errors.New("outputDir is empty")
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve outputDir %q: %w", dir, err)
	}
	if abs == string(filepath.Separator) {
		return "", fmt.Errorf("refusing to use outputDir %q: it is the filesystem root", dir)
	}
	if wd, err := os.Getwd(); err == nil && abs == wd {
		return "", fmt.Errorf("refusing to use outputDir %q: it is the working directory", dir)
	}
	return abs, nil
}
