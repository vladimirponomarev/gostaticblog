// Package feed renders an Atom 1.0 (RFC 4287) syndication feed.
//
// Only Atom is generated on purpose: it has a strict specification, RFC 3339
// dates and mandatory ids. RSS 2.0 is deliberately not supported; a podcast
// feed would need enclosure handling and deserves a feature of its own.
package feed

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"

	"github.com/vladimirponomarev/gostaticblog/internal/content"
	"github.com/vladimirponomarev/gostaticblog/internal/siteurl"
)

// Namespace is the Atom 1.0 XML namespace.
const Namespace = "http://www.w3.org/2005/Atom"

// DefaultFilename is the feed file name used when Options.Filename is empty.
const DefaultFilename = "feed.xml"

// summaryLength is how many characters of the post body end up in <summary>
// when the front matter has no description.
const summaryLength = 200

// Options configure the generated feed.
type Options struct {
	// Title is the site title, used for <feed><title>.
	Title string
	// BaseURL is the absolute site URL. Feed and entry ids and links are
	// built from it, so it must not be empty.
	BaseURL string
	// Filename is the feed path relative to the output directory.
	Filename string
	// ID overrides the feed id. Empty means BaseURL + "/" + Filename.
	ID string
	// Author is the feed author, used for posts without their own author.
	Author string
	// Limit is the maximum number of posts; zero or a negative value
	// includes every post.
	Limit int
	// Extensionless writes the feed's alternate link and the entry ids and
	// links without the ".html" suffix. It must match urls.extensionless in
	// config.yaml, so the feed and the pages name the same address.
	Extensionless bool
}

// Render builds the Atom feed for posts. Draft posts are skipped, entries are
// sorted newest first and cut to opts.Limit. now is the build time; it is used
// for posts without a date and for an empty feed.
func Render(posts []*content.Post, opts Options, now time.Time) ([]byte, error) {
	if now.IsZero() {
		now = time.Now()
	}

	base := siteurl.Base(opts.BaseURL)
	if base == "" {
		return nil, errors.New("baseURL must be set: Atom ids and links are absolute URLs")
	}
	style := siteurl.StyleOf(opts.Extensionless)

	filename := strings.TrimSpace(opts.Filename)
	if filename == "" {
		filename = DefaultFilename
	}
	feedURL := FeedURL(base, filename)

	id := strings.TrimSpace(opts.ID)
	if id == "" {
		id = feedURL
	}
	author := authorName(opts.Author, opts.Title)

	doc := document{
		XMLNS:  Namespace,
		ID:     id,
		Title:  opts.Title,
		Author: person{Name: author},
		Links: []link{
			{Rel: "self", Href: feedURL, Type: "application/atom+xml"},
			{Rel: "alternate", Href: siteurl.CanonicalFor(base, style, siteurl.Index, ""), Type: "text/html"},
		},
	}

	// <updated> of the feed is the newest <updated> of its entries.
	var updated time.Time
	for _, post := range selectPosts(posts, opts.Limit) {
		published := post.Date
		if published.IsZero() {
			published = now
		}
		modified := post.UpdatedAt()
		if modified.IsZero() || modified.Before(published) {
			modified = published
		}
		if modified.After(updated) {
			updated = modified
		}
		doc.Entries = append(doc.Entries, newEntry(base, style, post, published, modified, author))
	}
	if updated.IsZero() {
		updated = now
	}
	doc.Updated = formatTime(updated)

	return encode(doc)
}

// selectPosts drops drafts, sorts the rest newest first and applies the limit.
func selectPosts(posts []*content.Post, limit int) []*content.Post {
	selected := make([]*content.Post, 0, len(posts))
	for _, post := range posts {
		if post == nil || post.Draft {
			continue
		}
		selected = append(selected, post)
	}
	content.SortPosts(selected)
	if limit > 0 && len(selected) > limit {
		selected = selected[:limit]
	}
	return selected
}

