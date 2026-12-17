package feed

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/vladimirponomarev/gostaticblog/internal/content"
)

// parsedFeed mirrors the Atom document. It is intentionally defined here
// instead of reusing the rendering structs, so the tests prove that a plain
// encoding/xml decoder accepts the generated XML.
type parsedFeed struct {
	XMLName xml.Name      `xml:"feed"`
	ID      string        `xml:"id"`
	Title   string        `xml:"title"`
	Updated string        `xml:"updated"`
	Author  parsedPerson  `xml:"author"`
	Links   []parsedLink  `xml:"link"`
	Entries []parsedEntry `xml:"entry"`
}

type parsedPerson struct {
	Name string `xml:"name"`
}

type parsedLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr"`
}

type parsedEntry struct {
	ID         string        `xml:"id"`
	Title      string        `xml:"title"`
	Published  string        `xml:"published"`
	Updated    string        `xml:"updated"`
	Author     parsedPerson  `xml:"author"`
	Links      []parsedLink  `xml:"link"`
	Categories []parsedTag   `xml:"category"`
	Summary    string        `xml:"summary"`
	Content    parsedContent `xml:"content"`
}

type parsedTag struct {
	Term string `xml:"term,attr"`
}

type parsedContent struct {
	Type string `xml:"type,attr"`
	Body string `xml:",chardata"`
}

// parseFeed decodes data, failing the test when the XML is not well formed.
func parseFeed(t *testing.T, data []byte) parsedFeed {
	t.Helper()

	var doc parsedFeed
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("feed is not well-formed XML: %v\n%s", err, data)
	}
	return doc
}

// testPost builds a dated post with a plain HTML body.
func testPost(slug, title string, date time.Time) *content.Post {
	return &content.Post{
		Title: title,
		Slug:  slug,
		Date:  date,
		HTML:  "<p>Body of " + slug + "</p>\n",
	}
}

func testOptions() Options {
	return Options{Title: "My Blog", BaseURL: "https://example.com", Author: "Jane Doe"}
}

func mustRender(t *testing.T, posts []*content.Post, opts Options, now time.Time) parsedFeed {
	t.Helper()

	data, err := Render(posts, opts, now)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	return parseFeed(t, data)
}

// mustTime parses an RFC 3339 timestamp, failing the test otherwise.
func mustTime(t *testing.T, field, value string) time.Time {
	t.Helper()

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("%s = %q is not RFC 3339: %v", field, value, err)
	}
	return parsed
}

func linkHref(links []parsedLink, rel string) string {
	for _, link := range links {
		if link.Rel == rel {
			return link.Href
		}
	}
	return ""
}

