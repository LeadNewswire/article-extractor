package extractor

import "time"

// Article represents the extracted article data.
type Article struct {
	// Title is the article title
	Title string `json:"title"`

	// Content is the cleaned HTML content
	Content string `json:"content"`

	// TextContent is the plain text content
	TextContent string `json:"textContent"`

	// Excerpt is a short summary/excerpt of the article
	Excerpt string `json:"excerpt"`

	// Author is the article author
	Author string `json:"author,omitempty"`

	// SiteName is the publishing site / media name (e.g. "The Motley Fool").
	// Sourced from og:site_name, JSON-LD publisher.name, application-name, or
	// twitter:site, in that order. Empty when the page exposes no such metadata.
	SiteName string `json:"siteName,omitempty"`

	// PublishedAt is the article publication date
	PublishedAt *time.Time `json:"publishedAt,omitempty"`

	// LeadImage is the main article image
	LeadImage *Image `json:"leadImage,omitempty"`

	// InlineImages is the ordered list of images embedded in the article body.
	// URLs are absolute when a baseURL was provided. Captured for downstream
	// reference and analysis; not deduplicated against LeadImage (a consumer
	// that wants distinct lists can compare URLs).
	InlineImages []*Image `json:"inlineImages,omitempty"`

	// Links is the ordered list of hyperlinks in the article body: absolute
	// http(s) targets with their anchor text, deduplicated by URL. TextContent
	// keeps only the anchor text, so without this list a page that says "see
	// the agency's announcement" loses the one thing a reader could follow.
	// Links back to the page itself and to same-page fragments are omitted.
	Links []*Link `json:"links,omitempty"`

	// URL is the source URL
	URL string `json:"url,omitempty"`

	// WordCount is the number of words in the article
	WordCount int `json:"wordCount"`

	// Score is the extraction score of the content
	Score float64 `json:"score"`

	// Confidence is the confidence level (0-1)
	Confidence float64 `json:"confidence"`
}

// Image represents an image in the article.
type Image struct {
	// URL is the image source URL
	URL string `json:"url"`

	// Width is the image width in pixels
	Width int `json:"width,omitempty"`

	// Height is the image height in pixels
	Height int `json:"height,omitempty"`

	// Alt is the alternative text
	Alt string `json:"alt,omitempty"`

	// Caption is the visible caption associated with the image (e.g. the
	// content of an accompanying <figcaption> or an italic line that
	// immediately follows). Empty when no caption could be inferred.
	Caption string `json:"caption,omitempty"`
}

// Link is a hyperlink found in the article body.
type Link struct {
	// URL is the absolute link target
	URL string `json:"url"`

	// Text is the anchor text with whitespace collapsed
	Text string `json:"text"`
}