func newEntry(base string, style siteurl.Style, post *content.Post, published, updated time.Time, fallbackAuthor string) entry {
	// The entry id and link are the canonical URL of the post, so an Atom
	// reader and a search engine point at the same address.
	postURL := siteurl.CanonicalFor(base, style, siteurl.Post, post.Slug)

	title := strings.TrimSpace(post.Title)
	if title == "" {
		title = post.Slug
	}
	author := strings.TrimSpace(post.Author)
	if author == "" {
		author = fallbackAuthor
	}

	doc := entry{
		ID:        postURL,
		Title:     title,
		Published: formatTime(published),
		Updated:   formatTime(updated),
		Author:    person{Name: author},
		Links:     []link{{Rel: "alternate", Href: postURL, Type: "text/html"}},
		Summary:   Summary(post),
		Content:   entryContent{Type: "html", Body: post.HTML},
	}
	for _, tag := range post.Tags {
		doc.Categories = append(doc.Categories, category{Term: tag})
	}
	return doc
}

// Summary returns the <summary> of a post: the front matter description when
// present, otherwise the beginning of the body as plain text, cut at a word
// boundary.
func Summary(post *content.Post) string {
	if description := collapseSpace(post.Description); description != "" {
		return description
	}
	return truncateWords(plainText(post.HTML), summaryLength)
}

// plainText strips the HTML of a rendered Markdown fragment and collapses its
// whitespace, so <summary> never contains markup.
func plainText(fragment string) string {
	tokenizer := html.NewTokenizer(strings.NewReader(fragment))

	var text strings.Builder
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return collapseSpace(text.String())
		case html.TextToken:
			text.Write(tokenizer.Text())
			text.WriteByte(' ')
		case html.StartTagToken, html.EndTagToken, html.SelfClosingTagToken:
			// Markup separates words: "<h2>Title</h2>Body" must not become
			// "TitleBody".
			text.WriteByte(' ')
		}
	}
}

// truncateWords cuts text to at most limit runes without splitting a word.
func truncateWords(text string, limit int) string {
	if limit <= 0 {
		return ""
	}

	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	if unicode.IsSpace(runes[limit]) {
		return strings.TrimSpace(string(runes[:limit]))
	}
	if cut := strings.LastIndexAny(string(runes[:limit]), " \t\n"); cut > 0 {
		return strings.TrimSpace(string(runes[:cut]))
	}
	return strings.TrimSpace(string(runes[:limit]))
}

func collapseSpace(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// authorName resolves the feed author: the configured one, then the site
// title. Atom requires a non-empty name, hence the last resort.
func authorName(author, siteTitle string) string {
	if name := strings.TrimSpace(author); name != "" {
		return name
	}
	if name := strings.TrimSpace(siteTitle); name != "" {
		return name
	}
	return "unknown"
}

// formatTime writes RFC 3339 in UTC, for example "2026-12-11T10:00:00Z".
func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// document is the XML shape of the feed. encoding/xml escapes every text node
// and attribute, so <content type="html"> carries the post HTML escaped as
// required by RFC 4287 (not wrapped in CDATA).
type document struct {
	XMLName xml.Name `xml:"feed"`
	XMLNS   string   `xml:"xmlns,attr"`
	ID      string   `xml:"id"`
	Title   string   `xml:"title"`
	Updated string   `xml:"updated"`
	Author  person   `xml:"author"`
	Links   []link   `xml:"link"`
	Entries []entry  `xml:"entry"`
}

type person struct {
	Name string `xml:"name"`
}

type link struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr,omitempty"`
}

type entry struct {
	ID         string       `xml:"id"`
	Title      string       `xml:"title"`
	Published  string       `xml:"published"`
	Updated    string       `xml:"updated"`
	Author     person       `xml:"author"`
	Links      []link       `xml:"link"`
	Categories []category   `xml:"category"`
	Summary    string       `xml:"summary"`
	Content    entryContent `xml:"content"`
}

type category struct {
	Term string `xml:"term,attr"`
}

type entryContent struct {
	Type string `xml:"type,attr"`
	Body string `xml:",chardata"`
}

// encode writes the XML declaration followed by an indented document. The feed
// is never minified: the savings are negligible and readability matters when
// debugging a validator complaint.
func encode(doc document) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(xml.Header)

	encoder := xml.NewEncoder(&buf)
	encoder.Indent("", "  ")
	if err := encoder.Encode(doc); err != nil {
		return nil, fmt.Errorf("encode feed: %w", err)
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

// FeedURL returns the absolute URL of the feed file: the href of the
// <link rel="self"> element and of the autodiscovery link in HTML pages. It
// shares the baseURL normalization of every other absolute URL.
func FeedURL(baseURL, filename string) string {
	if filename = strings.TrimSpace(filename); filename == "" {
		filename = DefaultFilename
	}
	return siteurl.Join(baseURL, filename)
}
