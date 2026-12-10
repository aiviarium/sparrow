package agents

import (
	"fmt"
	"math"
	"path"
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/impl"
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
)

// model is what one run reads from its input: the tree's order, the std/impl
// projects, the check tasks and the renderers. It holds no output.
type model struct {
	in       Input
	t        *resolve.Tree
	c        *types.Checker
	level    Level
	order    map[*resolve.Node]int
	rend     map[*resolve.Tree]*docs.Renderer
	checks   map[*resolve.Tree]map[*resolve.Node][]*resolve.Node
	subtrees map[*resolve.Node][]*resolve.Node
	projects []*proj
	// implementers maps a node to the non-external projects that implement
	// it, directly or through a subtree they name.
	implementers map[*resolve.Node][]*proj
	hasSpec      bool
	// ownSpec is set when the tree's own nodes hold the spec, not an
	// imported package's.
	ownSpec  bool
	warnings []Warning
}

// proj is one std/impl project as the projection reads it.
type proj struct {
	node     *resolve.Node
	path     string // the folder from the repository root, "." for the root
	root     bool
	external bool
	// implements are the nodes it names, in tree order, each once.
	implements []*resolve.Node
	paths      []impl.PathRule
	// checks are the check tasks inside it, in tree order.
	checks []*resolve.Node
}

// name is the project's display name, or "" for an unnamed one.
func (m *model) projectName(p *proj) string {
	if p.node.Name == "" {
		return ""
	}
	return m.renderer(m.t).Name(p.node)
}

func newModel(in Input) (*model, error) {
	if in.Tree == nil || in.Tree.Root == nil || in.Checker == nil {
		return nil, fmt.Errorf("agents: no tree to project")
	}
	m := &model{in: in, t: in.Tree, c: in.Checker,
		rend:         map[*resolve.Tree]*docs.Renderer{},
		checks:       map[*resolve.Tree]map[*resolve.Node][]*resolve.Node{},
		subtrees:     map[*resolve.Node][]*resolve.Node{},
		implementers: map[*resolve.Node][]*proj{}}
	m.level = TreeLevel(m.t)
	if in.Level != "" {
		l, err := ParseLevel(in.Level)
		if err != nil {
			return nil, err
		}
		m.level = l
	}
	m.indexOrder()
	if err := m.readProjects(); err != nil {
		return nil, err
	}
	m.ownSpec, m.hasSpec = m.findSpec()
	return m, nil
}

// warn records a warning.
func (m *model) warn(code, format string, args ...any) {
	m.warnings = append(m.warnings, Warning{Code: code, Message: fmt.Sprintf(format, args...)})
}

func (m *model) renderer(t *resolve.Tree) *docs.Renderer {
	r := m.rend[t]
	if r == nil {
		r = docs.NewRenderer(t, m.c)
		m.rend[t] = r
	}
	return r
}

func (m *model) checksOf(t *resolve.Tree) map[*resolve.Node][]*resolve.Node {
	ch, ok := m.checks[t]
	if !ok {
		ch = project.Checks(t, m.c)
		m.checks[t] = ch
	}
	return ch
}

// indexOrder numbers every node of the tree and of the packages it
// mounts, in the order the tree reads, the standard packages left out.
func (m *model) indexOrder() {
	m.order = map[*resolve.Node]int{}
	i := 0
	var walk func(n *resolve.Node)
	walk = func(n *resolve.Node) {
		for _, ch := range n.AllChildren() {
			if ch.Decl.File != nil && ch.Decl.File.ID.IsStd() && ch.Use == nil {
				continue
			}
			if ch.Shape != resolve.ShapeMounted {
				if _, ok := m.order[ch]; !ok {
					m.order[ch] = i
					i++
				}
			}
			walk(ch)
		}
	}
	walk(m.t.Root)
}

// before orders two nodes by the tree, then by stable id, package and path
// for nodes the tree doesn't hold, so the order is total and no map order
// can leak into it.
func (m *model) before(a, b *resolve.Node) bool {
	oa, ob := m.pos(a), m.pos(b)
	if oa != ob {
		return oa < ob
	}
	ia, ib := docs.StableID(a), docs.StableID(b)
	if ia != ib {
		return ia < ib
	}
	pa, pb := packagePath(a), packagePath(b)
	if pa != pb {
		return pa < pb
	}
	return a.Path() < b.Path()
}

// packagePath is the import name of the package a node is declared in, ""
// for the tree's own nodes.
func packagePath(n *resolve.Node) string {
	if p := project.PackageOf(n); p != nil {
		return p.Name
	}
	return ""
}

func (m *model) pos(n *resolve.Node) int {
	if o, ok := m.order[project.Origin(n)]; ok {
		return o
	}
	return math.MaxInt
}

