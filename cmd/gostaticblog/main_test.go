package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRequiresCommand(t *testing.T) {
	var stdout, stderr strings.Builder

	err := run(nil, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected an error when no command is given")
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Errorf("stderr = %q, want the usage text", stderr.String())
	}
}

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"help", "-h", "--help"} {
		var stdout, stderr strings.Builder

		if err := run([]string{arg}, &stdout, &stderr); err != nil {
			t.Fatalf("run(%q): %v", arg, err)
		}
		for _, want := range []string{"gostaticblog init", "gostaticblog build", "gostaticblog clean"} {
			if !strings.Contains(stdout.String(), want) {
				t.Errorf("run(%q) output missing %q", arg, want)
			}
		}
	}
}

func TestRunVersion(t *testing.T) {
	for _, arg := range []string{"version", "-v", "--version"} {
		var stdout, stderr strings.Builder

		if err := run([]string{arg}, &stdout, &stderr); err != nil {
			t.Fatalf("run(%q): %v", arg, err)
		}
		out := stdout.String()
		if !strings.Contains(out, "gostaticblog "+defaultVersion+" ") {
			t.Errorf("run(%q) output = %q, want version %s", arg, out, defaultVersion)
		}
		if strings.Contains(out, " dev ") {
			t.Errorf("run(%q) output = %q, must not report dev", arg, out)
		}
	}
}

func TestBuildVersionOverride(t *testing.T) {
	previous := version
	t.Cleanup(func() { version = previous })
	version = "v9.9.9"

	if got := buildVersion(); got != "v9.9.9" {
		t.Errorf("buildVersion() = %q, want v9.9.9", got)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var stdout, stderr strings.Builder

	if err := run([]string{"frobnicate"}, &stdout, &stderr); err == nil {
		t.Fatal("expected an error for an unknown command")
	}
}

func TestRunBuildHelp(t *testing.T) {
	var stdout, stderr strings.Builder

	if err := run([]string{"build", "-h"}, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	for _, want := range []string{"Usage: gostaticblog build", "-output", "-content"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("build help missing %q:\n%s", want, stdout.String())
		}
	}
}

func TestRunCleanHelp(t *testing.T) {
	var stdout, stderr strings.Builder

	if err := run([]string{"clean", "-h"}, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(stdout.String(), "Usage: gostaticblog clean") {
		t.Errorf("clean help = %q", stdout.String())
	}
}

func TestRunInitHelp(t *testing.T) {
	var stdout, stderr strings.Builder

	if err := run([]string{"init", "-h"}, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	for _, want := range []string{"Usage: gostaticblog init", "--no-theme", "templates/"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("init help missing %q:\n%s", want, stdout.String())
		}
	}
}

func TestRunInitNoThemeSkipsThemeCopy(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "blog")

	var stdout, stderr strings.Builder
	if err := run([]string{"init", "--no-theme", dir}, &stdout, &stderr); err != nil {
		t.Fatalf("run init: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.yaml")); err != nil {
		t.Errorf("config.yaml not created: %v", err)
	}
	for _, name := range []string{"templates", "static"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s should not exist with --no-theme: %v", name, err)
		}
	}
}

func TestRunInitBuildClean(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "blog")

	var stdout, stderr strings.Builder
	if err := run([]string{"init", dir}, &stdout, &stderr); err != nil {
		t.Fatalf("run init: %v", err)
	}
	if !strings.Contains(stdout.String(), "Created a new blog") {
		t.Errorf("init output = %q", stdout.String())
	}
	for _, name := range []string{"templates/base.html", "static/style.css"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			t.Errorf("init did not copy %s: %v", name, err)
		}
	}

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

	stdout.Reset()
	stderr.Reset()
	if err := run([]string{"build"}, &stdout, &stderr); err != nil {
		t.Fatalf("run build: %v", err)
	}
	if want := "Built 7 post(s), 1 page(s), 5 asset(s), 2 pagination page(s)"; !strings.Contains(stdout.String(), want) {
		t.Errorf("build output = %q, want it to contain %q", stdout.String(), want)
	}
	for _, name := range []string{
		"index.html", "posts/hello-world.html", "posts/2.html", "about.html", "style.css", "app.js",
		"favicon.svg", "favicon.ico",
	} {
		if _, err := os.Stat(filepath.Join(dir, "output", filepath.FromSlash(name))); err != nil {
			t.Errorf("missing output %s: %v", name, err)
		}
	}

	stdout.Reset()
	if err := run([]string{"clean"}, &stdout, &stderr); err != nil {
		t.Fatalf("run clean: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "output")); !os.IsNotExist(err) {
		t.Errorf("output directory still exists: %v", err)
	}

	if err := run([]string{"clean"}, &stdout, &stderr); err != nil {
		t.Errorf("repeated clean should be a no-op, got %v", err)
	}
}

func TestRunBuildWithPathOverrides(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "blog")

	var stdout, stderr strings.Builder
	if err := run([]string{"init", dir}, &stdout, &stderr); err != nil {
		t.Fatalf("run init: %v", err)
	}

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

	stdout.Reset()
	stderr.Reset()
	err = run([]string{"build", "-output", filepath.Join(dir, "public")}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run build: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "public", "index.html")); err != nil {
		t.Errorf("index.html not written to the -output directory: %v", err)
	}

	stdout.Reset()
	if err := run([]string{"clean", "-output", filepath.Join(dir, "public")}, &stdout, &stderr); err != nil {
		t.Fatalf("run clean: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "public")); !os.IsNotExist(err) {
		t.Errorf("public directory still exists: %v", err)
	}
}