func TestRenderRequiredElements(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	post := testPost("hello-world", "Hello, World", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
	post.Updated = time.Date(2024, 2, 20, 12, 30, 0, 0, time.UTC)

	data, err := Render([]*content.Post{post}, testOptions(), now)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(string(data), `xmlns="`+Namespace+`"`) {
		t.Errorf("feed has no Atom namespace:\n%s", data)
	}

	doc := parseFeed(t, data)
	if doc.ID != "https://example.com/feed.xml" {
		t.Errorf("feed id = %q", doc.ID)
	}
	if doc.Title != "My Blog" {
		t.Errorf("feed title = %q", doc.Title)
	}
	if doc.Author.Name != "Jane Doe" {
		t.Errorf("feed author = %q", doc.Author.Name)
	}
	if got := mustTime(t, "feed updated", doc.Updated); !got.Equal(post.Updated) {
		t.Errorf("feed updated = %v, want %v", got, post.Updated)
	}
	if href := linkHref(doc.Links, "self"); href != "https://example.com/feed.xml" {
		t.Errorf("link rel=self href = %q", href)
	}
	if href := linkHref(doc.Links, "alternate"); href != "https://example.com/" {
		t.Errorf("link rel=alternate href = %q", href)
	}

	if len(doc.Entries) != 1 {
		t.Fatalf("feed has %d entries, want 1", len(doc.Entries))
	}
	entry := doc.Entries[0]
	if entry.ID != "https://example.com/posts/hello-world.html" {
		t.Errorf("entry id = %q", entry.ID)
	}
	if entry.Title != "Hello, World" {
		t.Errorf("entry title = %q", entry.Title)
	}
	if entry.Author.Name != "Jane Doe" {
		t.Errorf("entry author = %q", entry.Author.Name)
	}
	if got := mustTime(t, "published", entry.Published); !got.Equal(post.Date) {
		t.Errorf("entry published = %v, want %v", got, post.Date)
	}
	if got := mustTime(t, "updated", entry.Updated); !got.Equal(post.Updated) {
		t.Errorf("entry updated = %v, want %v", got, post.Updated)
	}
	if href := linkHref(entry.Links, "alternate"); href != "https://example.com/posts/hello-world.html" {
		t.Errorf("entry link rel=alternate href = %q", href)
	}
	if entry.Content.Type != "html" {
		t.Errorf("content type = %q, want html", entry.Content.Type)
	}
	if entry.Content.Body != post.HTML {
		t.Errorf("content body = %q, want the post HTML %q", entry.Content.Body, post.HTML)
	}
}

func TestRenderEscapesContent(t *testing.T) {
	post := testPost("escaping", "Tags & <quotes>", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
	post.HTML = `<p><b>bold</b> & "quoted" 'single'</p>` + "\n"

	data, err := Render([]*content.Post{post}, testOptions(), time.Now())
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	xmlText := string(data)

	if !strings.Contains(xmlText, "&lt;b&gt;bold&lt;/b&gt;") {
		t.Errorf("content is not escaped as HTML:\n%s", xmlText)
	}
	if strings.Contains(xmlText, "<b>") {
		t.Errorf("content still contains raw HTML:\n%s", xmlText)
	}
	if !strings.Contains(xmlText, "&amp;") {
		t.Errorf("ampersand is not escaped:\n%s", xmlText)
	}

	doc := parseFeed(t, data)
	if got := doc.Entries[0].Title; got != "Tags & <quotes>" {
		t.Errorf("entry title = %q, want the original text", got)
	}
	if got := doc.Entries[0].Content.Body; got != post.HTML {
		t.Errorf("content round-trip = %q, want %q", got, post.HTML)
	}
	if summary := doc.Entries[0].Summary; strings.ContainsAny(summary, "<>") || !strings.Contains(summary, "bold") {
		t.Errorf("summary = %q, want plain text", summary)
	}
}

func TestRenderSummary(t *testing.T) {
	now := time.Now()

	withDescription := testPost("described", "Described", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
	withDescription.Description = "A hand written description."
	doc := mustRender(t, []*content.Post{withDescription}, testOptions(), now)
	if got := doc.Entries[0].Summary; got != "A hand written description." {
		t.Errorf("summary = %q, want the front matter description", got)
	}

	fromBody := testPost("from-body", "From Body", time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC))
	fromBody.HTML = "<h2>Heading</h2>\n<p>Some <em>emphasised</em> text\nwith a break.</p>\n"
	doc = mustRender(t, []*content.Post{fromBody}, testOptions(), now)
	if got := doc.Entries[0].Summary; got != "Heading Some emphasised text with a break." {
		t.Errorf("summary = %q, want the body as plain text", got)
	}

	longBody := testPost("long", "Long", time.Date(2024, 1, 17, 0, 0, 0, 0, time.UTC))
	longBody.HTML = "<p>" + strings.Repeat("alpha ", 60) + "</p>"
	doc = mustRender(t, []*content.Post{longBody}, testOptions(), now)
	summary := doc.Entries[0].Summary
	if size := utf8.RuneCountInString(summary); size > summaryLength {
		t.Errorf("summary is %d characters, want at most %d", size, summaryLength)
	}
	if !strings.HasSuffix(summary, "alpha") {
		t.Errorf("summary = %q, want it to end on a word boundary", summary)
	}
}

func TestRenderExtensionless(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	post := testPost("hello-world", "Hello, World", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))

	opts := testOptions()
	opts.Extensionless = true
	doc := mustRender(t, []*content.Post{post}, opts, now)

	// The feed keeps its own file name, while the pages it points at lose the
	// suffix: urls.extensionless changes page addresses only.
	if href := linkHref(doc.Links, "alternate"); href != "https://example.com/" {
		t.Errorf("link rel=alternate href = %q, want https://example.com/", href)
	}
	if href := linkHref(doc.Links, "self"); href != "https://example.com/feed.xml" {
		t.Errorf("link rel=self href = %q", href)
	}
	if len(doc.Entries) != 1 {
		t.Fatalf("feed has %d entries, want 1", len(doc.Entries))
	}
	entry := doc.Entries[0]
	if entry.ID != "https://example.com/posts/hello-world" {
		t.Errorf("entry id = %q, want the extension-less canonical URL", entry.ID)
	}
	if href := linkHref(entry.Links, "alternate"); href != "https://example.com/posts/hello-world" {
		t.Errorf("entry link rel=alternate href = %q, want the extension-less canonical URL", href)
	}
}

func TestRenderSortsNewestFirst(t *testing.T) {
	day := func(day int) time.Time { return time.Date(2024, 1, day, 0, 0, 0, 0, time.UTC) }
	posts := []*content.Post{
		testPost("middle", "Middle", day(2)),
		testPost("oldest", "Oldest", day(1)),
		testPost("newest", "Newest", day(3)),
	}

	doc := mustRender(t, posts, testOptions(), time.Now())
	want := []string{"newest", "middle", "oldest"}
	if len(doc.Entries) != len(want) {
		t.Fatalf("feed has %d entries, want %d", len(doc.Entries), len(want))
	}
	for i, slug := range want {
		if got := doc.Entries[i].ID; got != "https://example.com/posts/"+slug+".html" {
			t.Errorf("entry %d id = %q, want the %s post", i, got, slug)
		}
	}
}

func TestRenderSkipsDrafts(t *testing.T) {
	published := testPost("published", "Published", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
	draft := testPost("draft", "Draft", time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC))
	draft.Draft = true

	doc := mustRender(t, []*content.Post{draft, published}, testOptions(), time.Now())
	if len(doc.Entries) != 1 {
		t.Fatalf("feed has %d entries, want the published one only", len(doc.Entries))
	}
	if strings.Contains(strings.Join([]string{doc.Entries[0].ID, doc.Entries[0].Title}, " "), "draft") {
		t.Errorf("draft leaked into the feed: %+v", doc.Entries[0])
	}
	if got := mustTime(t, "feed updated", doc.Updated); !got.Equal(published.Date) {
		t.Errorf("feed updated = %v, want the published post date %v", got, published.Date)
	}
}

func TestRenderLimit(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	posts := make([]*content.Post, 0, 25)
	for i := range 25 {
		posts = append(posts, testPost("post-"+string(rune('a'+i)), "Post", base.AddDate(0, 0, i)))
	}

	opts := testOptions()
	opts.Limit = 20
	doc := mustRender(t, posts, opts, time.Now())
	if len(doc.Entries) != 20 {
		t.Fatalf("feed has %d entries, want 20", len(doc.Entries))
	}
	if got := doc.Entries[0].Published; !strings.HasPrefix(got, "2024-01-25") {
		t.Errorf("first entry published = %q, want the newest post", got)
	}
	if got := doc.Entries[19].Published; !strings.HasPrefix(got, "2024-01-06") {
		t.Errorf("last entry published = %q, want the oldest included post", got)
	}

	opts.Limit = 0
	if doc := mustRender(t, posts, opts, time.Now()); len(doc.Entries) != 25 {
		t.Errorf("limit 0 produced %d entries, want every post", len(doc.Entries))
	}
}

func TestRenderFeedUpdatedIsMaxEntryUpdated(t *testing.T) {
	older := testPost("older", "Older", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	older.Updated = time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	newer := testPost("newer", "Newer", time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC))
	newer.Updated = time.Date(2024, 4, 5, 6, 7, 8, 0, time.UTC)

	doc := mustRender(t, []*content.Post{older, newer}, testOptions(), time.Now())
	if got := mustTime(t, "feed updated", doc.Updated); !got.Equal(newer.Updated) {
		t.Errorf("feed updated = %v, want the newest entry update %v", got, newer.Updated)
	}
	if doc.Entries[0].ID != "https://example.com/posts/newer.html" {
		t.Errorf("first entry = %q, want the newest post first", doc.Entries[0].ID)
	}
}

func TestRenderEmptyFeedUsesBuildTime(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	doc := mustRender(t, nil, testOptions(), now)

	if len(doc.Entries) != 0 {
		t.Errorf("empty feed has %d entries", len(doc.Entries))
	}
	if got := mustTime(t, "feed updated", doc.Updated); !got.Equal(now) {
		t.Errorf("feed updated = %v, want the build time %v", got, now)
	}
}

func TestRenderUndatedPostUsesBuildTime(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	doc := mustRender(t, []*content.Post{testPost("undated", "Undated", time.Time{})}, testOptions(), now)

	if got := doc.Entries[0].Published; got != now.Format(time.RFC3339) {
		t.Errorf("published = %q, want the build time", got)
	}
	if got := doc.Entries[0].Updated; got != now.Format(time.RFC3339) {
		t.Errorf("updated = %q, want the build time", got)
	}
}

func TestRenderExplicitID(t *testing.T) {
	opts := testOptions()
	opts.ID = "tag:example.com,2024:feed"
	opts.Filename = "atom.xml"

	doc := mustRender(t, nil, opts, time.Now())
	if doc.ID != opts.ID {
		t.Errorf("feed id = %q, want the configured %q", doc.ID, opts.ID)
	}
	if href := linkHref(doc.Links, "self"); href != "https://example.com/atom.xml" {
		t.Errorf("link rel=self href = %q, want the file URL", href)
	}
}

func TestRenderAuthorPrecedence(t *testing.T) {
	post := testPost("authored", "Authored", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
	post.Author = "Post Author"
	doc := mustRender(t, []*content.Post{post}, testOptions(), time.Now())
	if doc.Entries[0].Author.Name != "Post Author" {
		t.Errorf("entry author = %q, want the front matter author", doc.Entries[0].Author.Name)
	}

	opts := testOptions()
	opts.Author = ""
	doc = mustRender(t, []*content.Post{post}, opts, time.Now())
	if doc.Author.Name != "My Blog" {
		t.Errorf("feed author = %q, want the site title", doc.Author.Name)
	}

	anonymous := testPost("anonymous", "Anonymous", time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC))
	doc = mustRender(t, []*content.Post{anonymous}, opts, time.Now())
	if doc.Entries[0].Author.Name != "My Blog" {
		t.Errorf("entry author = %q, want the site title", doc.Entries[0].Author.Name)
	}
}

func TestRenderCategories(t *testing.T) {
	post := testPost("tagged", "Tagged", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
	post.Tags = []string{"go", "static site"}
	plain := testPost("plain", "Plain", time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC))

	doc := mustRender(t, []*content.Post{post, plain}, testOptions(), time.Now())
	tagged, untagged := doc.Entries[1], doc.Entries[0]
	if len(tagged.Categories) != 2 {
		t.Fatalf("tagged entry has %d categories, want 2", len(tagged.Categories))
	}
	if tagged.Categories[0].Term != "go" || tagged.Categories[1].Term != "static site" {
		t.Errorf("category terms = %+v", tagged.Categories)
	}
	if len(untagged.Categories) != 0 {
		t.Errorf("untagged entry has categories: %+v", untagged.Categories)
	}
}

func TestRenderRequiresBaseURL(t *testing.T) {
	opts := testOptions()
	opts.BaseURL = " "

	if _, err := Render(nil, opts, time.Now()); err == nil {
		t.Fatal("expected an error for an empty baseURL")
	} else if !strings.Contains(err.Error(), "baseURL") {
		t.Errorf("error = %v, want it to mention baseURL", err)
	}
}

func TestRenderIsDeterministicForDatedPosts(t *testing.T) {
	posts := []*content.Post{
		testPost("first", "First", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)),
		testPost("second", "Second", time.Date(2024, 2, 15, 0, 0, 0, 0, time.UTC)),
	}
	first, err := Render(posts, testOptions(), time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	second, err := Render(posts, testOptions(), time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if string(first) != string(second) {
		t.Error("the feed changed between builds although every post has a date")
	}
}

func TestFeedURL(t *testing.T) {
	tests := []struct {
		baseURL  string
		filename string
		want     string
	}{
		{baseURL: "https://example.com", filename: "feed.xml", want: "https://example.com/feed.xml"},
		{baseURL: "https://example.com/", filename: "feed.xml", want: "https://example.com/feed.xml"},
		{baseURL: "https://example.com/blog", filename: "atom.xml", want: "https://example.com/blog/atom.xml"},
		{baseURL: "https://example.com/blog/", filename: "", want: "https://example.com/blog/feed.xml"},
	}

	for _, tt := range tests {
		if got := FeedURL(tt.baseURL, tt.filename); got != tt.want {
			t.Errorf("FeedURL(%q, %q) = %q, want %q", tt.baseURL, tt.filename, got, tt.want)
		}
	}
}
