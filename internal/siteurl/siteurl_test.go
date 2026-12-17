package siteurl

import "testing"

func TestBase(t *testing.T) {
	tests := map[string]string{
		"":                              "",
		"   ":                           "",
		"https://example.com":           "https://example.com",
		"https://example.com/":          "https://example.com",
		"https://example.com///":        "https://example.com",
		" https://example.com/blog/ ":   "https://example.com/blog",
		"https://example.com/blog/":     "https://example.com/blog",
		"https://example.com/blog/path": "https://example.com/blog/path",
	}
	for baseURL, want := range tests {
		if got := Base(baseURL); got != want {
			t.Errorf("Base(%q) = %q, want %q", baseURL, got, want)
		}
	}
}

func TestCanonical(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		kind    Kind
		slug    string
		want    string
	}{
		{name: "index", baseURL: "https://example.com", kind: Index, want: "https://example.com/"},
		{name: "index with trailing slash", baseURL: "https://example.com/", kind: Index, want: "https://example.com/"},
		{name: "index with many slashes", baseURL: "https://example.com///", kind: Index, want: "https://example.com/"},
		{name: "index in subpath", baseURL: "https://example.com/blog/", kind: Index, want: "https://example.com/blog/"},
		{name: "post", baseURL: "https://example.com", kind: Post, slug: "hello-world", want: "https://example.com/posts/hello-world.html"},
		{name: "post in subpath", baseURL: "https://example.com/blog", kind: Post, slug: "hello-world", want: "https://example.com/blog/posts/hello-world.html"},
		{name: "page", baseURL: "https://example.com/blog/", kind: Page, slug: "about", want: "https://example.com/blog/about.html"},
		{name: "nested slug", baseURL: "https://example.com", kind: Post, slug: "2024/hello", want: "https://example.com/posts/2024/hello.html"},
		{name: "no parameter or fragment", baseURL: "https://example.com", kind: Page, slug: "about", want: "https://example.com/about.html"},
		{name: "empty base url", baseURL: "", kind: Page, slug: "about", want: "/about.html"},
		{name: "empty base url index", baseURL: "", kind: Index, want: "/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Canonical(tt.baseURL, tt.kind, tt.slug); got != tt.want {
				t.Errorf("Canonical(%q, %v, %q) = %q, want %q", tt.baseURL, tt.kind, tt.slug, got, tt.want)
			}
		})
	}
}

func TestCanonicalForExtensionless(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		kind    Kind
		slug    string
		want    string
	}{
		{name: "index", baseURL: "https://example.com", kind: Index, want: "https://example.com/"},
		{name: "index in subpath", baseURL: "https://example.com/blog/", kind: Index, want: "https://example.com/blog/"},
		{name: "post", baseURL: "https://example.com", kind: Post, slug: "hello-world", want: "https://example.com/posts/hello-world"},
		{name: "post in subpath", baseURL: "https://example.com/blog", kind: Post, slug: "hello-world", want: "https://example.com/blog/posts/hello-world"},
		{name: "page", baseURL: "https://example.com/blog/", kind: Page, slug: "about", want: "https://example.com/blog/about"},
		{name: "nested slug", baseURL: "https://example.com", kind: Post, slug: "2024/hello", want: "https://example.com/posts/2024/hello"},
		{name: "empty base url", baseURL: "", kind: Page, slug: "about", want: "/about"},
		{name: "empty base url index", baseURL: "", kind: Index, want: "/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CanonicalFor(tt.baseURL, Extensionless, tt.kind, tt.slug); got != tt.want {
				t.Errorf("CanonicalFor(%q, Extensionless, %v, %q) = %q, want %q", tt.baseURL, tt.kind, tt.slug, got, tt.want)
			}
		})
	}
}

func TestStyleOf(t *testing.T) {
	if got := StyleOf(false); got != HTML {
		t.Errorf("StyleOf(false) = %v, want HTML", got)
	}
	if got := StyleOf(true); got != Extensionless {
		t.Errorf("StyleOf(true) = %v, want Extensionless", got)
	}
}

func TestJoin(t *testing.T) {
	tests := []struct {
		baseURL string
		rel     string
		want    string
	}{
		{baseURL: "https://example.com", rel: "feed.xml", want: "https://example.com/feed.xml"},
		{baseURL: "https://example.com/", rel: "feed.xml", want: "https://example.com/feed.xml"},
		{baseURL: "https://example.com/blog/", rel: "sitemap.xml", want: "https://example.com/blog/sitemap.xml"},
		{baseURL: "https://example.com/blog", rel: "/sitemap.xml", want: "https://example.com/blog/sitemap.xml"},
		{baseURL: "", rel: "robots.txt", want: "/robots.txt"},
	}
	for _, tt := range tests {
		if got := Join(tt.baseURL, tt.rel); got != tt.want {
			t.Errorf("Join(%q, %q) = %q, want %q", tt.baseURL, tt.rel, got, tt.want)
		}
	}
}
