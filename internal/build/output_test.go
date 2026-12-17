package build

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/vladimirponomarev/gostaticblog/internal/config"
	"github.com/vladimirponomarev/gostaticblog/internal/scaffold"
)

// scaffoldBlog creates a Hello World blog and returns its directory.
func scaffoldBlog(t *testing.T) string {
	t.Helper()

	dir := filepath.Join(t.TempDir(), "blog")
	if _, err := scaffold.Init(dir, scaffold.Options{}); err != nil {
		t.Fatalf("scaffold blog: %v", err)
	}
	return dir
}

// testConfig points every path at the given blog directory.
func testConfig(dir string) *config.Config {
	return &config.Config{
		SiteTitle:    "My Blog",
		BaseURL:      "https://example.com",
		ContentDir:   filepath.Join(dir, "content"),
		TemplatesDir: filepath.Join(dir, "templates"),
		StaticDir:    filepath.Join(dir, "static"),
		OutputDir:    filepath.Join(dir, "output"),
	}
}

func TestPrepareOutputRefusesSources(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	cfg.OutputDir = cfg.ContentDir

	if err := PrepareOutput(cfg.OutputDir, cfg.ContentDir, cfg.TemplatesDir, cfg.StaticDir); err == nil {
		t.Fatal("expected an error when outputDir is the content directory")
	}
	if _, err := os.Stat(filepath.Join(dir, "content", "posts", "hello-world.md")); err != nil {
		t.Fatalf("sources were deleted: %v", err)
	}
}

func TestPrepareOutputRefusesParentOfSource(t *testing.T) {
	dir := scaffoldBlog(t)
	cfg := testConfig(dir)
	cfg.OutputDir = dir

	if err := PrepareOutput(cfg.OutputDir, cfg.ContentDir); err == nil {
		t.Fatal("expected an error when outputDir contains the sources")
	}
	if _, err := os.Stat(filepath.Join(dir, "config.yaml")); err != nil {
		t.Fatalf("sources were deleted: %v", err)
	}
}

func TestPrepareOutputRefusesFilesystemRoot(t *testing.T) {
	if err := PrepareOutput(string(filepath.Separator), ""); err == nil {
		t.Fatal("expected an error for the filesystem root")
	}
}

func TestPrepareOutputRefusesWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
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

	if err := PrepareOutput(".", ""); err == nil {
		t.Fatal("expected an error when outputDir is the working directory")
	}
}

func TestPrepareOutputCreatesEmptyDir(t *testing.T) {
	dir := t.TempDir()
	outputDir := filepath.Join(dir, "output")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatalf("seed output dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outputDir, "stale.html"), []byte("old"), 0o644); err != nil {
		t.Fatalf("seed stale file: %v", err)
	}

	if err := PrepareOutput(outputDir); err != nil {
		t.Fatalf("PrepareOutput: %v", err)
	}
	entries, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("output directory is not empty: %v", entries)
	}
}

func TestCleanOutput(t *testing.T) {
	dir := t.TempDir()
	outputDir := filepath.Join(dir, "output")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatalf("create output dir: %v", err)
	}

	if err := CleanOutput(outputDir); err != nil {
		t.Fatalf("CleanOutput: %v", err)
	}
	if _, err := os.Stat(outputDir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("output dir stat error = %v, want fs.ErrNotExist", err)
	}
}

func TestCleanOutputMissingDirIsNoop(t *testing.T) {
	if err := CleanOutput(filepath.Join(t.TempDir(), "missing")); err != nil {
		t.Errorf("CleanOutput: %v", err)
	}
}

func TestCleanOutputRejectsEmptyPath(t *testing.T) {
	if err := CleanOutput("  "); err == nil {
		t.Fatal("expected an error for an empty outputDir")
	}
}

func TestPrepareOutputAcceptsUnrelatedDir(t *testing.T) {
	dir := t.TempDir()
	cfg := testConfig(dir)

	if err := PrepareOutput(cfg.OutputDir, cfg.ContentDir, cfg.TemplatesDir, cfg.StaticDir); err != nil {
		t.Fatalf("PrepareOutput: %v", err)
	}
	if _, err := os.Stat(cfg.OutputDir); err != nil {
		t.Errorf("output dir not created: %v", err)
	}
}
