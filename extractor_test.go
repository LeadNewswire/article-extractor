package extractor

import (
	"strings"
	"testing"
)

func TestExtract_SimpleArticle(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<head>
	<title>Test Article - Test Site</title>
	<meta property="og:title" content="Test Article">
	<meta name="author" content="John Doe">
</head>
<body>
	<header>
		<nav>Navigation</nav>
	</header>
	<article>
		<h1>Test Article Title</h1>
		<p class="byline">By John Doe</p>
		<p>This is the first paragraph of the article. It contains enough text to be considered meaningful content for extraction purposes. We need to have substantial content here.</p>
		<p>This is the second paragraph with more content. The extractor should be able to identify this as the main content area based on the scoring algorithm that evaluates text density and structure.</p>
		<p>The third paragraph continues the article with additional information. Good articles typically have multiple paragraphs with substantial content that tells a complete story.</p>
	</article>
	<aside>
		<h3>Related Articles</h3>
		<ul>
			<li><a href="#">Link 1</a></li>
			<li><a href="#">Link 2</a></li>
		</ul>
	</aside>
	<footer>Footer content</footer>
</body>
</html>`

	ext := New()
	article, err := ext.Extract(html)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	// Check title
	if article.Title != "Test Article" {
		t.Errorf("Expected title 'Test Article', got '%s'", article.Title)
	}

	// Check author
	if article.Author != "John Doe" {
		t.Errorf("Expected author 'John Doe', got '%s'", article.Author)
	}

	// Check content contains paragraphs
	if !strings.Contains(article.TextContent, "first paragraph") {
		t.Error("Content should contain 'first paragraph'")
	}

	// Check that navigation/sidebar is removed
	if strings.Contains(article.TextContent, "Navigation") {
		t.Error("Content should not contain navigation")
	}

	if strings.Contains(article.TextContent, "Related Articles") {
		t.Error("Content should not contain sidebar content")
	}

	// Check word count
	if article.WordCount == 0 {
		t.Error("Word count should be greater than 0")
	}

	// Check confidence
	if article.Confidence <= 0 || article.Confidence > 1 {
		t.Errorf("Confidence should be between 0 and 1, got %f", article.Confidence)
	}
}

func TestExtract_ArticleWithDivs(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<head>
	<title>Div Article</title>
</head>
<body>
	<div class="content">
		<div class="article-body">
			<p>First paragraph of the div-based article. This should be detected as content despite being nested in divs rather than an article element.</p>
			<p>Second paragraph with more information. The scoring algorithm should recognize this div as containing the main content based on text density.</p>
			<p>Third paragraph to ensure we have enough content for proper extraction and testing of the algorithm.</p>
		</div>
	</div>
	<div class="sidebar">
		<a href="#">Link 1</a>
		<a href="#">Link 2</a>
		<a href="#">Link 3</a>
	</div>
</body>
</html>`

	ext := New()
	article, err := ext.Extract(html)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	// Check content
	if !strings.Contains(article.TextContent, "div-based article") {
		t.Error("Content should contain article text")
	}

	// Check that sidebar with high link density is not included
	if strings.Contains(article.TextContent, "Link 1") && strings.Contains(article.TextContent, "Link 2") && strings.Contains(article.TextContent, "Link 3") {
		t.Error("Content should not contain sidebar links")
	}
}

