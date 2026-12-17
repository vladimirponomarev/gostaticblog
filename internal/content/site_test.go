package content

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeContentFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create dir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestSortPostsAndPublished(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2024, time.January, d, 0, 0, 0, 0, time.UTC) }
	posts := []*Post{
		{Slug: "older", Date: day(1)},
		{Slug: "draft", Date: day(3), Draft: true},
		{Slug: "newest", Date: day(5)},
	}

	SortPosts(posts)
	if posts[0].Slug != "newest" || posts[1].Slug != "draft" || posts[2].Slug != "older" {
		t.Fatalf("posts sorted as %q, %q, %q", posts[0].Slug, posts[1].Slug, posts[2].Slug)
	}

	published := Published(posts)
	if len(published) != 2 {
		t.Fatalf("Published returned %d posts, want 2", len(published))
	}
	if published[0].Slug != "newest" || published[1].Slug != "older" {
		t.Errorf("published order = %q, %q", published[0].Slug, published[1].Slug)
	}
	for _, post := range published {
		if post.Draft {
			t.Errorf("draft %q leaked into Published", post.Slug)
		}
	}
}

func TestSortPostsIsDeterministicForEqualDates(t *testing.T) {
	date := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	posts := []*Post{{Slug: "b", Date: date}, {Slug: "a", Date: date}}

	SortPosts(posts)
	if posts[0].Slug != "a" || posts[1].Slug != "b" {
		t.Errorf("equal dates sorted as %q, %q", posts[0].Slug, posts[1].Slug)
	}
}

func TestLoadSite(t *testing.T) {
	dir := t.TempDir()
	writeContentFile(t, filepath.Join(dir, "posts", "first.md"), "---\ntitle: First\ndate: 2024-01-01\n---\nOne\n")
	writeContentFile(t, filepath.Join(dir, "posts", "second.md"), "---\ntitle: Second\ndate: 2024-02-01\n---\nTwo\n")
	writeContentFile(t, filepath.Join(dir, "posts", "draft.md"), "---\ntitle: Draft\ndate: 2024-03-01\ndraft: true\n---\nHidden\n")
	writeContentFile(t, filepath.Join(dir, "pages", "about.md"), "---\ntitle: About\n---\nAbout\n")

	site, err := LoadSite(dir)
	if err != nil {
		t.Fatalf("LoadSite: %v", err)
	}

	if len(site.Posts) != 3 {
		t.Fatalf("loaded %d posts, want 3", len(site.Posts))
	}
	if site.Posts[0].Title != "Draft" || site.Posts[1].Title != "Second" || site.Posts[2].Title != "First" {
		t.Errorf("posts not sorted newest first: %q, %q, %q",
			site.Posts[0].Title, site.Posts[1].Title, site.Posts[2].Title)
	}
	if len(site.Pages) != 1 || site.Pages[0].Slug != "about" {
		t.Errorf("unexpected pages: %+v", site.Pages)
	}
	if got := len(Published(site.Posts)); got != 2 {
		t.Errorf("published posts = %d, want 2 (draft excluded)", got)
	}
}

func TestLoadSiteWithoutPostsDir(t *testing.T) {
	dir := t.TempDir()
	writeContentFile(t, filepath.Join(dir, "pages", "about.md"), "---\ntitle: About\n---\nAbout\n")

	site, err := LoadSite(dir)
	if err != nil {
		t.Fatalf("LoadSite: %v", err)
	}
	if len(site.Posts) != 0 || len(site.Pages) != 1 {
		t.Errorf("unexpected site: %+v", site)
	}
}

func TestLoadSiteMissingContentDir(t *testing.T) {
	if _, err := LoadSite(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected an error for a missing content directory")
	}
}

func TestLoadPostsDuplicateSlug(t *testing.T) {
	dir := t.TempDir()
	writeContentFile(t, filepath.Join(dir, "one.md"), "---\nslug: same\n---\nOne\n")
	writeContentFile(t, filepath.Join(dir, "two.md"), "---\nslug: same\n---\nTwo\n")

	if _, err := LoadPosts(dir); err == nil {
		t.Fatal("expected an error for a duplicate slug")
	}
}
