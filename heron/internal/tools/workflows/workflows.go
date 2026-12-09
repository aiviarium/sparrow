// Package workflows writes the agent workflow plans of a tree that imports
// std/agents: one JSON plan per workflow, with its roles, its steps in the
// order they run and the gates where a person decides. It also writes the
// run skill an agent follows to walk a plan.
package workflows

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/ast"
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
)

// Workflow is one workflow node and the tree it belongs to.
type Workflow struct {
	Node    *resolve.Node
	Tree    *resolve.Tree
	Package *resolve.Package // nil for the tree's own
}

// Name is a workflow's generated name: its node's name with `_` turned into
// `-`.
func Name(n *resolve.Node) string { return strings.ReplaceAll(n.Name, "_", "-") }

// Workflows are the tree's workflow nodes and those of each package in
// skills.from, in that order, each package once.
func Workflows(t *resolve.Tree, c *types.Checker) []Workflow {
	var out []Workflow
	project.Own(t, func(n *resolve.Node) bool {
		if project.KindPath(c, n) == "agents.workflow" {
			out = append(out, Workflow{Node: n, Tree: t})
		}
		return true
	})
	for _, p := range FromPackages(t) {
		project.Own(p.Tree, func(n *resolve.Node) bool {
			if project.KindPath(c, n) == "agents.workflow" {
				out = append(out, Workflow{Node: n, Tree: p.Tree, Package: p})
			}
			return true
		})
	}
	return out
}

// Find returns the workflow whose generated name is name, or nil.
func Find(t *resolve.Tree, c *types.Checker, name string) *Workflow {
	all := Workflows(t, c)
	for i := range all {
		if Name(all[i].Node) == name {
			return &all[i]
		}
	}
	return nil
}

