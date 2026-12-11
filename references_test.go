package extractor

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

// refBody stays over 1500 characters so ancestor expansion does not take over.
const refBody = `<p>A newly identified cartilage-protecting protein could pave the way for a single injection that slows osteoarthritis, according to researchers who studied the protein in mice and human tissue.</p>
<p>The team found that the protein, produced in the joint lining, kept cartilage cells alive under inflammatory stress and reduced the breakdown of the surrounding matrix in several models.</p>
<p>In older animals, a single dose delivered into the knee preserved cartilage thickness for months and improved gait compared with untreated controls, the researchers reported.</p>
<p>The authors cautioned that the findings still need to be confirmed in clinical trials before the approach could be offered to patients with joint disease.</p>
<p>They also noted that the protein's effect on other tissues has not yet been studied, and that dosing in people may differ substantially from the dosing used in mice.</p>
<p>Joint specialists not involved in the work said the results were encouraging but stressed that many treatments that protect cartilage in rodents have not helped people.</p>
<p>The researchers plan to test longer-acting versions of the protein and to measure how long a single injection remains active in larger animals before seeking approval for trials.</p>
<p>Earlier work on related molecules had shown <a href="https://www.sciencedirect.com/science/article/pii/S1532046411001237">promising signals</a> but failed to reach the clinic because of short half-lives in the joint.</p>`

// sciencedaily puts the paper in a Journal Reference block outside the body's
// container; its link must reach Links. (appendReferenceLinks never touches the
// text; whether sibling merging pulls the block into TextContent depends on the
// page, and the real page keeps it out.)
func TestExtract_ReferenceBlockLinks(t *testing.T) {
	html := `<!DOCTYPE html><html><head><title>Story</title></head><body>
<main id="main"><div class="col-sm-7 main">
  <h1 id="headline">A single injection could help stop osteoarthritis</h1>
  <dl><dt>Source:</dt><dd id="source">National Research Council</dd></dl>
  <div class="row"><div class="col-md-8 col-md-push-4"><div class="fullstory">FULL STORY</div>
    <div id="story_text" class="hyphenate underline">` + refBody + `</div></div>
    <div class="col-md-4 col-md-pull-8"><div id="ad">Advertisement</div></div></div>
  <hr>
  <div id="story_source"><p><strong>Story Source:</strong></p><p><a href="https://www.nst.re.kr/press/123">Materials</a> provided by the institute.</p></div>
  <div id="journal_references"><p><strong>Journal Reference</strong>:</p><ol class="journal"><li>Kang E-J, et al. Protein X protects cartilage. <em>Nature Communications</em>, 2026; DOI: <a href="http://dx.doi.org/10.1038/s41467-026-69864-5">10.1038/s41467-026-69864-5</a></li></ol></div>
  <div id="citations"><p>Cite This Page:</p><a href="https://www.sciencedaily.com/releases/2026/11/261130004230.htm">ScienceDaily</a></div>
  <div id="share"><a href="https://www.facebook.com/sharer?u=x">Facebook</a></div>
  <div id="related_releases"><a href="https://www.sciencedaily.com/releases/2026/12/other.htm">Other story</a></div>
</div></main></body></html>`

	article, err := New().ExtractWithURL(html, "https://www.sciencedaily.com/releases/2026/11/261130004230.htm")
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	got := map[string]string{}
	for _, l := range article.Links {
		got[l.URL] = l.Text
	}
	for _, want := range []string{
		"http://dx.doi.org/10.1038/s41467-026-69864-5",
		"https://www.nst.re.kr/press/123",
		"https://www.sciencedirect.com/science/article/pii/S1532046411001237",
	} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing link %s; got %v", want, got)
		}
	}
	for u := range got {
		if strings.Contains(u, "facebook.com") || strings.Contains(u, "sciencedaily.com") {
			t.Errorf("unexpected link %s", u)
		}
	}
}

// Without a reference block nothing is added beyond the body's own links.
func TestExtract_NoReferenceBlock(t *testing.T) {
	html := `<!DOCTYPE html><html><head><title>Story</title></head><body>
<main><article><div id="text">` + refBody + `</div></article>
<aside><h3>More news</h3><a href="https://elsewhere.example/a">Elsewhere</a></aside></main></body></html>`
	article, err := New().ExtractWithURL(html, "https://news.example/story")
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(article.Links) != 1 {
		t.Errorf("Links = %+v, want only the body link", article.Links)
	}
}

// Photo credits and generic labels are not reference blocks; a sources block
// marked by id is.
func TestIsReferenceBlock(t *testing.T) {
	cases := []struct {
		html string
		want bool
	}{
		{`<div id="journal_references"><p>x</p></div>`, true},
		{`<div><p><strong>Journal Reference</strong>:</p><ol><li>x</li></ol></div>`, true},
		{`<section><h2>References</h2><ol><li>x</li></ol></section>`, true},
		{`<div id="sources" class="content-source"><span>Source:</span><a href="https://uq.edu.au">UQ</a></div>`, true},
		{`<figure><figcaption><span>Source:</span> Ken Mürk/ERR</figcaption></figure>`, false},
		{`<div class="caption"><span>Source:</span><a href="https://pixabay.com/x">Pixabay</a></div>`, false},
		{`<div><h3>Study</h3><a href="https://other.example/a">More</a></div>`, false},
		{`<div><p>Publication</p></div>`, false},
	}
	for _, c := range cases {
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(c.html))
		if err != nil {
			t.Fatal(err)
		}
		block := doc.Find("body").Children().First()
		if got := isReferenceBlock(0, block) || block.Find("*").FilterFunction(isReferenceBlock).Length() > 0; got != c.want {
			t.Errorf("%s: got %v, want %v", c.html, got, c.want)
		}
	}
}
