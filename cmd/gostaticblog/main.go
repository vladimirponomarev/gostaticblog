// Command gostaticblog builds a static blog from Markdown, YAML and HTML.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"

	"github.com/vladimirponomarev/gostaticblog/internal/scaffold"
)

// version is set at release time with
// -ldflags "-X main.version=v1.0.0". When empty, buildVersion uses the
// module version recorded by go install and falls back to defaultVersion.
var version string

// defaultVersion is reported by builds from a source checkout, which carry no
// module version in their build info.
const defaultVersion = "v0.2.0"

const usageText = `gostaticblog — a minimal static blog generator.

Usage:
  gostaticblog init [dir]      create a new content repository (theme copied in)
  gostaticblog build [flags]   build the site into the output directory
  gostaticblog clean [flags]   remove the output directory
  gostaticblog --version       print the version
  gostaticblog help            print this help

Run "gostaticblog build -h" for the build flags.
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "gostaticblog: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return errors.New("command is required")
	}

	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return nil
	case "version", "-v", "--version":
		fmt.Fprintf(stdout, "gostaticblog %s (%s %s/%s)\n", buildVersion(), runtime.Version(), runtime.GOOS, runtime.GOARCH)
		return nil
	case "init":
		return runInit(args[1:], stdout)
	case "build":
		return runBuild(args[1:], stdout)
	case "clean":
		return runClean(args[1:], stdout)
	default:
		return fmt.Errorf("unknown command %q (run \"gostaticblog help\")", args[0])
	}
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return defaultVersion
}

func runInit(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	noTheme := flags.Bool("no-theme", false, "skip the copy of the default theme")

	usage := func(w io.Writer) {
		fmt.Fprintln(w, "Usage: gostaticblog init [--no-theme] [dir]")
		fmt.Fprintln(w, "\nCreates config.yaml, content/posts/hello-world.md, content/pages/about.md,")
		fmt.Fprintln(w, ".gitignore and README.md, and copies the default theme into templates/")
		fmt.Fprintln(w, "and static/ so every template, style and icon can be edited. --no-theme")
		fmt.Fprintln(w, "skips the copy and leaves the project on the embedded theme. dir defaults")
		fmt.Fprintln(w, "to the current directory.")
	}
	done, err := parseFlags(flags, args, stdout, usage)
	if done || err != nil {
		return err
	}
	if flags.NArg() > 1 {
		return fmt.Errorf("init: expected at most one directory, got %d", flags.NArg())
	}

	dir := "."
	if flags.NArg() == 1 {
		dir = flags.Arg(0)
	}

	created, err := scaffold.Init(dir, scaffold.Options{NoTheme: *noTheme})
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Created a new blog in %s:\n", dir)
	for _, file := range created {
		fmt.Fprintf(stdout, "  %s\n", file)
	}
	fmt.Fprintln(stdout, "\nNext steps:")
	if dir != "." {
		fmt.Fprintf(stdout, "  cd %s\n", dir)
	}
	fmt.Fprintln(stdout, "  gostaticblog build")
	return nil
}
