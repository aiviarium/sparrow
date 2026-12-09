package agents

import (
	"sort"

	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
)

// exports are the agent exports a run reads: one per tree that holds a
// context pack a skill references, and the one the context folder is
// written from.
type exports struct {
	byTree  map[*resolve.Tree][]docs.AgentFile
	ctxTree *resolve.Tree
}

// loadExports writes the agent export of each tree a skill's references or
// the context folder need, once each, with the packs asked for.
func (m *model) loadExports(live []*spec, packs []string) (*exports, error) {
	ex := &exports{byTree: map[*resolve.Tree][]docs.AgentFile{}}
	packs = sortedUnique(packs)
	ids := map[*resolve.Tree][]string{}
	var trees []*resolve.Tree
	note := func(t *resolve.Tree) {
		if _, ok := ids[t]; !ok {
			ids[t] = nil
			trees = append(trees, t)
		}
	}
	for _, s := range live {
		for _, ref := range s.scope.Refs {
			switch m.kind(ref) {
			case "spec.feature", "spec.part", "doc.section":
				t := m.treeOf(ref)
				note(t)
				ids[t] = append(ids[t], docs.StableID(ref))
			}
		}
	}
	switch {
	case m.hasSpec:
		ex.ctxTree = m.contextTree()
		note(ex.ctxTree)
	case len(packs) > 0:
		return nil, &docs.NoNodeError{ID: packs[0]}
	}
	for _, t := range trees {
		opts := docs.AgentOptions{Optional: sortedUnique(ids[t])}
		if t == ex.ctxTree {
			opts.Packs = packs
		}
		files, err := docs.Agents(t, m.c, opts)
		if err != nil {
			return nil, err
		}
		ex.byTree[t] = files
	}
	return ex, nil
}

// pack returns the lookup of a referenced node's context pack.
func (ex *exports) pack(m *model) func(ref *resolve.Node) ([]byte, bool) {
	return func(ref *resolve.Node) ([]byte, bool) {
		want := "packs/" + docs.StableID(ref) + ".md"
		for _, f := range ex.byTree[m.treeOf(ref)] {
			if f.Path == want {
				return f.Content, true
			}
		}
		return nil, false
	}
}

// context are the files of the agent export, in the context folder, with
// the packs asked for and without the site's llms.txt.
func (ex *exports) context(packs []string) []File {
	if ex.ctxTree == nil {
		return nil
	}
	asked := map[string]bool{}
	for _, id := range packs {
		asked["packs/"+id+".md"] = true
	}
	var out []File
	for _, f := range ex.byTree[ex.ctxTree] {
		if f.Path == docs.LLMsTxt {
			continue
		}
		if len(f.Path) > 6 && f.Path[:6] == "packs/" && !asked[f.Path] {
			continue
		}
		out = append(out, File{Path: join(ContextDir, f.Path), Content: f.Content})
	}
	return out
}

// contextTree is the tree the context folder is written from: the tree
// itself when its own nodes hold the spec, else the package a project
// implements.
func (m *model) contextTree() *resolve.Tree {
	if m.ownSpec {
		return m.t
	}
	for _, p := range m.projects {
		if p.external {
			continue
		}
		for _, n := range p.implements {
			if t := m.treeOf(n); t != m.t {
				return t
			}
		}
	}
	return m.t
}

// treeOf is the tree a node is declared in: the package's for a node of an
// imported package, else the tree itself.
func (m *model) treeOf(n *resolve.Node) *resolve.Tree {
	n = project.Origin(n)
	r := n
	for r.Parent != nil {
		r = r.Parent
	}
	if r == m.t.Root {
		return m.t
	}
	if pkg := project.PackageOf(n); pkg != nil && pkg.Tree != nil {
		return pkg.Tree
	}
	return m.t
}

// sortedUnique is the strings of a list, each once, in order.
func sortedUnique(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := append([]string(nil), in...)
	sort.Strings(out)
	j := 0
	for i, s := range out {
		if i == 0 || s != out[j-1] {
			out[j] = s
			j++
		}
	}
	return out[:j]
}