func TestExtract_NoContent(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<head>
	<title>Empty Page</title>
</head>
<body>
	<nav>Navigation only</nav>
</body>
</html>`

	ext := New()
	_, err := ext.Extract(html)
	if err == nil {
		t.Error("Expected error for page with no content")
	}
}

func TestExtract_SchemaOrgArticle(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<head>
	<title>Schema.org Article</title>
	<script type="application/ld+json">
	{
		"@type": "Article",
		"headline": "Schema Article Title",
		"author": {"@type": "Person", "name": "Jane Smith"},
		"datePublished": "2024-01-15T10:00:00Z"
	}
	</script>
</head>
<body>
	<article itemscope itemtype="http://schema.org/Article">
		<h1 itemprop="headline">Schema Article Title</h1>
		<p>This is an article with schema.org markup. The extractor should be able to extract metadata from the JSON-LD script and recognize the article structure.</p>
		<p>The second paragraph provides more content for the extraction algorithm to work with. Schema.org markup should boost the confidence score.</p>
		<p>Third paragraph ensures we have adequate content length for successful extraction.</p>
	</article>
</body>
</html>`

	ext := New()
	article, err := ext.Extract(html)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	// Check title from schema
	if article.Title != "Schema Article Title" {
		t.Errorf("Expected title 'Schema Article Title', got '%s'", article.Title)
	}

	// Check author from schema
	if article.Author != "Jane Smith" {
		t.Errorf("Expected author 'Jane Smith', got '%s'", article.Author)
	}

	// Check date was extracted
	if article.PublishedAt == nil {
		t.Error("Expected publication date to be extracted")
	}
}

func TestExtract_WithMinContentLength(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<body>
	<article>
		<p>Short content.</p>
	</article>
</body>
</html>`

	ext := New(WithMinContentLength(500))
	_, err := ext.Extract(html)
	if err == nil {
		t.Error("Expected error when content is shorter than minimum")
	}
}

func TestExtract_LeadImage(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<head>
	<meta property="og:image" content="https://example.com/image.jpg">
	<meta property="og:image:width" content="800">
	<meta property="og:image:height" content="600">
</head>
<body>
	<article>
		<p>This is an article with a lead image specified via Open Graph tags. The extractor should be able to identify and extract this metadata.</p>
		<p>Second paragraph for adequate content length. The lead image is an important piece of metadata for article display.</p>
		<p>Third paragraph to meet content requirements.</p>
	</article>
</body>
</html>`

	ext := New()
	article, err := ext.Extract(html)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	// Check lead image
	if article.LeadImage == nil {
		t.Fatal("Expected lead image to be extracted")
	}

	if article.LeadImage.URL != "https://example.com/image.jpg" {
		t.Errorf("Expected image URL 'https://example.com/image.jpg', got '%s'", article.LeadImage.URL)
	}

	if article.LeadImage.Width != 800 {
		t.Errorf("Expected image width 800, got %d", article.LeadImage.Width)
	}

	if article.LeadImage.Height != 600 {
		t.Errorf("Expected image height 600, got %d", article.LeadImage.Height)
	}
}

func TestExtract_InlineImages(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<body>
	<article>
		<p>Lead-in paragraph with enough text to satisfy the minimum content length requirement so the extractor will accept this article body without complaint.</p>
		<figure>
			<img src="https://example.com/photo-a.jpg" alt="A photo">
			<figcaption>Photographer credit: Jane Doe / Reuters</figcaption>
		</figure>
		<p>A middle paragraph that adds enough prose to reach the threshold the scorer cares about. We need a few sentences here, not a single line.</p>
		<img src="https://example.com/photo-b.jpg" alt="B photo">
		<em>Caption for photo B, in italic style after the image.</em>
		<p>Closing paragraph rounding out the article body with additional words so the extraction does not bail early on length checks.</p>
	</article>
</body>
</html>`

	ext := New()
	article, err := ext.Extract(html)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	if len(article.InlineImages) != 2 {
		t.Fatalf("Expected 2 inline images, got %d", len(article.InlineImages))
	}

	a := article.InlineImages[0]
	if a.URL != "https://example.com/photo-a.jpg" {
		t.Errorf("First image URL wrong: %s", a.URL)
	}
	if !strings.Contains(a.Caption, "Jane Doe") {
		t.Errorf("First image should have figcaption, got: %q", a.Caption)
	}

	b := article.InlineImages[1]
	if b.URL != "https://example.com/photo-b.jpg" {
		t.Errorf("Second image URL wrong: %s", b.URL)
	}
	if !strings.Contains(b.Caption, "italic style") {
		t.Errorf("Second image should pick up italic caption, got: %q", b.Caption)
	}
}

func TestExtract_RemovesHiddenElements(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<body>
	<article>
		<p>Visible content that should be extracted. This is the main article content.</p>
		<div style="display: none;">Hidden content that should be removed.</div>
		<p>More visible content in the article.</p>
		<div hidden>Another hidden element.</div>
		<p>Final paragraph of visible content.</p>
	</article>
</body>
</html>`

	ext := New()
	article, err := ext.Extract(html)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	// Check that hidden content is removed
	if strings.Contains(article.TextContent, "Hidden content") {
		t.Error("Content should not contain hidden elements")
	}

	if strings.Contains(article.TextContent, "Another hidden") {
		t.Error("Content should not contain hidden attribute elements")
	}

	// Check that visible content is present
	if !strings.Contains(article.TextContent, "Visible content") {
		t.Error("Content should contain visible content")
	}
}

