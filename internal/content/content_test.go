package content

import (
	"strings"
	"testing"
	"time"
)

func TestParseFrontMatterValid(t *testing.T) {
	src := []byte(`---
title: "Привет, мир"
date: 2024-01-15
slug: hello-world
draft: false
description: "Первый пост на новом блоге."
layout: post
---

Тело **поста**.
`)

	fm, body, err := ParseFrontMatter(src)
	if err != nil {
		t.Fatalf("ParseFrontMatter: %v", err)
	}

	if fm.Title != "Привет, мир" {
		t.Errorf("Title = %q", fm.Title)
	}
	if got := fm.Date.Format("2006-01-02"); got != "2024-01-15" {
		t.Errorf("Date = %q, want 2024-01-15", got)
	}
	if fm.Slug != "hello-world" || fm.Description != "Первый пост на новом блоге." || fm.Layout != "post" {
		t.Errorf("unexpected front matter: %+v", fm)
	}
	if fm.Draft {
		t.Error("Draft = true, want false")
	}
	if !strings.Contains(string(body), "Тело **поста**.") {
		t.Errorf("body = %q", body)
	}
	if strings.Contains(string(body), "title:") {
		t.Errorf("body still contains front matter: %q", body)
	}
}

func TestParseFrontMatterQuotedDate(t *testing.T) {
	fm, _, err := ParseFrontMatter([]byte("---\ndate: \"2024-01-15\"\n---\nBody\n"))
	if err != nil {
		t.Fatalf("ParseFrontMatter: %v", err)
	}
	if got := fm.Date.Format("2006-01-02"); got != "2024-01-15" {
		t.Errorf("Date = %q, want 2024-01-15", got)
	}
}

func TestParseFrontMatterInvalidYAML(t *testing.T) {
	src := []byte("---\ntitle: [broken\n---\nBody\n")
	if _, _, err := ParseFrontMatter(src); err == nil {
		t.Fatal("expected an error for invalid front matter")
	}
}

func TestParseFrontMatterInvalidDate(t *testing.T) {
	src := []byte("---\ndate: not-a-date\n---\nBody\n")
	if _, _, err := ParseFrontMatter(src); err == nil {
		t.Fatal("expected an error for an invalid date")
	}
}

func TestParseFrontMatterMissing(t *testing.T) {
	src := []byte("# Title\n\nNo front matter here.\n")

	fm, body, err := ParseFrontMatter(src)
	if err != nil {
		t.Fatalf("ParseFrontMatter: %v", err)
	}
	if fm.Title != "" || fm.Slug != "" || !fm.Date.IsZero() {
		t.Errorf("expected empty front matter, got %+v", fm)
	}
	if string(body) != string(src) {
		t.Errorf("body = %q, want the whole document", body)
	}
}

func TestParseFrontMatterUnterminated(t *testing.T) {
	if _, _, err := ParseFrontMatter([]byte("---\ntitle: x\n")); err == nil {
		t.Fatal("expected an error for an unterminated front matter block")
	}
}

func TestParsePostDefaults(t *testing.T) {
	post, err := ParsePost("2024-01-15-my-post.md", []byte("---\ntitle: My Post\n---\nBody\n"))
	if err != nil {
		t.Fatalf("ParsePost: %v", err)
	}

	if post.Slug != "2024-01-15-my-post" {
		t.Errorf("Slug = %q, want slug from file name", post.Slug)
	}
	if post.Layout != DefaultPostLayout {
		t.Errorf("Layout = %q, want %q", post.Layout, DefaultPostLayout)
	}
	if !strings.Contains(post.HTML, "<p>Body</p>") {
		t.Errorf("HTML = %q", post.HTML)
	}
}

func TestParsePageDefaults(t *testing.T) {
	page, err := ParsePage("about.md", []byte("---\ntitle: About\n---\nAbout text\n"))
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}

	if page.Slug != "about" {
		t.Errorf("Slug = %q, want %q", page.Slug, "about")
	}
	if page.Layout != DefaultPageLayout {
		t.Errorf("Layout = %q, want %q", page.Layout, DefaultPageLayout)
	}
	if !strings.Contains(page.HTML, "About text") {
		t.Errorf("HTML = %q", page.HTML)
	}
}

func TestParsePostRejectsUnsafeSlug(t *testing.T) {
	_, err := ParsePost("evil.md", []byte("---\nslug: ../../etc/passwd\n---\nBody\n"))
	if err == nil {
		t.Fatal("expected an error for a path traversal slug")
	}
}

func TestMarkdownHeadingAnchors(t *testing.T) {
	html, err := MarkdownToHTML([]byte("## Hello World\n"))
	if err != nil {
		t.Fatalf("MarkdownToHTML: %v", err)
	}
	if !strings.Contains(html, `id="hello-world"`) {
		t.Errorf("heading anchor missing: %q", html)
	}
}