// byPriority orders nodes by priority from critical to low, then by the
// tree.
func (m *model) byPriority(nodes []*resolve.Node) {
	sort.SliceStable(nodes, func(i, j int) bool {
		pi, pj := Priority(nodes[i]), Priority(nodes[j])
		if pi != pj {
			return pi > pj
		}
		return m.before(nodes[i], nodes[j])
	})
}

// subtree is a node and every node below it, through a mounted node to its
// package's nodes, in tree order.
func (m *model) subtree(n *resolve.Node) []*resolve.Node {
	n = project.Origin(n)
	if s, ok := m.subtrees[n]; ok {
		return s
	}
	out := []*resolve.Node{n}
	var walk func(x *resolve.Node)
	walk = func(x *resolve.Node) {
		for _, ch := range x.AllChildren() {
			if ch.Decl.File != nil && ch.Decl.File.ID.IsStd() && ch.Use == nil {
				continue
			}
			out = append(out, project.Origin(ch))
			walk(ch)
		}
	}
	walk(n)
	m.subtrees[n] = out
	return out
}

// readProjects reads the std/impl projects in tree order and maps each node
// to the projects that implement it.
func (m *model) readProjects() error {
	for _, n := range impl.Projects(m.t, m.c) {
		p := &proj{node: n, external: types.HasKindFlag(n, "external")}
		raw := strings.TrimSpace(impl.ProjectPath(m.c, n))
		clean, err := cleanFolder(raw)
		if err != nil {
			return fmt.Errorf("project %s: %w", projectLabel(n), err)
		}
		p.path, p.root = clean, clean == "."
		seen := map[*resolve.Node]bool{}
		for _, t := range impl.Implements(m.c, n) {
			t = project.Origin(t)
			if !seen[t] {
				seen[t] = true
				p.implements = append(p.implements, t)
			}
		}
		sort.SliceStable(p.implements, func(i, j int) bool { return m.before(p.implements[i], p.implements[j]) })
		for _, r := range impl.PathRules(m.c, n) {
			if r.Target != nil {
				r.Target = project.Origin(r.Target)
			}
			p.paths = append(p.paths, r)
		}
		var walk func(x *resolve.Node)
		walk = func(x *resolve.Node) {
			for _, ch := range x.Children {
				if project.IsCheckTask(m.c, ch) {
					p.checks = append(p.checks, ch)
				}
				walk(ch)
			}
		}
		walk(n)
		m.projects = append(m.projects, p)
		if p.external {
			continue
		}
		for _, root := range p.implements {
			for _, x := range m.subtree(root) {
				if l := m.implementers[x]; len(l) == 0 || l[len(l)-1] != p {
					m.implementers[x] = append(l, p)
				}
			}
		}
	}
	return nil
}

// cleanFolder is a project's path as a folder from the repository root,
// "." for the root itself.
func cleanFolder(raw string) (string, error) {
	if raw == "" {
		return ".", nil
	}
	p := path.Clean(strings.ReplaceAll(raw, "\\", "/"))
	if p == "." || p == "" {
		return ".", nil
	}
	if path.IsAbs(p) || p == ".." || strings.HasPrefix(p, "../") {
		return "", fmt.Errorf("its path %q is outside the repository", raw)
	}
	return p, nil
}

// projectLabel names a project for a message.
func projectLabel(n *resolve.Node) string {
	if n.Name != "" {
		return n.Name
	}
	return n.Path()
}

// findSpec reports whether the tree has spec nodes of its own, and whether
// it has any at all: its own, or those a project implements.
func (m *model) findSpec() (own, any bool) {
	project.Own(m.t, func(n *resolve.Node) bool {
		if strings.HasPrefix(project.KindPath(m.c, n), "spec.") {
			own = true
			return false
		}
		return true
	})
	if own {
		return true, true
	}
	for _, p := range m.projects {
		if !p.external && len(p.implements) > 0 {
			return false, true
		}
	}
	return false, false
}

// universe are the spec nodes the projection can name: those of the tree
// itself and those inside a subtree a project implements.
func (m *model) universe() []*resolve.Node {
	seen := map[*resolve.Node]bool{}
	var out []*resolve.Node
	add := func(n *resolve.Node) {
		n = project.Origin(n)
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	project.Own(m.t, func(n *resolve.Node) bool {
		add(n)
		return true
	})
	for n := range m.implementers {
		add(n)
	}
	sort.SliceStable(out, func(i, j int) bool { return m.before(out[i], out[j]) })
	return out
}

// kind is a node's standard kind path.
func (m *model) kind(n *resolve.Node) string { return project.KindPath(m.c, n) }

// proseLine is the first line of a node's text, such as a task's `///`.
func (m *model) proseLine(t *resolve.Tree, n *resolve.Node) string {
	text := strings.TrimSpace(m.renderer(t).Prose(n))
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = text[:i]
	}
	return strings.TrimSpace(text)
}
