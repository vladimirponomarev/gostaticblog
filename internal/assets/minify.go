package assets

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
)

// sharedMinifier returns a minifier that knows about HTML, CSS and JavaScript.
// A single instance is reused for the whole build; it is also used to minify
// the inline <style> and <script> blocks of generated pages. sync.OnceValue
// builds it on the first call and hands the same instance to every caller
// afterwards.
var sharedMinifier = sync.OnceValue(func() *minify.M {
	m := minify.New()
	m.AddFunc("text/css", css.Minify)
	m.AddFunc("application/javascript", js.Minify)
	m.AddFunc("text/javascript", js.Minify)
	m.Add("text/html", &html.Minifier{
		// Only conditional comments survive: they are still used by old
		// Internet Explorer builds.
		KeepSpecialComments: true,
		// Keeping the document tags and end tags keeps the parse tree
		// identical, which the tests rely on.
		KeepDocumentTags:    true,
		KeepEndTags:         true,
		KeepDefaultAttrVals: true,
		// Drop quotes around attribute values that do not need them and
		// collapse insignificant whitespace. Whitespace inside <pre>,
		// <code>, <textarea>, <script> and <style> is always preserved by
		// the minifier.
		KeepQuotes:     false,
		KeepWhitespace: false,
	})
	return m
})

// MinifyCSS removes comments and unnecessary whitespace from CSS.
func MinifyCSS(src []byte) ([]byte, error) {
	out, err := sharedMinifier().Bytes("text/css", src)
	if err != nil {
		return nil, fmt.Errorf("minify css: %w", err)
	}
	return out, nil
}

// MinifyJS removes comments and unnecessary whitespace from JavaScript.
func MinifyJS(src []byte) ([]byte, error) {
	out, err := sharedMinifier().Bytes("application/javascript", src)
	if err != nil {
		return nil, fmt.Errorf("minify js: %w", err)
	}
	return out, nil
}

// MinifyHTML removes HTML comments (except conditional ones), optional quotes
// and insignificant whitespace. It never touches the contents of <pre>,
// <textarea>, <script>, <style> or <code> elements, and it keeps the document
// and end tags so the resulting tree parses exactly like the input tree.
func MinifyHTML(src []byte) ([]byte, error) {
	protected, restore := protectCodeBlocks(string(src))

	out, err := sharedMinifier().Bytes("text/html", []byte(protected))
	if err != nil {
		return nil, fmt.Errorf("minify html: %w", err)
	}
	return []byte(restore(string(out))), nil
}

// codeBlock matches a <code> element together with its contents. The contents
// of an element cannot contain a literal "</code>", so the non-greedy match is
// safe even for nested markup.
var codeBlock = regexp.MustCompile(`(?is)(<code(?:\s[^>]*)?>)(.*?)(</code\s*>)`)

// protectCodeBlocks swaps the inner text of every <code> element for an opaque
// token so the HTML minifier cannot collapse whitespace inside it. HTML
// minifiers only treat <pre>-like containers as preformatted, while the
// generator promises to keep <code> content byte for byte.
func protectCodeBlocks(src string) (string, func(string) string) {
	matches := codeBlock.FindAllStringSubmatchIndex(src, -1)
	if len(matches) == 0 {
		return src, func(minified string) string { return minified }
	}

	token := "zzgostaticblogcodezz"
	for strings.Contains(src, token) {
		token += "z"
	}

	var (
		b       strings.Builder
		last    int
		markers []string
	)
	for i, match := range matches {
		b.WriteString(src[last:match[3]]) // text before the element + its open tag
		marker := fmt.Sprintf("%s%dzz", token, i)
		b.WriteString(marker)                 // opaque stand-in for the contents
		b.WriteString(src[match[6]:match[7]]) // the closing tag
		markers = append(markers, marker, src[match[4]:match[5]])
		last = match[7]
	}
	b.WriteString(src[last:])

	return b.String(), func(minified string) string {
		// markers holds the replacements pairwise: token, then its contents.
		for pair := range slices.Chunk(markers, 2) {
			minified = strings.Replace(minified, pair[0], pair[1], 1)
		}
		return minified
	}
}
