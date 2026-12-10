package docs

import (
	"regexp"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/resolve"
)

// With clean URLs a page is a folder's index.html, linked by the folder,
// as language/apis/, and named by its node's path without the package it's
// in. Pages are written as if at the lens's root; each is then relinked
// from the folder it's in. The flat file names stay as redirects, so links
// to them keep working.

// Clean URLs are "clean"; "files", the default, keeps one flat .html file
// per page, which works opened from disk.
const (
	URLsFiles = "files"
	URLsClean = "clean"
)

func (s *Site) cleanURLs() bool {
	u := s.Opts.URLs
	if u == "" {
		u = s.Config.URLs
	}
	return u == URLsClean && s.Opts.Href == nil
}

// assignSlugs names each page's folder. Node pages claim their folders
// first; a gathered page (a file name with a leading "_") whose first folder
// a node page holds keeps the "_" of its file name, and so do the pages
// gathered under the same first name, so the family stays together.
func (s *Site) assignSlugs() {
	s.slugs = map[string]string{}
	if !s.cleanURLs() {
		return
	}
	taken := map[string]bool{}
	held := map[string]bool{} // the first folders of node pages
	gathered := func(p *Page) bool { return strings.HasPrefix(p.File, "_") }
	for _, p := range s.Pages {
		if !gathered(p) {
			slug := s.slugOf(p)
			held[firstFolder(slug)] = true
			if taken[slug] {
				slug = slugText(strings.TrimSuffix(p.File, ".html"))
			}
			taken[slug] = true
			s.slugs[p.File] = slug
		}
	}
	for _, p := range s.Pages {
		if gathered(p) {
			slug := s.slugOf(p)
			if held[firstFolder(slug)] {
				slug = "_" + slug
			}
			if taken[slug] {
				slug = slugText(strings.TrimSuffix(p.File, ".html"))
			}
			taken[slug] = true
			s.slugs[p.File] = slug
		}
	}
}

func firstFolder(slug string) string {
	first, _, _ := strings.Cut(slug, "/")
	return first
}

func (s *Site) slugOf(p *Page) string {
	flat := strings.TrimSuffix(p.File, ".html")
	if flat == "index" {
		return ""
	}
	parts := strings.Split(strings.TrimPrefix(flat, "_"), ".")
	if p.Node != nil && !strings.HasPrefix(flat, "_") && len(parts) > 1 {
		top := p.Node
		for top.Parent != nil && top.Parent.Parent != nil {
			top = top.Parent
		}
		if sub := s.Config.Subject; sub != nil && !resolve.IsPackageNode(sub) && below(p.Node, sub) {
			// A subject that is a section is the site's root, as a
			// package is.
			parts = parts[strings.Count(sub.Path(), ".")+1:]
		} else if resolve.IsPackageNode(top) {
			parts = parts[1:]
		}
	}
	for i, x := range parts {
		parts[i] = slugText(x)
	}
	return strings.Join(parts, "/")
}

// below reports whether n is a node under anc.
func below(n, anc *resolve.Node) bool {
	for x := n.Parent; x != nil; x = x.Parent {
		if x == anc {
			return true
		}
	}
	return false
}

func slugText(s string) string {
	return strings.ToLower(strings.NewReplacer("_", "-", ".", "-").Replace(strings.TrimPrefix(s, "_")))
}

// pageLink is the link to a page file from the lens's root.
func (s *Site) pageLink(file string) string {
	slug, ok := s.slugs[file]
	if !ok {
		return file
	}
	if slug == "" {
		return "./"
	}
	return slug + "/"
}

// outPath is where a page file is written in the lens's folder.
func (s *Site) outPath(file string) string {
	slug, ok := s.slugs[file]
	if !ok || slug == "" {
		return file
	}
	return slug + "/index.html"
}

// rootRel is the path from a page up to the lens's root.
func (s *Site) rootRel(file string) string {
	slug := s.slugs[file]
	if slug == "" {
		return ""
	}
	return strings.Repeat("../", strings.Count(slug, "/")+1)
}

var relRefRe = regexp.MustCompile(`\b(href|src)="([^"]*)"`)
var schemeRe = regexp.MustCompile(`^(?:[a-zA-Z][a-zA-Z0-9+.-]*:|#|/)`)

// relink makes the relative links and sources of a page written as if at
// the lens's root relative to the folder it's in.
func relink(h, up string) string {
	if up == "" {
		return h
	}
	return relRefRe.ReplaceAllStringFunc(h, func(m string) string {
		sub := relRefRe.FindStringSubmatch(m)
		if schemeRe.MatchString(sub[2]) {
			return m
		}
		return sub[1] + `="` + up + strings.TrimPrefix(sub[2], "./") + `"`
	})
}

// redirect is the page left at a flat file name, leading to its folder.
func redirect(to string) []byte {
	to = attr(to)
	return []byte(`<!doctype html><meta charset="utf-8"><meta name="robots" content="noindex"><link rel="canonical" href="` + to + `"><meta http-equiv="refresh" content="0; url=` + to + `"><script>location.replace("` + to + `"+location.hash)</script><a href="` + to + `">` + to + `</a>`)
}
