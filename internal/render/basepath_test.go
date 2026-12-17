package render

import "testing"

func TestBasePath(t *testing.T) {
	tests := []struct {
		baseURL string
		want    string
	}{
		{baseURL: "", want: "/"},
		{baseURL: "https://example.com", want: "/"},
		{baseURL: "https://example.com/", want: "/"},
		{baseURL: "https://example.com/blog", want: "/blog/"},
		{baseURL: "https://example.com/blog/", want: "/blog/"},
		{baseURL: "https://example.com/a/b", want: "/a/b/"},
	}

	for _, tt := range tests {
		if got := BasePath(tt.baseURL); got != tt.want {
			t.Errorf("BasePath(%q) = %q, want %q", tt.baseURL, got, tt.want)
		}
	}
}

func TestNewSiteInfo(t *testing.T) {
	site := NewSiteInfo("Blog", "https://example.com/blog")
	if site.Title != "Blog" || site.BasePath != "/blog/" || site.Year == 0 {
		t.Errorf("unexpected site info: %+v", site)
	}
	if site.FeedURL != "" {
		t.Errorf("FeedURL = %q, want it empty until a feed is configured", site.FeedURL)
	}
}

func TestSiteInfoWithFeed(t *testing.T) {
	site := NewSiteInfo("Blog", "https://example.com/blog").WithFeed(" https://example.com/blog/feed.xml ")

	if site.FeedURL != "https://example.com/blog/feed.xml" {
		t.Errorf("FeedURL = %q", site.FeedURL)
	}
	if site.BasePath != "/blog/" || site.Title != "Blog" {
		t.Errorf("WithFeed changed unrelated fields: %+v", site)
	}
	if got := site.WithFeed("").FeedURL; got != "" {
		t.Errorf("WithFeed(\"\") FeedURL = %q, want empty", got)
	}
}
