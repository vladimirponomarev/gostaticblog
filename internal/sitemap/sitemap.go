// Package sitemap renders a sitemaps.org 0.9 XML document listing the pages
// search engines should index.
package sitemap

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

// Namespace is the sitemaps.org 0.9 XML namespace.
const Namespace = "http://www.sitemaps.org/schemas/sitemap/0.9"

// Render builds sitemap.xml from absolute URLs. Empty entries are skipped;
// the order of urls is preserved, so the output stays deterministic. Only
// <loc> is written: the build knows no reliable modification date for every
// page, and a wrong <lastmod> is worse than none.
func Render(urls []string) ([]byte, error) {
	doc := document{XMLNS: Namespace}
	for _, loc := range urls {
		if loc = strings.TrimSpace(loc); loc != "" {
			doc.URLs = append(doc.URLs, urlEntry{Loc: loc})
		}
	}

	var buf bytes.Buffer
	buf.WriteString(xml.Header)

	encoder := xml.NewEncoder(&buf)
	encoder.Indent("", "  ")
	if err := encoder.Encode(doc); err != nil {
		return nil, fmt.Errorf("encode sitemap: %w", err)
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

// document is the XML shape of sitemap.xml. encoding/xml escapes every <loc>,
// so a baseURL containing "&" does not break the document.
type document struct {
	XMLName xml.Name   `xml:"urlset"`
	XMLNS   string     `xml:"xmlns,attr"`
	URLs    []urlEntry `xml:"url"`
}

type urlEntry struct {
	Loc string `xml:"loc"`
}