func TestExtract_Excerpt(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<body>
	<article>
		<p>This is a long article with many paragraphs. The extractor should generate a meaningful excerpt from the beginning of the content.</p>
		<p>Second paragraph with more content.</p>
		<p>Third paragraph continues the story.</p>
	</article>
</body>
</html>`

	ext := New()
	article, err := ext.Extract(html)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	// Check excerpt exists
	if article.Excerpt == "" {
		t.Error("Expected excerpt to be generated")
	}

	// Check excerpt is not too long
	if len(article.Excerpt) > 250 {
		t.Errorf("Excerpt too long: %d characters", len(article.Excerpt))
	}
}

func TestExtract_Links(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<body>
	<article>
		<p>The agency published the <a href="/notices/2026-11-01">full   notice</a> this morning, along with enough explanatory text to satisfy the minimum content length requirement.</p>
		<p>Applications open next week through the <a href="https://apply.example.gov/form">online portal</a>; see also the <a href="https://news.example.com/story#comments">comments</a> and the <a href="#top">top of page</a>.</p>
		<p>Readers can email <a href="mailto:press@example.gov">the press office</a> or revisit the <a href="/notices/2026-11-01">notice</a> again, and a closing sentence pads the article body.</p>
		<p><a href="javascript:void(0)">Share</a> <a href="https://apply.example.gov/form"><img src="https://example.com/x.png"></a></p>
	</article>
</body>
</html>`

	ext := New()
	article, err := ext.ExtractWithURL(html, "https://news.example.com/story")
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	want := []Link{
		{URL: "https://news.example.com/notices/2026-11-01", Text: "full notice"},
		{URL: "https://apply.example.gov/form", Text: "online portal"},
	}
	if len(article.Links) != len(want) {
		for _, l := range article.Links {
			t.Logf("got link %q %q", l.URL, l.Text)
		}
		t.Fatalf("Expected %d links, got %d", len(want), len(article.Links))
	}
	for i, w := range want {
		if *article.Links[i] != w {
			t.Errorf("link %d = %+v, want %+v", i, *article.Links[i], w)
		}
	}
}

