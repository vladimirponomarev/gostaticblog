package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/vladimirponomarev/gostaticblog/internal/build"
	"github.com/vladimirponomarev/gostaticblog/internal/config"
	"github.com/vladimirponomarev/gostaticblog/internal/precompress"
)

func runBuild(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		configPath       string
		contentDir       string
		templatesDir     string
		staticDir        string
		outputDir        string
		noMinify         bool
		noPrecompress    bool
		precompressAlgos string
		report           bool
		pageSize         int
	)
	flags.StringVar(&configPath, "config", "config.yaml", "path to config.yaml")
	flags.StringVar(&contentDir, "content", "", "content directory (overrides config)")
	flags.StringVar(&templatesDir, "templates", "", "templates directory (overrides config)")
	flags.StringVar(&staticDir, "static", "", "static directory (overrides config)")
	flags.StringVar(&outputDir, "output", "", "output directory (overrides config)")
	flags.IntVar(&pageSize, "page-size", 0, "posts per listing page (overrides pagination.pageSize; 0 disables pagination)")
	flags.BoolVar(&noMinify, "no-minify", false, "do not minify HTML, CSS and JavaScript")
	flags.BoolVar(&noPrecompress, "no-precompress", false, "do not write .gz/.br pre-compressed files")
	flags.StringVar(&precompressAlgos, "precompress-algos", "gzip,br", "comma separated pre-compression algorithms (gzip, br)")
	flags.BoolVar(&report, "report", false, "print a size report for every written file")

	usage := func(w io.Writer) {
		fmt.Fprintln(w, "Usage: gostaticblog build [flags]")
		fmt.Fprintln(w, "\nFlags override the matching keys in config.yaml:")
		flags.SetOutput(w)
		flags.PrintDefaults()
		flags.SetOutput(io.Discard)
	}
	done, err := parseFlags(flags, args, stdout, usage)
	if done || err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("build: unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}

	opts := build.Options{Minify: !noMinify}
	if !noPrecompress {
		algos, err := precompress.ParseAlgos(precompressAlgos)
		if err != nil {
			return fmt.Errorf("build: %w", err)
		}
		opts.Precompress = algos
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	cfg.Apply(config.Overrides{
		ContentDir:   contentDir,
		TemplatesDir: templatesDir,
		StaticDir:    staticDir,
		OutputDir:    outputDir,
		PageSize:     pageSizeOverride(flags, pageSize),
	})
	if err := cfg.Validate(); err != nil {
		return err
	}

	result, err := build.Site(cfg, opts)
	if err != nil {
		return err
	}

	if result.Pagination > 0 {
		fmt.Fprintf(stdout, "Built %d post(s), %d page(s), %d asset(s), %d pagination page(s) into %s\n",
			result.Posts, result.Pages, result.Assets, result.Pagination, cfg.OutputDir)
	} else {
		fmt.Fprintf(stdout, "Built %d post(s), %d page(s), %d asset(s) into %s\n",
			result.Posts, result.Pages, result.Assets, cfg.OutputDir)
	}
	if report {
		if err := writeReport(stdout, result.Files); err != nil {
			return err
		}
	}
	return nil
}

func runClean(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("clean", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		configPath string
		outputDir  string
	)
	flags.StringVar(&configPath, "config", "config.yaml", "path to config.yaml")
	flags.StringVar(&outputDir, "output", "", "output directory (overrides config)")

	usage := func(w io.Writer) {
		fmt.Fprintln(w, "Usage: gostaticblog clean [flags]")
		fmt.Fprintln(w, "\nRemoves the output directory:")
		flags.SetOutput(w)
		flags.PrintDefaults()
		flags.SetOutput(io.Discard)
	}
	done, err := parseFlags(flags, args, stdout, usage)
	if done || err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("clean: unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	if outputDir != "" {
		cfg.OutputDir = outputDir
	}
	if err := build.CleanOutput(cfg.OutputDir); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Removed %s\n", cfg.OutputDir)
	return nil
}

// pageSizeOverride returns the --page-size value only when the flag was given
// on the command line: its zero value would otherwise silently disable
// pagination for every build that does not pass the flag.
func pageSizeOverride(flags *flag.FlagSet, pageSize int) *int {
	set := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "page-size" {
			set = true
		}
	})
	if !set {
		return nil
	}
	return &pageSize
}

// parseFlags parses args and prints the command usage for -h/-help.
// The bool result reports whether help was printed.
func parseFlags(flags *flag.FlagSet, args []string, stdout io.Writer, usage func(io.Writer)) (bool, error) {
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return true, nil
		}
		return false, err
	}
	return false, nil
}
