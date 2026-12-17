package build

import (
	"fmt"
	"strconv"

	"github.com/vladimirponomarev/gostaticblog/internal/content"
)

// paginationPlan describes how the published posts are split across the
// numbered listing pages posts/1.html ... posts/<Total>.html. Total is zero
// when the listing is not paginated: either pagination.pageSize is 0 or every
// post fits on the home page.
type paginationPlan struct {
	pageSize int
	total    int
}

// newPaginationPlan decides whether the listing is paginated. Pagination
// starts only when there are more posts than one page holds, so a blog with
// exactly pageSize posts keeps the plain index.
func newPaginationPlan(pageSize, postCount int) paginationPlan {
	if pageSize <= 0 || postCount <= pageSize {
		return paginationPlan{}
	}
	return paginationPlan{
		pageSize: pageSize,
		total:    (postCount + pageSize - 1) / pageSize,
	}
}

// paginated reports whether there is more than one listing page.
func (p paginationPlan) paginated() bool {
	return p.total > 0
}

// page returns the posts of the 1-based page number, keeping the newest-first
// order of content.Published. Without pagination the whole list is page 1.
func (p paginationPlan) page(posts []*content.Post, number int) []*content.Post {
	if !p.paginated() || number < 1 || number > p.total {
		return posts
	}
	start := (number - 1) * p.pageSize
	end := min(start+p.pageSize, len(posts))
	return posts[start:end]
}

// collision rejects a post whose slug is a page number: posts/1.html and the
// like would otherwise be written twice, with the post and the listing page
// fighting over the same file.
func (p paginationPlan) collision(posts []*content.Post) error {
	if !p.paginated() {
		return nil
	}

	slugs := make(map[string]struct{}, len(posts))
	for _, post := range posts {
		slugs[post.Slug] = struct{}{}
	}
	for number := 1; number <= p.total; number++ {
		slug := strconv.Itoa(number)
		if _, ok := slugs[slug]; ok {
			return fmt.Errorf("post slug %q collides with the pagination page posts/%s.html: rename the post or change pagination.pageSize", slug, slug)
		}
	}
	return nil
}
