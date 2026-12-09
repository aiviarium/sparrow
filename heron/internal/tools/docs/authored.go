package docs

import (
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/lens"
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
)

// The authored kinds of std/site (guide, howto, concept and tutorial)
// are pages written for a lens's readers. Each renders as a page: its
// prose, its examples as code blocks titled by their names, and a how-to's
// or a tutorial's steps as one numbered list.

// authoredKinds are the kinds of std/site's authored pages.
var authoredKinds = map[string]bool{"site.guide": true, "site.howto": true, "site.concept": true, "site.tutorial": true, "site.page": true, "site.article": true}

func addAuthoredRenderers() {
	for k := range authoredKinds {
		builtins[k] = renderAuthored
	}
	builtins["site.step"] = renderStep
	builtins["site.blog"] = renderBlog
	builtins["spec.example"] = renderExample
}

func renderAuthored(c *Ctx) error {
	n := c.Node
	c.W(`<article class="authored" id="`, attr(Anchor(n)), `" data-kind="`, attr(c.Site.kindPath(n)), `">`)
	c.title("")
	if c.Site.kindPath(n) == "site.article" {
		c.W(c.Site.byline(n))
	}
	if err := c.stepsAndChildren(); err != nil {
		return err
	}
	c.W(`</article>`)
	return nil
}

// stepsAndChildren renders the prose blocks and the children in the
// order they're written, with each run of steps as one numbered list.
func (c *Ctx) stepsAndChildren() error {
	s := c.Site
	n := c.Node
	type item struct {
		at    int
		prose *resolve.Site
		node  *resolve.Node
	}
	var items []item
	for _, d := range n.Docs {
		d := d
		if s.kept(n) {
			items = append(items, item{at: -1, prose: &d})
		}
	}
	for i := range n.Prose {
		p := n.Prose[i]
		if !s.runShown(n, p) {
			continue
		}
		start, _ := p.Span()
		items = append(items, item{at: start, prose: &p})
	}
	for _, ch := range n.Children {
		if !s.shown(ch) {
			continue
		}
		start, _ := ch.Decl.Span()
		if ch.Decl.File != nil && len(n.Prose) > 0 && n.Prose[0].File != ch.Decl.File {
			start = 1 << 30
		}
		items = append(items, item{at: start, node: ch})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].at < items[j].at })
	open := false
	for _, it := range items {
		isStep := it.node != nil && s.kindPath(it.node) == "site.step"
		if isStep && !open {
			c.W(`<ol class="steps">`)
			open = true
		}
		if !isStep && open {
			c.W(`</ol>`)
			open = false
		}
		if it.prose != nil {
			if h := s.renderText([]resolve.Site{*it.prose}); h != "" {
				c.W(`<div class="prose">`, s.markTags(lens.ProseRestriction(s.Checker, *it.prose)), h, `</div>`)
			}
			continue
		}
		ch := it.node
		if p := s.pageOf[ch]; p != nil && p != c.Page {
			c.W(`<ul class="page-links"><li>`)
			c.Link(ch, displayName(s, ch))
			c.W(`</li></ul>`)
			continue
		}
		if err := c.Render(ch); err != nil {
			return err
		}
	}
	if open {
		c.W(`</ol>`)
	}
	return nil
}

func renderStep(c *Ctx) error {
	n := c.Node
	c.W(`<li class="step" id="`, attr(Anchor(n)), `">`)
	c.Heading(c.Level, Anchor(n), displayName(c.Site, n), "")
	if err := c.stepsAndChildren(); err != nil {
		return err
	}
	c.W(`</li>`)
	return nil
}

// renderExample writes an example as a figure at its anchor under a short
// lead, the tree's place for it kept; prose around the code stays prose.
func renderExample(c *Ctx) error {
	n := c.Node
	s := c.Site
	lead := s.exampleLead(n)
	c.W(`<figure class="example" id="`, attr(Anchor(n)), `"><figcaption class="example-lead">`, esc(lead), `</figcaption>`)
	if h := s.proseHTML(n); h != "" {
		c.W(`<div class="prose">`, h, `</div>`)
	}
	if err := c.Children(); err != nil {
		return err
	}
	c.W(`</figure>`)
	*c.outline = append(*c.outline, Heading{ID: Anchor(n), Title: lead, Level: c.Level})
	return nil
}

// exampleLead is an example's lead: the name `@display` gives it, else the
// catalogue's word for an example and the display name of its first
// reference, else its own name.
func (s *Site) exampleLead(n *resolve.Node) string {
	if _, ok := annString(n, "display"); ok {
		return displayName(s, n)
	}
	if ts := project.HardTargets(s.Checker, n); len(ts) > 0 && ts[0] != nil {
		return label("docs.label.example") + " " + displayName(s, ts[0])
	}
	if n.Name != "" {
		return displayName(s, n)
	}
	return label("docs.label.example")
}

// exampleLinks maps each node to the examples that reference it and stand
// neither inside it nor right after it, wherever the tree writes them.
func (s *Site) exampleLinks() map[*resolve.Node][]*resolve.Node {
	if s.linkedExamples != nil {
		return s.linkedExamples
	}
	s.linkedExamples = map[*resolve.Node][]*resolve.Node{}
	s.walk(func(n *resolve.Node) {
		if !s.own(n) || s.kindPath(n) != "spec.example" {
			return
		}
		for _, t := range project.HardTargets(s.Checker, n) {
			if t == nil {
				continue
			}
			inside := false
			for a := n.Parent; a != nil; a = a.Parent {
				if a == t {
					inside = true
					break
				}
			}
			if inside {
				continue
			}
			if i := indexOfChild(n); i > 0 && n.Parent.Children[i-1] == t {
				// The example stands right after what it illustrates.
				continue
			}
			s.linkedExamples[t] = append(s.linkedExamples[t], n)
		}
	})
	return s.linkedExamples
}

// indexOfChild is a node's place among its parent's children, or -1.
func indexOfChild(n *resolve.Node) int {
	if n == nil || n.Parent == nil {
		return -1
	}
	for i, ch := range n.Parent.Children {
		if ch == n {
			return i
		}
	}
	return -1
}

// exampleLinksHTML is the links to the examples that reference a node,
// beside its heading or rule text: each to the example's anchor, labelled
// with the catalogue's word for an example, at the size of group labels.
func (s *Site) exampleLinksHTML(n *resolve.Node) string {
	var b strings.Builder
	for _, ex := range s.exampleLinks()[n] {
		if !s.shown(ex) {
			continue
		}
		u := s.URL(ex)
		if u == "" {
			continue
		}
		b.WriteString(` <a class="example-link" href="` + attr(u) + `">` + esc(label("docs.label.example")) + `</a>`)
	}
	return b.String()
}
