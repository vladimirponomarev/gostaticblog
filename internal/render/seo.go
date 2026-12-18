package render

import "strings"

// Open Graph object types emitted as og:type.
const (
	TypeWebsite = "website"
	TypeArticle = "article"
)

// Twitter card types emitted as twitter:card.
const (
	CardSummary           = "summary"
	CardSummaryLargeImage = "summary_large_image"
)

// SEO is the metadata rendered into the <head> of a page: Open Graph, Twitter
// Cards, the meta description and the canonical URL. Optional values are empty
// when unknown, and the template skips them, so an empty tag never appears.
type SEO struct {
	// Type is the Open Graph object type: TypeWebsite or TypeArticle.
	Type string
	// Title is og:title and twitter:title.
	Title string
	// URL is og:url and the canonical absolute URL of the page. It is built by
	// siteurl via SiteInfo.canonical, the same helper that feeds the sitemap and
	// robots.txt; the template omits <link rel="canonical"> when NoIndex is set.
	URL string
	// SiteName is og:site_name.
	SiteName string
	// Description is og:description, twitter:description and the meta
	// description. Empty means "no description anywhere".
	Description string
	// Image is og:image and twitter:image, an absolute URL.
	Image string
	// Locale is og:locale, for example "en_US". Empty means "not configured".
	Locale string
	// PublishedTime is article:published_time in RFC 3339, for posts with a date.
	PublishedTime string
	// ModifiedTime is article:modified_time in RFC 3339, for posts with a
	// publication or update date: "updated" falls back to "date".
	ModifiedTime string
	// Author is article:author, for posts with an author.
	Author string
	// Tags become one article:tag per entry.
	Tags []string
	// TwitterCard is twitter:card: summary or summary_large_image.
	TwitterCard string
	// TwitterSite is twitter:site, the account of the whole site.
	TwitterSite string
	// TwitterCreator is twitter:creator, the account of the post author.
	TwitterCreator string
	// NoIndex adds <meta name="robots" content="noindex">, used by 404.html.
	NoIndex bool
}

// seoFor builds the metadata of one document from its front matter values and
// the site defaults: a missing title falls back to siteTitle, a missing
// description to seo.description, a missing image to seo.image and a missing
// Twitter account to seo.twitter.creator. pageURL must already be absolute.
func (r *Renderer) seoFor(kind, title, description, image, twitter, pageURL string) SEO {
	if strings.TrimSpace(title) == "" {
		title = r.site.Title
	}
	description = strings.TrimSpace(description)
	if description == "" {
		description = r.site.SEO.Description
	}
	imageURL := AbsoluteURL(r.site.BaseURL, image)
	if imageURL == "" {
		imageURL = r.site.SEO.Image
	}
	creator := normalizeHandle(twitter)
	if creator == "" {
		creator = r.site.SEO.TwitterCreator
	}

	return SEO{
		Type:           kind,
		Title:          title,
		URL:            pageURL,
		SiteName:       r.site.Title,
		Description:    description,
		Image:          imageURL,
		Locale:         r.site.SEO.Locale,
		TwitterCard:    cardFor(imageURL),
		TwitterSite:    r.site.SEO.TwitterSite,
		TwitterCreator: creator,
	}
}

// cardFor picks the Twitter card type: a large image needs an image, otherwise
// Twitter falls back to the compact summary card.
func cardFor(image string) string {
	if strings.TrimSpace(image) != "" {
		return CardSummaryLargeImage
	}
	return CardSummary
}