// FromPackages are the packages the tree's skills.from names, in the order
// named, each once.
func FromPackages(t *resolve.Tree) []*resolve.Package {
	sn := t.Root.Child("skills")
	if sn == nil {
		return nil
	}
	fn := sn.Child("from")
	if fn == nil || fn.Value == nil {
		return nil
	}
	var out []*resolve.Package
	seen := map[*resolve.Package]bool{}
	for _, name := range listStrings(fn.Value) {
		p := project.Imported(t, name)
		if p == nil || p.Tree == nil || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

// PackageLabel names a package as `<name>@<version>`, its major when it
// declares no version.
func PackageLabel(p *resolve.Package) string {
	if p == nil {
		return ""
	}
	name := p.Name
	if p.Node != nil {
		name = p.Node.Name
	}
	v := p.Version
	if v == "" && p.Major > 0 {
		v = strconv.Itoa(p.Major)
	}
	if v == "" {
		return name
	}
	return name + "@" + v
}

// TreePackage names a tree's package, or "" for a tree without one.
func TreePackage(t *resolve.Tree) string {
	if t == nil || t.Root == nil {
		return ""
	}
	return PackageLabel(t.Root.Package)
}

// Plan is one workflow as an agent runner reads it.
type Plan struct {
	Format      string `json:"format"`
	Name        string `json:"name"`
	Package     string `json:"package,omitempty"`
	Description string `json:"description"`
	Roles       []Role `json:"roles"`
	Steps       []Step `json:"steps"`
}

// Role is who does a step, with the skill it works with.
type Role struct {
	ID    string `json:"id"`
	Skill string `json:"skill,omitempty"`
	Text  string `json:"text"`
}

// Verify is one verify gate of a step: the task paths `heron run` takes,
// and what passing proves.
type Verify struct {
	Tasks []string `json:"tasks,omitempty"`
	Text  string   `json:"text"`
}

// Step is one step or gate of a plan. A step writes every one of its keys,
// and a gate writes only the ones it has.
type Step struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Role     string   `json:"role,omitempty"`
	After    []string `json:"after"`
	In       []string `json:"in,omitempty"`
	Out      []string `json:"out,omitempty"`
	Worktree bool     `json:"worktree,omitempty"`
	Text     string   `json:"text"`
	Verify   []Verify `json:"verify,omitempty"`
}

// MarshalJSON writes a step's fixed keys, or a gate's few.
func (s Step) MarshalJSON() ([]byte, error) {
	type gate struct {
		ID    string   `json:"id"`
		Kind  string   `json:"kind"`
		After []string `json:"after"`
		Text  string   `json:"text"`
	}
	type step struct {
		ID       string   `json:"id"`
		Kind     string   `json:"kind"`
		Role     string   `json:"role"`
		After    []string `json:"after"`
		In       []string `json:"in"`
		Out      []string `json:"out"`
		Worktree bool     `json:"worktree"`
		Text     string   `json:"text"`
		Verify   []Verify `json:"verify,omitempty"`
	}
	if s.Kind == "gate" {
		return marshal(gate{ID: s.ID, Kind: s.Kind, After: items(s.After), Text: s.Text})
	}
	return marshal(step{ID: s.ID, Kind: s.Kind, Role: s.Role, After: items(s.After), In: items(s.In),
		Out: items(s.Out), Worktree: s.Worktree, Text: s.Text, Verify: s.Verify})
}

// File is one plan, its path relative to the workflows folder.
type File struct {
	Path    string
	Content []byte
}

// Plans builds every plan, refusing two workflows that become one name.
func Plans(t *resolve.Tree, c *types.Checker) ([]File, error) {
	seen := map[string]Workflow{}
	var out []File
	for _, w := range Workflows(t, c) {
		name := Name(w.Node)
		if other, ok := seen[name]; ok {
			return nil, fmt.Errorf("workflow %s and workflow %s both become %s; rename one", other.Source(), w.Source(), name)
		}
		seen[name] = w
		content, err := MarshalPlan(Build(w, c))
		if err != nil {
			return nil, err
		}
		out = append(out, File{Path: name + ".json", Content: content})
	}
	return out, nil
}

// MarshalPlan writes a plan as the target writes it: 2-space indentation and
// a trailing newline.
func MarshalPlan(p Plan) ([]byte, error) {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Build is a workflow's plan: its roles, then its steps and gates in
// dependency order, tree order breaking ties.
func Build(w Workflow, c *types.Checker) Plan {
	n := w.Node
	r := docs.NewRenderer(w.Tree, c)
	p := Plan{
		Format:      "heron.workflow/1",
		Name:        Name(n),
		Package:     PackageLabel(w.Package),
		Description: Description(r, c, n),
		Roles:       []Role{},
		Steps:       []Step{},
	}
	for _, ch := range n.Children {
		if project.KindPath(c, ch) != "agents.role" {
			continue
		}
		role := Role{ID: ch.Name, Text: oneLine(r.Prose(ch))}
		if sk := refTarget(c, ch, "skill"); sk != nil {
			role.Skill = strings.ReplaceAll(sk.Name, "_", "-")
		}
		p.Roles = append(p.Roles, role)
	}
	members, waits := waitsOf(n, c)
	for _, ch := range order(members, waits) {
		s := Step{ID: ch.Name, After: names(waits[ch]), Text: oneLine(r.Prose(ch))}
		if project.KindPath(c, ch) == "agents.gate" {
			s.Kind = "gate"
		} else {
			s.Kind = "step"
			if role := refTarget(c, ch, "role"); role != nil {
				s.Role = role.Name
			}
			s.In = stringsOf(c, ch, "in")
			s.Out = stringsOf(c, ch, "out")
			s.Worktree = boolArg(c, ch, "worktree")
			for _, v := range ch.Children {
				if project.KindPath(c, v) != "agents.verify" {
					continue
				}
				ver := Verify{Text: oneLine(r.Prose(v))}
				for _, task := range project.ArgRefs(c, v) {
					ver.Tasks = append(ver.Tasks, project.RunPath(w.Tree, c, task))
				}
				s.Verify = append(s.Verify, ver)
			}
		}
		p.Steps = append(p.Steps, s)
	}
	return p
}

// Description is a workflow's generated description: the first paragraph of
// its purpose, then its triggers.
func Description(r *docs.Renderer, c *types.Checker, n *resolve.Node) string {
	var triggers []string
	for _, ch := range n.Children {
		if project.KindPath(c, ch) == "agents.trigger" {
			if text := firstParagraph(r, ch); text != "" {
				triggers = append(triggers, text)
			}
		}
	}
	description := firstParagraph(r, n)
	if description != "" {
		description += " "
	}
	return description + "Use when " + strings.Join(triggers, "; ") + "."
}

func firstParagraph(r *docs.Renderer, n *resolve.Node) string {
	text := strings.TrimSpace(r.Prose(n))
	if i := strings.Index(text, "\n\n"); i >= 0 {
		text = text[:i]
	}
	return oneLine(text)
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// waitsOf is what each step or gate waits on: its `after` names, or the one
// before it in tree order when it has none, and nothing for the first or an
// `after = []` written out.
func waitsOf(n *resolve.Node, c *types.Checker) ([]*resolve.Node, map[*resolve.Node][]*resolve.Node) {
	var members []*resolve.Node
	member := map[*resolve.Node]bool{}
	for _, ch := range n.Children {
		k := project.KindPath(c, ch)
		if k == "agents.step" || k == "agents.gate" {
			members = append(members, ch)
			member[ch] = true
		}
	}
	waits := map[*resolve.Node][]*resolve.Node{}
	var prev *resolve.Node
	for _, ch := range n.Children {
		if !member[ch] {
			continue
		}
		if e := project.KindArg(c, ch, "after"); e != nil {
			for _, ref := range refs(c, ch, "after") {
				if ref != nil && member[ref] {
					waits[ch] = append(waits[ch], ref)
				}
			}
		} else if prev != nil {
			waits[ch] = append(waits[ch], prev)
		}
		prev = ch
	}
	return members, waits
}

// order sorts members so each comes after all it waits on, tree order
// breaking ties.
func order(members []*resolve.Node, waits map[*resolve.Node][]*resolve.Node) []*resolve.Node {
	done := map[*resolve.Node]bool{}
	var out []*resolve.Node
	for len(out) < len(members) {
		progress := false
		for _, x := range members {
			if done[x] {
				continue
			}
			ready := true
			for _, w := range waits[x] {
				if !done[w] {
					ready = false
					break
				}
			}
			if ready {
				done[x] = true
				out = append(out, x)
				progress = true
				break
			}
		}
		if !progress {
			// A cycle: the checker reports it, and the rest keep tree order.
			for _, x := range members {
				if !done[x] {
					done[x] = true
					out = append(out, x)
				}
			}
		}
	}
	return out
}

func names(nodes []*resolve.Node) []string {
	out := []string{}
	for _, n := range nodes {
		out = append(out, n.Name)
	}
	return out
}

// refs resolves a node's reference argument, one or a list.
func refs(c *types.Checker, n *resolve.Node, name string) []*resolve.Node {
	e := project.KindArg(c, n, name)
	if e == nil {
		return nil
	}
	exprs := []ast.Expr{e}
	if arr, ok := e.(ast.ArrayExpr); ok {
		exprs = arr.Exprs()
	}
	var out []*resolve.Node
	for _, x := range exprs {
		out = append(out, project.RefTarget(c, x.Syntax(), n.Decl))
	}
	return out
}

// refTarget is a node's first reference argument target.
func refTarget(c *types.Checker, n *resolve.Node, name string) *resolve.Node {
	for _, r := range refs(c, n, name) {
		if r != nil {
			return r
		}
	}
	return nil
}

// stringsOf reads a node's string list argument, one string or an array.
func stringsOf(c *types.Checker, n *resolve.Node, name string) []string {
	return listStrings(project.KindArg(c, n, name))
}

// listStrings reads one string expression, or an array of them.
func listStrings(e ast.Expr) []string {
	if e == nil {
		return nil
	}
	exprs := []ast.Expr{e}
	if arr, ok := e.(ast.ArrayExpr); ok {
		exprs = arr.Exprs()
	}
	var out []string
	for _, x := range exprs {
		if s, ok := resolve.StringValue(x.Syntax()); ok {
			out = append(out, s)
		}
	}
	return out
}

// marshal writes v as JSON.
func marshal(v any) ([]byte, error) { return json.Marshal(v) }

// items is a list for a fixed JSON key, [] rather than null.
func items(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// boolArg reads a node's boolean argument.
func boolArg(c *types.Checker, n *resolve.Node, name string) bool {
	e := project.KindArg(c, n, name)
	return e != nil && strings.TrimSpace(e.Syntax().Text()) == "true"
}
