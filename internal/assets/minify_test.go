package assets

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// canonicalHTML parses src and renders it as a normalised string: comments are
// ignored, attributes are sorted and text is whitespace-collapsed outside
// preformatted elements. Two documents with the same canonical form contain
// the same elements, attributes and words.
func canonicalHTML(t *testing.T, src string) string {
	t.Helper()

	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}

	var b strings.Builder
	var walk func(node *html.Node, preformatted bool)
	walk = func(node *html.Node, preformatted bool) {
		switch node.Type {
		case html.ElementNode:
			b.WriteString("<" + node.Data)

			attrs := slices.Clone(node.Attr)
			slices.SortFunc(attrs, func(a, b html.Attribute) int {
				if c := cmp.Compare(a.Key, b.Key); c != 0 {
					return c
				}
				return cmp.Compare(a.Val, b.Val)
			})
			for _, attr := range attrs {
				fmt.Fprintf(&b, " %s=%q", attr.Key, attr.Val)
			}
			b.WriteString(">")

			switch node.Data {
			case "pre", "code", "textarea", "script", "style":
				preformatted = true
			}
		case html.TextNode:
			text := node.Data
			if !preformatted {
				text = strings.Join(strings.Fields(text), " ")
			}
			if text == "" {
				return
			}
			b.WriteString(strconv.Quote(text))
		case html.CommentNode, html.DoctypeNode:
			return
		}

		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child, preformatted)
		}
	}
	walk(doc, false)
	return b.String()
}

func TestMinifyHTMLRemovesCommentsAndWhitespace(t *testing.T) {
	src := `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Hello · Blog</title>
  <!-- a plain comment, safe to drop -->
  <!--[if lt IE 9]><script src="html5shiv.js"></script><![endif]-->
  <link rel="stylesheet" href="/style.css">
</head>
<body id="top">
  <main class="site-main">
    <h1 class="index-title">Hello</h1>
    <ul class="post-list">
      <li class="post-item">
        <a class="post-link" href="/posts/one.html">First post</a>
      </li>
    </ul>
    <p>Line one    line two</p>
  </main>
</body>
</html>
`

	out, err := MinifyHTML([]byte(src))
	if err != nil {
		t.Fatalf("MinifyHTML: %v", err)
	}
	if len(out) >= len(src) {
		t.Errorf("minified HTML is %d bytes, want fewer than %d", len(out), len(src))
	}
	if strings.Contains(string(out), "a plain comment") {
		t.Errorf("plain comment survived minification:\n%s", out)
	}
	if !strings.Contains(string(out), "<!--[if lt IE 9]>") {
		t.Errorf("conditional comment was dropped:\n%s", out)
	}
	if !strings.Contains(string(out), "href=/posts/one.html") {
		t.Errorf("attribute quotes were not removed where valid:\n%s", out)
	}

	if got, want := canonicalHTML(t, string(out)), canonicalHTML(t, src); got != want {
		t.Errorf("minified HTML parses to a different tree\n got: %s\nwant: %s", got, want)
	}
}

func TestMinifyHTMLKeepsPreformattedContent(t *testing.T) {
	src := `<html><body>` +
		"<pre><code>func main() {\n    x  :=  1\n}\n</code></pre>" +
		"<pre>  spaced   out  </pre>" +
		"<textarea>  keep   me  </textarea>" +
		"<code>a  +  b</code>" +
		"</body></html>"

	out, err := MinifyHTML([]byte(src))
	if err != nil {
		t.Fatalf("MinifyHTML: %v", err)
	}

	for _, want := range []string{
		"<pre><code>func main() {\n    x  :=  1\n}\n</code></pre>",
		"<pre>  spaced   out  </pre>",
		"<textarea>  keep   me  </textarea>",
		"<code>a  +  b</code>",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("minified HTML lost %q:\n%s", want, out)
		}
	}
}

func TestMinifyHTMLMinifiesInlineStylesAndScripts(t *testing.T) {
	src := "<html><head><style>body {\n  color: red;\n}</style></head>" +
		"<body><script>// comment\nwindow.alert(\"hi\");</script></body></html>"

	out, err := MinifyHTML([]byte(src))
	if err != nil {
		t.Fatalf("MinifyHTML: %v", err)
	}
	if !strings.Contains(string(out), "<style>body{color:red}</style>") {
		t.Errorf("inline CSS was not minified:\n%s", out)
	}
	if strings.Contains(string(out), "// comment") || !strings.Contains(string(out), "alert") {
		t.Errorf("inline JS was not minified:\n%s", out)
	}
}

func TestMinifyHTMLReportsInvalidInlineScript(t *testing.T) {
	_, err := MinifyHTML([]byte("<html><body><script>var x = ;</script></body></html>"))
	if err == nil {
		t.Fatal("expected an error for the invalid inline script")
	}
	if !strings.Contains(err.Error(), "minify html") {
		t.Errorf("error = %v, want it to mention the minifier", err)
	}
}
