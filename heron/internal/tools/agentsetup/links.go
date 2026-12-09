package agentsetup

import (
	"fmt"
	"path"
	"strings"
)

// File is one generated file, its path relative to the repository root.
type File struct {
	Path    string
	Content []byte
}

// CheckLinks fails when a relative link in a generated skill file or Cursor
// rule points at no generated file. skillsOut is the folder the skills are
// written in.
func CheckLinks(files []File, skillsOut string) error {
	have := map[string]bool{}
	for _, f := range files {
		have[f.Path] = true
	}
	for _, f := range files {
		if !generatedLinkSource(f.Path, skillsOut) {
			continue
		}
		for _, link := range markdownLinks(string(f.Content)) {
			target := linkTarget(link)
			if target == "" || !relativeLink(target) {
				continue
			}
			resolved := path.Clean(path.Join(path.Dir(f.Path), target))
			// A Cursor rule's links name the generated tree from the
			// repository root, as the spec writes them.
			if strings.HasPrefix(target, ".agents/") || strings.HasPrefix(target, ".cursor/") || strings.HasPrefix(target, ".heron/") {
				resolved = path.Clean(target)
			}
			if !have[resolved] {
				return fmt.Errorf("%s: the link %s points at no generated file", f.Path, target)
			}
		}
	}
	return nil
}

// generatedLinkSource reports whether path's Markdown links are checked.
func generatedLinkSource(p, skillsOut string) bool {
	if skillsOut != "" && strings.HasPrefix(p, skillsOut+"/") {
		return true
	}
	return strings.HasPrefix(p, ".cursor/rules/heron-") && strings.HasSuffix(p, ".mdc")
}

// markdownLinks returns the targets of `[…](target)` links.
func markdownLinks(text string) []string {
	var out []string
	for {
		i := strings.Index(text, "](")
		if i < 0 {
			return out
		}
		text = text[i+2:]
		j := strings.IndexByte(text, ')')
		if j < 0 {
			return out
		}
		out = append(out, text[:j])
		text = text[j+1:]
	}
}

// linkTarget is a link's destination without its title or angle brackets.
func linkTarget(link string) string {
	link = strings.TrimSpace(link)
	if i := strings.IndexAny(link, " \t\n"); i >= 0 {
		link = link[:i]
	}
	link = strings.TrimPrefix(link, "<")
	link = strings.TrimSuffix(link, ">")
	return link
}

// relativeLink reports whether target is a relative path worth checking.
// The generated skills keep the agent export's links above their own folder,
// such as `../INDEX.md`, which name the export rather than a file of the
// skill, so they are not checked here.
func relativeLink(target string) bool {
	if target == "" || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "/") {
		return false
	}
	if strings.HasPrefix(target, "../") {
		return false
	}
	if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "tel:") {
		return false
	}
	return true
}
