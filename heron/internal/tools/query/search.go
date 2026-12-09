package query

import (
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
)

// searchNodes ranks the nodes an id, term, title or prose word names.
func (e *Engine) searchNodes(query, kind string) []*resolve.Node {
	q := strings.TrimSpace(query)
	lower := strings.ToLower(q)
	words := uniqueWords(lower)
	type scored struct {
		n     *resolve.Node
		score int
	}
	var hits []scored
	e.walk(func(n *resolve.Node) bool {
		if kind != "" && !e.kindMatches(n, kind) {
			return true
		}
		if s := e.score(n, q, lower, words); s > 0 {
			hits = append(hits, scored{n, s})
		}
		return true
	})
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	out := make([]*resolve.Node, len(hits))
	for i, h := range hits {
		out[i] = h.n
	}
	return out
}

// score is the deterministic search score: an exact id, an id ending in
// the query, a term name or alias, a title, then each query word in the
// node's own prose.
func (e *Engine) score(n *resolve.Node, q, lower string, words []string) int {
	score := 0
	id := e.stableID(n)
	switch {
	case id == q:
		score = 100
	case strings.HasSuffix(strings.ToLower(id), "."+lower):
		score = 80
	}
	if project.KindPath(e.res.Checker, n) == "spec.term" {
		if e.termMatches(n, q) {
			score = max(score, 70)
		}
	}
	if strings.Contains(strings.ToLower(e.title(n)), lower) {
		score = max(score, 40)
	}
	prose := strings.ToLower(e.proseText(n))
	found := 0
	for _, w := range words {
		if strings.Contains(prose, w) {
			found++
		}
	}
	return score + min(found*5, 30)
}

func (e *Engine) kindMatches(n *resolve.Node, kind string) bool {
	if k := e.res.Checker.KindOf(n); k != nil {
		if k.Name == kind {
			return true
		}
	}
	path := project.KindPath(e.res.Checker, n)
	if path == kind {
		return true
	}
	if i := strings.LastIndex(path, "."); i >= 0 {
		return path[i+1:] == kind
	}
	return false
}

func (e *Engine) hits(nodes []*resolve.Node, kind string) []Hit {
	hits := []Hit{}
	for _, n := range nodes {
		if kind != "" && !e.kindMatches(n, kind) {
			continue
		}
		hits = append(hits, e.hit(n))
	}
	return hits
}

func (e *Engine) hit(n *resolve.Node) Hit {
	h := Hit{ID: e.stableID(n), Kind: e.kindName(n), Title: e.title(n)}
	if n.Decl.File != nil {
		h.File = e.rel(string(n.Decl.File.ID))
		start, _ := n.Decl.Span()
		h.Line, h.Pos = e.session.Pos(string(n.Decl.File.ID), start)
	}
	return h
}

func uniqueWords(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, w := range strings.Fields(s) {
		if !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}
