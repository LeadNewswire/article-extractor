package cleaner

import (
	"strings"

	"github.com/LeadNewswire/article-extractor/internal/dom"
	"github.com/LeadNewswire/article-extractor/internal/keywords"
	"github.com/LeadNewswire/article-extractor/internal/scorer"
	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// MergeSiblings merges qualifying sibling elements into the content.
func MergeSiblings(topCandidate *goquery.Selection, topScore float64, minParagraphLength int) *goquery.Selection {
	if topCandidate == nil || topCandidate.Length() == 0 {
		return topCandidate
	}

	if split := mergeSplitBody(topCandidate, minParagraphLength); split != nil {
		return split
	}

	// Calculate threshold
	threshold := scorer.GetSiblingThreshold(topScore)

	// Get parent
	parent := topCandidate.Parent()
	if parent.Length() == 0 {
		return topCandidate
	}

	// Create a new div to hold the content
	contentDiv := goquery.NewDocumentFromNode(topCandidate.Nodes[0]).Find("body")
	if contentDiv.Length() == 0 {
		return topCandidate
	}

	// Check siblings
	siblings := parent.Children()
	var mergedContent []string

	siblings.Each(func(_ int, sibling *goquery.Selection) {
		// If this is the top candidate, include it
		if sibling.Nodes[0] == topCandidate.Nodes[0] {
			html, _ := sibling.Html()
			mergedContent = append(mergedContent, html)
			return
		}

		// Check if sibling should be merged
		if shouldMergeSibling(sibling, threshold, minParagraphLength) {
			html, _ := sibling.Html()
			mergedContent = append(mergedContent, html)
		}
	})

	// If we have merged content, update the selection
	if len(mergedContent) > 1 {
		// We need to wrap merged siblings in a container
		// For simplicity, we return the original but mark siblings for inclusion
		return topCandidate.Parent()
	}

	return topCandidate
}

// shouldMergeSibling determines if a sibling element should be merged.
func shouldMergeSibling(sibling *goquery.Selection, threshold float64, minParagraphLength int) bool {
	tag := dom.GetTagName(sibling)

	// Always consider merging paragraphs
	if tag == "p" {
		textLen := dom.GetTextLength(sibling)
		linkDensity := dom.CalculateLinkDensity(sibling)

		// Merge if has substantial text and low link density
		if textLen >= minParagraphLength && linkDensity < 0.2 {
			return true
		}
		return false
	}

	// For other elements, check class/id weight
	class := dom.GetAttribute(sibling, "class")
	id := dom.GetAttribute(sibling, "id")
	weight := keywords.GetWeight(class, id)

	// Don't merge negatively weighted elements
	if weight < 0 {
		return false
	}

	// Check link density
	linkDensity := dom.CalculateLinkDensity(sibling)
	if linkDensity > 0.25 {
		return false
	}

	// Score the sibling's content
	score := scoreSibling(sibling, minParagraphLength)

	// Merge if score meets threshold
	return score >= threshold
}

// scoreSibling calculates a score for a sibling element.
func scoreSibling(sibling *goquery.Selection, minParagraphLength int) float64 {
	score := 0.0

	// Score paragraphs within the sibling
	sibling.Find("p, pre").Each(func(_ int, p *goquery.Selection) {
		score += scorer.ScoreParagraph(p, minParagraphLength)
	})

	return score
}

// GetSiblingCandidates returns sibling elements that might contain content.
func GetSiblingCandidates(topCandidate *goquery.Selection) []*goquery.Selection {
	if topCandidate == nil || topCandidate.Length() == 0 {
		return nil
	}

	parent := topCandidate.Parent()
	if parent.Length() == 0 {
		return nil
	}

	var candidates []*goquery.Selection
	siblings := parent.Children()

	siblings.Each(func(_ int, sibling *goquery.Selection) {
		// Skip the top candidate itself
		if sibling.Nodes[0] == topCandidate.Nodes[0] {
			return
		}

		// Skip obviously bad candidates
		tag := dom.GetTagName(sibling)
		if tag == "script" || tag == "style" || tag == "nav" || tag == "aside" {
			return
		}

		// Check if has meaningful text
		textLen := dom.GetTextLength(sibling)
		if textLen >= 25 {
			candidates = append(candidates, sibling)
		}
	})

	return candidates
}

// MergeContent merges multiple selections into a single HTML string.
func MergeContent(selections []*goquery.Selection) string {
	var result string
	for _, sel := range selections {
		html, _ := sel.Html()
		result += html
	}
	return result
}

// WrapInContainer wraps content in a container element.
func WrapInContainer(html, tag string) string {
	return "<" + tag + ">" + html + "</" + tag + ">"
}

// maxSplitBodyClimb bounds how many single-child wrappers mergeSplitBody walks
// up through before looking for sibling body blocks.
const maxSplitBodyClimb = 3

// mergeSplitBody handles article bodies that the CMS renders as several blocks
// with the same tag and class, separated by ad slots or widgets and each sitting
// in its own wrapper (MJH sites — onclive, cancernetwork, ajmc… — split the
// body after the first paragraphs around an "Ask Scout" widget). The scorer
// picks the larger block, and its parent holds nothing else, so the ordinary
// sibling merge never sees the lead.
//
// It climbs through wrappers whose only element child is the candidate, then
// collects, in document order, every block among that level's siblings with the
// candidate's tag and exact class attribute that carries a real paragraph and
// is not mostly link text, plus short subheads in their own containers between
// the first and last such block (BBC wraps every paragraph and subhead this
// way). Only those are moved into a new container (inserted where the first
// one was, so the result still has a parent for ancestor expansion); ads,
// widgets and related-article rails between them are left out.
// Returns nil when there is no such block, leaving the usual merge in charge.
func mergeSplitBody(top *goquery.Selection, minParagraphLength int) *goquery.Selection {
	class := strings.TrimSpace(dom.GetAttribute(top, "class"))
	if class == "" {
		return nil
	}
	tag := dom.GetTagName(top)

	level := top
	for i := 0; i < maxSplitBodyClimb; i++ {
		parent := level.Parent()
		if parent.Length() == 0 || parent.Children().Length() != 1 {
			break
		}
		if t := dom.GetTagName(parent); t == "body" || t == "html" {
			break
		}
		level = parent
	}
	if level.Nodes[0] == top.Nodes[0] {
		return nil // the candidate has real siblings: the ordinary merge applies
	}
	outer := level.Parent()
	if outer.Length() == 0 {
		return nil
	}

	sameBlock := func(_ int, s *goquery.Selection) bool {
		return dom.GetTagName(s) == tag && strings.TrimSpace(dom.GetAttribute(s, "class")) == class
	}
	// Walk the outer level in document order, keeping body blocks and the
	// short headings between them (some CMSs wrap each subhead in its own
	// container with a different class).
	type item struct {
		node *html.Node
		body bool
	}
	var items []item
	extra := 0
	outer.Children().Each(func(_ int, sib *goquery.Selection) {
		if sib.Nodes[0] == level.Nodes[0] {
			items = append(items, item{top.Nodes[0], true})
			return
		}
		found := false
		sib.Find(tag).AddSelection(sib).FilterFunction(sameBlock).Each(func(_ int, b *goquery.Selection) {
			if !isBodyBlock(b, minParagraphLength) {
				return
			}
			items = append(items, item{b.Nodes[0], true})
			extra++
			found = true
		})
		if !found {
			if h := subheading(sib); h != nil {
				items = append(items, item{h, false})
			}
		}
	})
	if extra == 0 {
		return nil
	}
	// Drop headings before the first and after the last body block.
	for len(items) > 0 && !items[0].body {
		items = items[1:]
	}
	for len(items) > 0 && !items[len(items)-1].body {
		items = items[:len(items)-1]
	}
	blocks := make([]*html.Node, 0, len(items))
	for _, it := range items {
		blocks = append(blocks, it.node)
	}

	container := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	first := blocks[0]
	// Insert the container in front of the wrapper holding the first block.
	anchor := first
	for anchor.Parent != nil && anchor.Parent != outer.Nodes[0] {
		anchor = anchor.Parent
	}
	outer.Nodes[0].InsertBefore(container, anchor)
	for i, b := range blocks {
		if i > 0 {
			// The text is read with Text(), whose paragraph breaks come from
			// the whitespace between elements; moved blocks lose theirs.
			container.AppendChild(&html.Node{Type: html.TextNode, Data: "\n"})
		}
		b.Parent.RemoveChild(b)
		container.AppendChild(b)
	}
	return goquery.NewDocumentFromNode(container).Selection
}

// splitBodyMaxLinkDensity bounds the link text of a same-class block. Sharing
// the body's class is already strong evidence, and a one-sentence paragraph
// that links a related story can be mostly link text (BBC: 0.67); link rails
// sit near 1.
const splitBodyMaxLinkDensity = 0.75

// maxSubheadingLength bounds the text of a container kept as a subheading.
const maxSubheadingLength = 200

// isBodyBlock reports whether a same-class block looks like article prose:
// at least one paragraph of minParagraphLength and not mostly link text.
func isBodyBlock(b *goquery.Selection, minParagraphLength int) bool {
	if dom.CalculateLinkDensity(b) > splitBodyMaxLinkDensity {
		return false
	}
	found := false
	b.Find("p").EachWithBreak(func(_ int, p *goquery.Selection) bool {
		found = dom.GetTextLength(p) >= minParagraphLength
		return !found
	})
	return found
}

// subheading returns the h2–h4 inside sib when that heading is all the text sib
// holds (a short subhead in its own container), or nil.
func subheading(sib *goquery.Selection) *html.Node {
	h := sib.Find("h2, h3, h4").AddSelection(sib.Filter("h2, h3, h4"))
	if h.Length() != 1 {
		return nil
	}
	text := strings.TrimSpace(h.Text())
	if text == "" || len(text) > maxSubheadingLength || strings.TrimSpace(sib.Text()) != text {
		return nil
	}
	if h.Find("a").Length() > 0 {
		return nil
	}
	return h.Nodes[0]
}