// MJH sites (onclive, cancernetwork, ajmc…) render the body as two blocks with
// the same class, each in its own wrapper, with a widget between them. The
// scorer picks the larger second block; the lead paragraph and its paper link
// sit in the first and used to be dropped. The body must stay over 1500
// characters, or ancestor expansion's paragraph-only fallback hides the bug.
func TestExtract_SplitBodyBlocks(t *testing.T) {
	para := func(s string) string {
		return `<p>` + s + ` The investigators reported the results in detail, describing the cohort, the follow-up period, and the statistical methods used, and they noted several limitations of the design.</p>`
	}
	html := `<!DOCTYPE html><html><head><title>Split</title></head><body>
<main><div class="grid">
  <div class="cell"><h1>Skipped Dental Visits Linked to Lower Screening</h1></div>
  <div class="cell ad"><div>Advertisement</div></div>
  <div class="cell"><div id="block-content" class="w-full blockContent">
    <p>Adults who had not seen a dentist were more likely to be behind on screening, according to an analysis published in <a href="https://link.springer.com/article/10.1007/s10552-026-02292-4">Cancer Causes &amp; Control</a>.</p>
    ` + para("Researchers noted that healthy behaviors do not occur in isolation.") + `
  </div></div>
  <div class="cell"><div class="widget">Interact with this article Ask Scout! Ask questions, get summaries.</div></div>
  <div class="cell"><div id="block-content" class="w-full blockContent">
    ` + para("The primary outcome was screening adherence.") + para("Among respondents, a third were not up to date.") +
		para("The association was strongest among higher-income adults.") + para("The authors called for dental and medical coordination.") +
		para("Survey weights accounted for selection and nonresponse bias.") + para("Sensitivity analyses produced consistent estimates.") +
		para("Income and education modified the association.") + para("Future work will examine causal pathways.") + `
  </div></div>
  <div class="cell"><div class="related"><h3>Related to this article</h3><a href="/view/a">Other story one</a><a href="/view/b">Other story two</a></div></div>
</div></main></body></html>`

	article, err := New().ExtractWithURL(html, "https://www.ajmc.com/view/x")
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	text := article.TextContent
	if !strings.HasPrefix(strings.TrimSpace(text), "Adults who had not seen a dentist") {
		t.Errorf("lead block missing; text starts %q", text[:min(80, len(text))])
	}
	if !strings.Contains(text, "The authors called for dental") {
		t.Error("second block missing")
	}
	for _, noise := range []string{"Advertisement", "Ask Scout", "Related to this article", "Other story"} {
		if strings.Contains(text, noise) {
			t.Errorf("text contains %q", noise)
		}
	}
	found := false
	for _, l := range article.Links {
		if strings.Contains(l.URL, "10.1007/s10552-026-02292-4") {
			found = true
		}
	}
	if !found {
		t.Errorf("paper link missing from Links: %+v", article.Links)
	}
}

// BBC wraps every paragraph and every subhead in its own container; the
// subheads use a different class. Merged output keeps both, in order, with
// paragraph breaks, and leaves the related-stories rail out. The body stays
// over 1500 characters so ancestor expansion cannot paper over a lost block.
func TestExtract_SplitBodyKeepsSubheads(t *testing.T) {
	block := func(s string) string {
		return `<div class="container"><div class="grid"><div class="item body"><p>` + s + ` Officials described the decision in detail and said further guidance would follow later this year after a review of the evidence, adding that patients and their families would be consulted throughout the process.</p></div></div></div>`
	}
	html := `<!DOCTYPE html><html><head><title>BBC</title></head><body><main><article>
<div class="container"><div class="grid"><div class="item head"><h1>Mothers call for cancer drug to be fast-tracked</h1></div></div></div>
` + block("Two mothers living with pancreatic cancer are calling for a new drug to be fast-tracked.") + `
<div class="container"><div class="grid"><div class="item body"><p>Experts have called it <a href="https://www.bbc.co.uk/news/articles/abc">the biggest breakthrough in decades</a>.</p></div></div></div>
` + block("Morwenna was diagnosed in November 2025.") + `
<div class="container"><div class="grid"><div class="item sub"><h2>What is daraxonrasib?</h2></div></div></div>
` + block("Daraxonrasib is a pill that blocks a protein that drives most pancreatic tumours.") +
		block("In a trial, patients taking it lived longer than those on chemotherapy.") +
		block("The regulator said it would publish guidance closer to the licence.") +
		block("The health department has been contacted for comment.") + `
<div class="container"><div class="grid"><div class="item links"><h3>Related</h3><a href="/a">Killers lose appeals</a><a href="/b">Teens worry about ban</a></div></div></div>
</article></main></body></html>`

	article, err := New().ExtractWithURL(html, "https://www.bbc.com/news/articles/x")
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	text := article.TextContent
	for _, want := range []string{"Two mothers living", "Experts have called it", "What is daraxonrasib?", "contacted for comment"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Index(text, "What is daraxonrasib?") > strings.Index(text, "Daraxonrasib is a pill") {
		t.Error("subhead out of order")
	}
	if !strings.Contains(text, "fast-tracked.") || strings.Contains(text, "year.Experts") {
		t.Errorf("paragraphs run together: %q", text[:min(400, len(text))])
	}
	for _, noise := range []string{"Killers lose appeals", "Related"} {
		if strings.Contains(text, noise) {
			t.Errorf("text contains %q", noise)
		}
	}
}
