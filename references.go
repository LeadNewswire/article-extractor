package extractor

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Reference blocks: science-news sites put the paper a story is about in a
// "Journal Reference" / "References" / "Story Source" block after the body,
// outside the container the scorer picks (sciencedaily's #journal_references is
// a sibling of the body's grandparent). Their text stays out of the article —
// citation lists are noise for readers — but their outbound links are the most
// useful links on the page, so they are appended to Article.Links.

// maxReferenceClimb is how many ancestors of the content are searched for
// following reference blocks.
const maxReferenceClimb = 4

// maxReferenceLinks caps the links taken from reference blocks.
const maxReferenceLinks = 10

// referenceIDPattern matches id/class tokens of reference blocks.
var referenceIDPattern = regexp.MustCompile(`(?i)^(journal[-_]?)?references?([-_]?list)?$|^(story|article)[-_]?sources?$|^article[-_]references$`)

// referenceSourcesIDPattern matches an id naming a sources block
// (news-medical's #sources: "Source: <institution> Journal reference: …").
// Only an id counts: a bare "source" class or label is how sites mark photo
// credits ("Source: Pixabay").
var referenceSourcesIDPattern = regexp.MustCompile(`(?i)^sources$`)

// referenceLabelPattern matches the label a reference block starts with.
// Generic words (Source, Study, Publication) are left out: they label photo
// credits and teasers as often as citations.
var referenceLabelPattern = regexp.MustCompile(`(?i)^(journal references?|references?|story source|original (study|research|paper))\s*:?$`)

// referenceLinkSkip filters share buttons and similar non-reference targets.
var referenceLinkSkip = regexp.MustCompile(`(?i)(^|\.)(facebook|twitter|x|linkedin|pinterest|reddit|whatsapp|t\.me|instagram|youtube)\.com$|^t\.co$`)

// appendReferenceLinks adds outbound links from reference blocks that follow
// the content to links. Links to the page's own host are skipped (citation
// widgets, related stories), as are share buttons and duplicates.
func appendReferenceLinks(links []*Link, content *goquery.Selection, baseURL string) []*Link {
	if content == nil || content.Length() == 0 {
		return links
	}
	ownHost := ""
	if u, err := url.Parse(baseURL); err == nil {
		ownHost = strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	}
	seen := make(map[string]bool, len(links))
	for _, l := range links {
		seen[l.URL] = true
	}

	added := 0
	level := content
	for i := 0; i < maxReferenceClimb && added < maxReferenceLinks; i++ {
		if t := goquery.NodeName(level); t == "body" || t == "html" || level.Length() == 0 {
			break
		}
		level.NextAll().Each(func(_ int, sib *goquery.Selection) {
			sib.Find("*").AddSelection(sib).FilterFunction(isReferenceBlock).Each(func(_ int, block *goquery.Selection) {
				block.Find("a[href]").Each(func(_ int, a *goquery.Selection) {
					if added >= maxReferenceLinks {
						return
					}
					u, err := url.Parse(strings.TrimSpace(a.AttrOr("href", "")))
					if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
						return
					}
					host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
					if host == ownHost || referenceLinkSkip.MatchString(host) {
						return
					}
					target := u.String()
					text := strings.Join(strings.Fields(a.Text()), " ")
					if text == "" || seen[target] {
						return
					}
					seen[target] = true
					links = append(links, &Link{URL: target, Text: text})
					added++
				})
			})
		})
		level = level.Parent()
	}
	return links
}

// isReferenceBlock reports whether an element is a reference block: its id or
// a class token names one, or its first child element is a reference label.
func isReferenceBlock(_ int, s *goquery.Selection) bool {
	if id, ok := s.Attr("id"); ok && (referenceIDPattern.MatchString(id) || referenceSourcesIDPattern.MatchString(id)) {
		return true
	}
	if class, ok := s.Attr("class"); ok {
		for _, tok := range strings.Fields(class) {
			if referenceIDPattern.MatchString(tok) {
				return true
			}
		}
	}
	first := s.Children().First()
	if first.Length() == 0 {
		return false
	}
	switch goquery.NodeName(first) {
	case "h2", "h3", "h4", "h5", "h6", "p", "strong", "b", "span", "div", "dt":
	default:
		return false
	}
	label := strings.Join(strings.Fields(first.Text()), " ")
	return len(label) <= 40 && referenceLabelPattern.MatchString(label)
}