func TestParsePostFeedFields(t *testing.T) {
	post, err := ParsePost("feed-post.md", []byte(`---
title: "Feed Post"
date: 2024-01-15
updated: 2024-02-20T10:30:00Z
author: "Jane Doe"
tags:
  - go
  - " static site "
  - ""
---

Body
`))
	if err != nil {
		t.Fatalf("ParsePost: %v", err)
	}

	if post.Author != "Jane Doe" {
		t.Errorf("Author = %q", post.Author)
	}
	if len(post.Tags) != 2 || post.Tags[0] != "go" || post.Tags[1] != "static site" {
		t.Errorf("Tags = %v, want trimmed non-empty tags", post.Tags)
	}
	if got := post.Updated.Format(time.RFC3339); got != "2024-02-20T10:30:00Z" {
		t.Errorf("Updated = %q", got)
	}
	if got := post.UpdatedAt().Format(time.RFC3339); got != "2024-02-20T10:30:00Z" {
		t.Errorf("UpdatedAt() = %q, want the updated timestamp", got)
	}
}

func TestParsePostCommaSeparatedTags(t *testing.T) {
	post, err := ParsePost("tags.md", []byte(`---
title: "Tags"
tags: go, static site, web, dev, go, ,
---

Body
`))
	if err != nil {
		t.Fatalf("ParsePost: %v", err)
	}

	want := []string{"go", "static site", "web", "dev"}
	if len(post.Tags) != len(want) {
		t.Fatalf("Tags = %v, want %v", post.Tags, want)
	}
	for i, tag := range want {
		if post.Tags[i] != tag {
			t.Errorf("Tags[%d] = %q, want %q", i, post.Tags[i], tag)
		}
	}
}

func TestParsePostQuotedCommaSeparatedTags(t *testing.T) {
	post, err := ParsePost("quoted-tags.md", []byte("---\ntitle: Quoted tags\ntags: \"go, static site\"\n---\nBody\n"))
	if err != nil {
		t.Fatalf("ParsePost: %v", err)
	}

	want := []string{"go", "static site"}
	if len(post.Tags) != len(want) || post.Tags[0] != want[0] || post.Tags[1] != want[1] {
		t.Errorf("Tags = %v, want %v", post.Tags, want)
	}
}

func TestParsePostTagsMissing(t *testing.T) {
	post, err := ParsePost("no-tags.md", []byte("---\ntitle: No tags\ntags:\n---\nBody\n"))
	if err != nil {
		t.Fatalf("ParsePost: %v", err)
	}
	if post.Tags != nil {
		t.Errorf("Tags = %v, want nil", post.Tags)
	}

	post, err = ParsePost("empty-tags.md", []byte("---\ntitle: Empty tags\ntags: []\n---\nBody\n"))
	if err != nil {
		t.Fatalf("ParsePost: %v", err)
	}
	if post.Tags != nil {
		t.Errorf("Tags = %v, want nil", post.Tags)
	}
}

func TestParsePostRejectsNonStringTags(t *testing.T) {
	_, err := ParsePost("bad-tags.md", []byte("---\ntitle: Bad tags\ntags:\n  - [nested]\n---\nBody\n"))
	if err == nil {
		t.Fatal("expected an error for non-string tags")
	}
	if !strings.Contains(err.Error(), "tags") {
		t.Errorf("error = %v, want it to mention tags", err)
	}
}

func TestParsePostSEOfields(t *testing.T) {
	post, err := ParsePost("seo-post.md", []byte(`---
title: "SEO Post"
description: "What the post is about."
image: " covers/post.png "
twitter: " @janedoe "
---

Body
`))
	if err != nil {
		t.Fatalf("ParsePost: %v", err)
	}

	if post.Description != "What the post is about." {
		t.Errorf("Description = %q", post.Description)
	}
	if post.Image != "covers/post.png" {
		t.Errorf("Image = %q, want the trimmed path", post.Image)
	}
	if post.Twitter != "@janedoe" {
		t.Errorf("Twitter = %q, want the trimmed handle", post.Twitter)
	}
}

func TestParsePageSEOfields(t *testing.T) {
	page, err := ParsePage("about.md", []byte(`---
title: "About"
description: "About this site."
image: "covers/about.png"
twitter: "@janedoe"
---

Body
`))
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}

	if page.Description != "About this site." {
		t.Errorf("Description = %q", page.Description)
	}
	if page.Image != "covers/about.png" || page.Twitter != "@janedoe" {
		t.Errorf("Image/Twitter = %q / %q", page.Image, page.Twitter)
	}
}

func TestParsePostUpdatedAtFallsBackToDate(t *testing.T) {
	post, err := ParsePost("dated.md", []byte("---\ntitle: Dated\ndate: 2024-01-15\n---\nBody\n"))
	if err != nil {
		t.Fatalf("ParsePost: %v", err)
	}

	if !post.Updated.IsZero() {
		t.Errorf("Updated = %v, want the zero time", post.Updated)
	}
	if got := post.UpdatedAt().Format(time.RFC3339); got != "2024-01-15T00:00:00Z" {
		t.Errorf("UpdatedAt() = %q, want the publication date", got)
	}
	if post.Tags != nil {
		t.Errorf("Tags = %v, want nil when the front matter has none", post.Tags)
	}
}
