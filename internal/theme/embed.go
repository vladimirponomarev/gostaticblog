// Package theme provides the default theme embedded in the gostaticblog
// binary and layers user files from the content repository on top of it.
package theme

import (
	"embed"
	"fmt"
	"io/fs"
)

// The default theme is embedded as two directories next to this file. A
// pattern only matches the directory it names, so these embeds never pick up
// the Go sources of the package.
//
//go:embed all:templates
var defaultTemplates embed.FS

//go:embed all:static
var defaultStatic embed.FS

const (
	defaultTemplatesDir = "templates"
	defaultStaticDir    = "static"
)

// DefaultTemplates returns the embedded theme templates (base, index, post,
// page).
func DefaultTemplates() fs.FS {
	return mustSub(defaultTemplates, defaultTemplatesDir)
}

// DefaultStatic returns the embedded static assets (style.css, app.js, the
// favicon set).
func DefaultStatic() fs.FS {
	return mustSub(defaultStatic, defaultStaticDir)
}

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		// Impossible: the directory is embedded at compile time.
		panic(fmt.Sprintf("theme: embedded directory %q: %v", dir, err))
	}
	return sub
}
