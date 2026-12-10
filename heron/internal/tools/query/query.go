// Package query answers the questions an agent asks of a checked tree:
// search, read, check, term and impact. Heron's MCP server and `heron
// query` both call it, over one session that checks the tree again when a
// file changes.
package query

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/aiviarium/sparrow/heron/internal/core/ast"
	"github.com/aiviarium/sparrow/heron/internal/core/check"
	"github.com/aiviarium/sparrow/heron/internal/core/impl"
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/specmodel"
	"github.com/aiviarium/sparrow/heron/internal/core/syntax"
	"github.com/aiviarium/sparrow/heron/internal/tools/workflows"
)

// Engine answers query operations from one checked tree.
type Engine struct {
	mu sync.Mutex

	entry   resolve.FileID
	base    string
	profile string
	session *check.Session
	res     *check.Result
	stamp   map[string]string

	reverse map[*resolve.Node][]*resolve.Node
	order   map[*resolve.Node]int
}

// LoadError is the tree's entry point missing or unreadable.
type LoadError struct{ Message string }

func (e *LoadError) Error() string { return e.Message }

// UsageError is an operation called without a usable input.
type UsageError struct{ Message string }

func (e *UsageError) Error() string { return e.Message }

// NotFound is an id or term the tree doesn't hold, with the nearest names.
type NotFound struct {
	ID          string
	Suggestions []string
}

func (e *NotFound) Error() string {
	if len(e.Suggestions) == 0 {
		return "not_found: no " + e.ID + " in the tree"
	}
	return "not_found: no " + e.ID + " in the tree; did you mean " + strings.Join(e.Suggestions, ", ") + "?"
}

// SearchIn is what search takes.
type SearchIn struct {
	Query  string `json:"query,omitempty" jsonschema:"the id, term, title or words to find"`
	Kind   string `json:"kind,omitempty" jsonschema:"keep hits of this kind alone, such as rule or feature"`
	File   string `json:"file,omitempty" jsonschema:"a source file whose implemented spec nodes to find, instead of a query"`
	Limit  int    `json:"limit,omitempty" jsonschema:"the most hits to return, 10 when 0"`
	Cursor int    `json:"cursor,omitempty" jsonschema:"the offset of the first hit, from an earlier next_cursor"`
}

// Hit is one search result.
type Hit struct {
	ID    string `json:"id"`
	Kind  string `json:"kind,omitempty"`
	Title string `json:"title"`
	File  string `json:"file,omitempty"`
	Line  int    `json:"line"`
	Pos   int    `json:"pos"`
}

// SearchOut is what search returns.
type SearchOut struct {
	Hits       []Hit  `json:"hits"`
	NextCursor string `json:"next_cursor,omitempty"`
	TreeChecks bool   `json:"tree_checks"`
}

// Ref is another node, named as search names it.
type Ref struct {
	ID    string `json:"id"`
	Kind  string `json:"kind,omitempty"`
	Title string `json:"title"`
}

// ReadOut is what read returns.
type ReadOut struct {
	ID           string   `json:"id"`
	Kind         string   `json:"kind,omitempty"`
	Markdown     string   `json:"markdown"`
	Refs         []Ref    `json:"refs"`
	ReferencedBy []Ref    `json:"referenced_by"`
	Checklist    []string `json:"checklist,omitempty"`
	TreeChecks   bool     `json:"tree_checks"`
}

// CheckIn is what check takes.
type CheckIn struct {
	Paths  []string `json:"paths,omitempty" jsonschema:"keep diagnostics whose file ends with one of these paths"`
	Limit  int      `json:"limit,omitempty" jsonschema:"the most diagnostics to return, 50 when 0"`
	Cursor int      `json:"cursor,omitempty" jsonschema:"the offset of the first diagnostic, from an earlier next_cursor"`
}

// Diagnostic is one diagnostic of the checked tree.
type Diagnostic struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Message  string `json:"message"`
}

// CheckOut is what check returns.
type CheckOut struct {
	Diagnostics []Diagnostic `json:"diagnostics"`
	NextCursor  string       `json:"next_cursor,omitempty"`
	TreeChecks  bool         `json:"tree_checks"`
}

// TermOut is what term returns.
type TermOut struct {
	ID         string   `json:"id"`
	Term       string   `json:"term"`
	Aliases    []string `json:"aliases"`
	Definition string   `json:"definition"`
	TreeChecks bool     `json:"tree_checks"`
}

// ImpactIn is what impact takes.
type ImpactIn struct {
	ID   string `json:"id,omitempty" jsonschema:"the id of the node whose impact to list"`
	File string `json:"file,omitempty" jsonschema:"the source file whose implemented nodes' impact to list"`
}

// ImpactOut is what impact returns.
type ImpactOut struct {
	ReferencedBy  []Ref `json:"referenced_by"`
	CoveredBy     []Ref `json:"covered_by"`
	ImplementedBy []Ref `json:"implemented_by"`
	Surfaces      []Ref `json:"surfaces"`
	TreeChecks    bool  `json:"tree_checks"`
}

// WorkflowIn is what workflow takes.
type WorkflowIn struct {
	Name string `json:"name,omitempty" jsonschema:"the workflow's name; every workflow when empty"`
}

// WorkflowSummary is one workflow of the list.
type WorkflowSummary struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// WorkflowOut is what workflow returns: the summaries, or one plan.
type WorkflowOut struct {
	Workflows  []WorkflowSummary `json:"workflows,omitempty"`
	Plan       *workflows.Plan   `json:"plan,omitempty"`
	TreeChecks bool              `json:"tree_checks"`
}

// New checks the tree at entry and returns an engine over it. The profile
// is the one the tree is read in, default when empty.
func New(entry, profile string) (*Engine, error) {
	if entry == "" {
		entry = "."
	}
	dir, err := os.Getwd()
	if err != nil {
		return nil, &LoadError{Message: err.Error()}
	}
	p := entry
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	if st, err := os.Stat(p); err == nil && st.IsDir() {
		p = filepath.Join(p, "index.heron")
	}
	if _, err := os.Stat(p); err != nil {
		return nil, &LoadError{Message: fmt.Sprintf("no entry point %s", entry)}
	}
	id, err := resolve.Canonical(p)
	if err != nil {
		return nil, &LoadError{Message: err.Error()}
	}
	s := check.NewSession()
	s.Resolver.Profile = profile
	res := s.Check(id)
	if res.Tree == nil || res.Tree.Entry == nil {
		return nil, &LoadError{Message: fmt.Sprintf("can't load %s", entry)}
	}
	res.Complete()
	e := &Engine{entry: id, base: filepath.Dir(string(id)), profile: profile, session: s, res: res}
	e.stamp = e.currentStamps()
	return e, nil
}

// Search finds the nodes an id, a term, a title or words name, or the
// nodes an std/impl project says a source file implements.
func (e *Engine) Search(in SearchIn) (SearchOut, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.recheck()

	out := SearchOut{Hits: []Hit{}, TreeChecks: e.treeChecks()}
	if in.File != "" {
		nodes := e.searchFile(in.File)
		hits := e.hits(nodes, in.Kind)
		page, next := paginate(len(hits), in.Limit, 10, in.Cursor)
		out.Hits = hits[page[0]:page[1]]
		if next >= 0 {
			out.NextCursor = fmt.Sprint(next)
		}
		return out, nil
	}
	if strings.TrimSpace(in.Query) == "" {
		return out, &UsageError{Message: "search needs a query or a file"}
	}
	nodes := e.searchNodes(in.Query, in.Kind)
	hits := e.hits(nodes, "")
	page, next := paginate(len(hits), in.Limit, 10, in.Cursor)
	out.Hits = hits[page[0]:page[1]]
	if next >= 0 {
		out.NextCursor = fmt.Sprint(next)
	}
	return out, nil
}

// Read returns one node as Markdown with its references, and a rule's
// checklist.
func (e *Engine) Read(id string) (ReadOut, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.recheck()

	n := e.find(id)
	if n == nil {
		return ReadOut{}, &NotFound{ID: id, Suggestions: e.nearestIDs(id)}
	}
	out := ReadOut{
		ID:           e.stableID(n),
		Kind:         e.kindName(n),
		Refs:         e.refs(e.ownRefs(n)),
		ReferencedBy: e.refs(e.reverseRefs()[n]),
		TreeChecks:   e.treeChecks(),
	}
	md, err := e.markdown(n)
	if err != nil {
		return ReadOut{}, err
	}
	out.Markdown = md
	if project.KindPath(e.res.Checker, n) == "spec.rule" {
		out.Checklist = e.checklist(n)
	}
	return out, nil
}

// Check returns the tree's diagnostics, errors first.
func (e *Engine) Check(in CheckIn) (CheckOut, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.recheck()

	ds := e.res.Diags.Sort()
	var out []Diagnostic
	for _, d := range ds {
		if !matchesPaths(d.File, e.rel(d.File), in.Paths) {
			continue
		}
		line, col := e.session.Pos(d.File, d.Start)
		out = append(out, Diagnostic{File: e.rel(d.File), Line: line, Col: col, Severity: d.Severity.String(), Code: d.Code, Message: d.Message})
	}
	sort.SliceStable(out, func(i, j int) bool { return severityRank(out[i].Severity) < severityRank(out[j].Severity) })
	if out == nil {
		out = []Diagnostic{}
	}
	res := CheckOut{Diagnostics: []Diagnostic{}, TreeChecks: e.treeChecks()}
	page, next := paginate(len(out), in.Limit, 50, in.Cursor)
	res.Diagnostics = out[page[0]:page[1]]
	if next >= 0 {
		res.NextCursor = fmt.Sprint(next)
	}
	return res, nil
}

// Term looks up a term by its name or an alias, or the closest names.
func (e *Engine) Term(name string) (TermOut, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.recheck()

	var names []string
	var found *resolve.Node
	e.walk(func(n *resolve.Node) bool {
		if project.KindPath(e.res.Checker, n) != "spec.term" {
			return true
		}
		names = append(names, e.termName(n))
		names = append(names, e.termAliases(n)...)
		if found == nil && e.termMatches(n, name) {
			found = n
		}
		return true
	})
	if found == nil {
		return TermOut{}, &NotFound{ID: name, Suggestions: nearestAny(name, names, 5)}
	}
	return TermOut{
		ID:         e.stableID(found),
		Term:       e.termName(found),
		Aliases:    nonNil(e.termAliases(found)),
		Definition: e.proseText(found),
		TreeChecks: e.treeChecks(),
	}, nil
}

// Impact lists what a change to a node or a file touches.
func (e *Engine) Impact(in ImpactIn) (ImpactOut, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.recheck()

	if in.ID == "" && in.File == "" {
		return ImpactOut{}, &UsageError{Message: "impact needs an id or a file"}
	}
	out := ImpactOut{
		ReferencedBy:  []Ref{},
		CoveredBy:     []Ref{},
		ImplementedBy: []Ref{},
		Surfaces:      []Ref{},
		TreeChecks:    e.treeChecks(),
	}
	if in.File != "" {
		nodes := e.searchFile(in.File)
		groups := map[string]map[string]Ref{
			"referenced_by":  {},
			"covered_by":     {},
			"implemented_by": {},
			"surfaces":       {},
		}
		for _, n := range nodes {
			imp := e.impact(n)
			for _, r := range imp.ReferencedBy {
				groups["referenced_by"][r.ID] = r
			}
			for _, r := range imp.CoveredBy {
				groups["covered_by"][r.ID] = r
			}
			for _, r := range imp.ImplementedBy {
				groups["implemented_by"][r.ID] = r
			}
			for _, r := range imp.Surfaces {
				groups["surfaces"][r.ID] = r
			}
		}
		out.ReferencedBy = sortedRefs(groups["referenced_by"])
		out.CoveredBy = sortedRefs(groups["covered_by"])
		out.ImplementedBy = sortedRefs(groups["implemented_by"])
		out.Surfaces = sortedRefs(groups["surfaces"])
		return out, nil
	}
	n := e.find(in.ID)
	if n == nil {
		return ImpactOut{}, &NotFound{ID: in.ID, Suggestions: e.nearestIDs(in.ID)}
	}
	imp := e.impact(n)
	imp.TreeChecks = out.TreeChecks
	return imp, nil
}

// --- checking and walking ---

// Workflow lists the workflows' names and descriptions, or returns one
// workflow's plan.
func (e *Engine) Workflow(in WorkflowIn) (WorkflowOut, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.recheck()
	out := WorkflowOut{TreeChecks: e.treeChecks()}
	all := workflows.Workflows(e.res.Tree, e.res.Checker)
	if in.Name == "" {
		for _, w := range all {
			p := workflows.Build(w, e.res.Checker)
			out.Workflows = append(out.Workflows, WorkflowSummary{Name: p.Name, Description: p.Description})
		}
		return out, nil
	}
	var names []string
	for _, w := range all {
		names = append(names, workflows.Name(w.Node))
		if workflows.Name(w.Node) != in.Name {
			continue
		}
		p := workflows.Build(w, e.res.Checker)
		out.Plan = &p
		return out, nil
	}
	return out, &NotFound{ID: "workflow " + in.Name, Suggestions: nearest(in.Name, names, 5)}
}

func (e *Engine) recheck() {
	if !e.changed() {
		return
	}
	res := e.session.Check(e.entry)
	if res.Tree != nil && res.Tree.Entry != nil {
		res.Complete()
		e.res = res
		e.reverse = nil
		e.order = nil
	}
	e.stamp = e.currentStamps()
}

// currentStamps records the size and modification time of every file of
// the tree and the packages it imports, as `heron check --watch` does.
func (e *Engine) currentStamps() map[string]string {
	out := map[string]string{}
	add := func(f *resolve.File) {
		if f == nil || f.ID.IsStd() {
			return
		}
		if st, err := os.Stat(string(f.ID)); err == nil {
			out[string(f.ID)] = fmt.Sprint(st.Size(), st.ModTime().UnixNano())
		} else {
			out[string(f.ID)] = "missing"
		}
	}
	if e.res == nil || e.res.Tree == nil {
		return out
	}
	for _, f := range e.res.Tree.Files {
		add(f)
	}
	for _, p := range e.res.Tree.Imports {
		if p.Tree == nil {
			continue
		}
		for _, f := range p.Tree.Files {
			add(f)
		}
	}
	return out
}

func (e *Engine) changed() bool {
	next := e.currentStamps()
	if len(next) != len(e.stamp) {
		return true
	}
	for k, v := range next {
		if e.stamp[k] != v {
			return true
		}
	}
	return false
}

func (e *Engine) treeChecks() bool {
	return e.res != nil && e.res.Tree != nil && !e.res.Diags.HasErrors()
}

// walk visits the tree's own named nodes in tree order, skipping mounted
// package nodes, as the agent export does.
func (e *Engine) walk(f func(*resolve.Node) bool) {
	project.Own(e.res.Tree, func(n *resolve.Node) bool {
		if n.Name == "" {
			return true
		}
		return f(n)
	})
}

// find returns the node a stable id names.
func (e *Engine) find(id string) *resolve.Node {
	var found *resolve.Node
	e.walk(func(n *resolve.Node) bool {
		if found == nil && e.stableID(n) == id {
			found = n
		}
		return found == nil
	})
	return found
}

// orderOf numbers the tree's nodes, for sorting results in tree order.
func (e *Engine) orderOf() map[*resolve.Node]int {
	if e.order != nil {
		return e.order
	}
	e.order = map[*resolve.Node]int{}
	i := 0
	e.walk(func(n *resolve.Node) bool { e.order[n] = i; i++; return true })
	return e.order
}

func (e *Engine) sortNodes(ns []*resolve.Node) {
	order := e.orderOf()
	sort.SliceStable(ns, func(i, j int) bool { return order[ns[i]] < order[ns[j]] })
}

// stableID is a node's id in the agent export: its path inside its
// package, or its path in the tree.
func (e *Engine) stableID(n *resolve.Node) string {
	if n == nil {
		return ""
	}
	if n.Decl.File != nil && n.Decl.File.ID.IsStd() {
		return n.Path()
	}
	if pkg := project.PackageOf(n); pkg != nil {
		return project.RelPath(pkg, n)
	}
	top := n
	for top.Parent != nil && top.Parent.Parent != nil {
		top = top.Parent
	}
	if top != n && resolve.IsPackageNode(top) {
		return strings.TrimPrefix(n.Path(), top.Path()+".")
	}
	return n.Path()
}

// refs turns nodes into their compact references, without duplicates.
func (e *Engine) refs(ns []*resolve.Node) []Ref {
	out := []Ref{}
	seen := map[*resolve.Node]bool{}
	for _, n := range ns {
		if n == nil || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, Ref{ID: e.stableID(n), Kind: e.kindName(n), Title: e.title(n)})
	}
	return out
}

func (e *Engine) ownRefs(n *resolve.Node) []*resolve.Node {
	var out []*resolve.Node
	seen := map[*resolve.Node]bool{}
	for _, r := range specmodel.OwnRefs(e.res.Checker, e.res.Tree, n) {
		t := r.Target
		if t == nil || t == n || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

// reverseRefs maps each node to the nodes whose own text or arguments
// name it, in tree order.
func (e *Engine) reverseRefs() map[*resolve.Node][]*resolve.Node {
	if e.reverse != nil {
		return e.reverse
	}
	m := map[*resolve.Node][]*resolve.Node{}
	seen := map[[2]*resolve.Node]bool{}
	e.walk(func(n *resolve.Node) bool {
		for _, r := range specmodel.OwnRefs(e.res.Checker, e.res.Tree, n) {
			t := r.Target
			if t == nil || t == n {
				continue
			}
			key := [2]*resolve.Node{t, n}
			if seen[key] {
				continue
			}
			seen[key] = true
			m[t] = append(m[t], n)
		}
		return true
	})
	e.reverse = m
	return m
}

// nearestIDs is the nearest stable ids to an id that names nothing.
func (e *Engine) nearestIDs(id string) []string {
	var ids []string
	e.walk(func(n *resolve.Node) bool { ids = append(ids, e.stableID(n)); return true })
	return nearest(id, ids, 5)
}

// nearestAny ranks every name, without the edit-distance cut nearest uses
// for an id, so a term lookup always offers the closest names.
func nearestAny(target string, names []string, limit int) []string {
	type cand struct {
		name string
		lcp  int
		dist int
	}
	var cs []cand
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || name == target || seen[name] {
			continue
		}
		seen[name] = true
		cs = append(cs, cand{name, commonPrefix(target, name), distance(target, name)})
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].lcp != cs[j].lcp {
			return cs[i].lcp > cs[j].lcp
		}
		if cs[i].dist != cs[j].dist {
			return cs[i].dist < cs[j].dist
		}
		return cs[i].name < cs[j].name
	})
	var out []string
	for _, c := range cs {
		if len(out) == limit {
			break
		}
		out = append(out, c.name)
	}
	return out
}

// nearest ranks names by common prefix, then edit distance.
func nearest(target string, names []string, limit int) []string {
	type cand struct {
		name string
		lcp  int
		dist int
	}
	var cs []cand
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] || name == target {
			continue
		}
		seen[name] = true
		d := distance(target, name)
		l := commonPrefix(target, name)
		if d > 3 && l == 0 {
			continue
		}
		cs = append(cs, cand{name, l, d})
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].lcp != cs[j].lcp {
			return cs[i].lcp > cs[j].lcp
		}
		if cs[i].dist != cs[j].dist {
			return cs[i].dist < cs[j].dist
		}
		return cs[i].name < cs[j].name
	})
	var out []string
	for _, c := range cs {
		if len(out) == limit {
			break
		}
		out = append(out, c.name)
	}
	return out
}

func commonPrefix(a, b string) int {
	ar, br := []rune(a), []rune(b)
	n := 0
	for n < len(ar) && n < len(br) && ar[n] == br[n] {
		n++
	}
	return n
}

// distance is the Levenshtein distance between two names.
func distance(a, b string) int {
	ar, br := []rune(a), []rune(b)
	prev := make([]int, len(br)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ar); i++ {
		cur := make([]int, len(br)+1)
		cur[0] = i
		for j := 1; j <= len(br); j++ {
			cost := 1
			if ar[i-1] == br[j-1] {
				cost = 0
			}
			cur[j] = min3(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(br)]
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

// --- kinds, titles and text ---

func (e *Engine) kindName(n *resolve.Node) string {
	if k := e.res.Checker.KindOf(n); k != nil {
		return k.Name
	}
	if n.Parent != nil && e.isTypeDecl(n.Parent) {
		return "field"
	}
	if n.Shape == resolve.ShapeScoped {
		return "section"
	}
	return ""
}

func (e *Engine) isTypeDecl(n *resolve.Node) bool {
	k := project.KindPath(e.res.Checker, n)
	switch k {
	case "types.type", "types.enum", "types.union", "types.interface", "schemas.schema":
		return true
	}
	return false
}

// title is a node's display name, as the docs show it.
func (e *Engine) title(n *resolve.Node) string {
	if v, ok := project.AnnotationString(n, "display"); ok {
		return v
	}
	if n.Name == "" {
		if k := e.res.Checker.KindOf(n); k != nil {
			return sentenceCase(k.Name)
		}
		return ""
	}
	if e.isTypeDecl(n) {
		return n.Name
	}
	if project.KindPath(e.res.Checker, n) == "spec.command" {
		if v := resolve.KindArg(n, "name"); v != "" {
			return v
		}
	}
	return sentenceCase(n.Name)
}

func sentenceCase(s string) string {
	r := []rune(strings.ReplaceAll(s, "_", " "))
	if len(r) == 0 {
		return ""
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// proseText is a node's own prose as one line, with its conditions and
// strengths included for a rule.
func (e *Engine) proseText(n *resolve.Node) string {
	text := nodeProse(n)
	for _, c := range n.Children {
		if c.Name == "" || isConditionKind(project.KindPath(e.res.Checker, c)) {
			text += " " + nodeProse(c)
		}
	}
	return strings.Join(strings.Fields(text), " ")
}

func nodeProse(n *resolve.Node) string {
	var parts []string
	for _, s := range n.Prose {
		if s.N == nil {
			continue
		}
		text := strings.TrimSpace(s.N.Text())
		if strings.HasPrefix(text, "{{") && strings.HasSuffix(text, "}}") {
			text = strings.TrimSpace(text[2 : len(text)-2])
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, " ")
}

func isConditionKind(k string) bool {
	switch k {
	case "spec.must", "spec.should", "spec.may", "spec.must_not", "spec.should_not",
		"spec.when", "spec.while", "spec.if", "spec.then", "spec.instead", "spec.example":
		return true
	}
	return false
}

// --- terms ---

func (e *Engine) termMatches(n *resolve.Node, name string) bool {
	if strings.EqualFold(e.termName(n), name) || strings.EqualFold(n.Name, name) {
		return true
	}
	for _, a := range e.rawAliases(n) {
		if strings.EqualFold(a, name) {
			return true
		}
	}
	return false
}

// termName is the word a term defines: its first alias when its name is
// an identifier only, else its name with spaces.
func (e *Engine) termName(n *resolve.Node) string {
	if v, ok := project.AnnotationString(n, "display"); ok {
		return v
	}
	al := e.rawAliases(n)
	if strings.Contains(n.Name, "_") && len(al) > 0 && !strings.Contains(al[0], "(") {
		return al[0]
	}
	return strings.ReplaceAll(n.Name, "_", " ")
}

// termAliases are a term's aliases other than the word it's shown as.
func (e *Engine) termAliases(n *resolve.Node) []string {
	raw := e.rawAliases(n)
	name := strings.ReplaceAll(n.Name, "_", " ")
	var out []string
	for i, a := range raw {
		if a == name || strings.Contains(n.Name, "_") && i == 0 && !strings.Contains(a, "(") {
			continue
		}
		out = append(out, a)
	}
	return out
}

func (e *Engine) rawAliases(n *resolve.Node) []string {
	var roots []*syntax.Node
	for _, a := range project.KindArgs(n).Args() {
		na, ok := a.(ast.NamedArg)
		if !ok || na.Ident() == nil || na.Ident().Text != "aliases" || na.Expr() == nil {
			continue
		}
		roots = append(roots, na.Expr().Syntax())
	}
	if ch := n.Child("aliases"); ch != nil && ch.Value != nil {
		roots = append(roots, ch.Value.Syntax())
	}
	var out []string
	for _, root := range roots {
		root.Walk(func(x *syntax.Node) bool {
			if v, ok := resolve.StringValue(x); ok && x.Kind == syntax.StringLit {
				out = append(out, v)
				return false
			}
			return true
		})
	}
	return out
}

// --- paths and paging ---

func (e *Engine) rel(file string) string {
	if file == "" {
		return ""
	}
	if r, err := filepath.Rel(e.base, file); err == nil {
		return filepath.ToSlash(r)
	}
	return filepath.ToSlash(file)
}

func matchesPaths(file, rel string, paths []string) bool {
	if len(paths) == 0 {
		return true
	}
	for _, p := range paths {
		p = filepath.ToSlash(strings.TrimPrefix(p, "./"))
		if p == "" {
			return true
		}
		if strings.HasSuffix(filepath.ToSlash(file), p) || strings.HasSuffix(rel, p) {
			return true
		}
	}
	return false
}

func severityRank(s string) int {
	switch s {
	case "error":
		return 0
	case "warning":
		return 1
	default:
		return 2
	}
}

// paginate returns the item range for a cursor and limit, and the offset
// of the next item, or -1 when there is none.
func paginate(total, limit, def, cursor int) ([2]int, int) {
	if limit <= 0 {
		limit = def
	}
	if cursor < 0 {
		cursor = 0
	}
	if cursor > total {
		cursor = total
	}
	end := cursor + limit
	if end > total {
		end = total
	}
	next := -1
	if end < total {
		next = end
	}
	return [2]int{cursor, end}, next
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func sortedRefs(m map[string]Ref) []Ref {
	out := make([]Ref, 0, len(m))
	for _, r := range m {
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// --- fields of impl projects ---

// searchFile returns the nodes the std/impl projects say implement a file.
func (e *Engine) searchFile(file string) []*resolve.Node {
	file = filepath.ToSlash(file)
	if filepath.IsAbs(file) {
		file = cleanSlash(e.rel(file))
	} else {
		file = cleanSlash(file)
	}
	var out []*resolve.Node
	seen := map[*resolve.Node]bool{}
	e.walk(func(n *resolve.Node) bool {
		if project.KindPath(e.res.Checker, n) != "impl.project" {
			return true
		}
		dir := cleanSlash(resolve.KindArg(n, "path"))
		if dir == "" || dir == "." {
			dir = ""
		}
		if dir != "" && file != dir && !strings.HasPrefix(file, dir+"/") {
			return true
		}
		rel := file
		if dir != "" {
			rel = strings.TrimPrefix(file, dir+"/")
		}
		rules := impl.PathRules(e.res.Checker, n)
		if len(rules) > 0 {
			for _, r := range rules {
				if r.Target != nil && globMatch(r.Pattern, rel) && !seen[r.Target] {
					seen[r.Target] = true
					out = append(out, r.Target)
				}
			}
			return true
		}
		for _, t := range impl.Implements(e.res.Checker, n) {
			if !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
		return true
	})
	return out
}

func cleanSlash(p string) string {
	p = filepath.ToSlash(p)
	p = strings.TrimPrefix(p, "./")
	p = path.Clean(p)
	if p == "." {
		return ""
	}
	return p
}

// globMatch matches a project's path pattern, where ** crosses folders.
func globMatch(pattern, file string) bool {
	pattern = cleanSlash(pattern)
	file = cleanSlash(file)
	if pattern == "" {
		return true
	}
	ps := strings.Split(pattern, "/")
	fs := strings.Split(file, "/")
	var match func(i, j int) bool
	match = func(i, j int) bool {
		if i == len(ps) {
			return j == len(fs)
		}
		if ps[i] == "**" {
			for k := j; k <= len(fs); k++ {
				if match(i+1, k) {
					return true
				}
			}
			return false
		}
		if j == len(fs) {
			return false
		}
		ok, _ := path.Match(ps[i], fs[j])
		return ok && match(i+1, j+1)
	}
	return match(0, 0)
}

// featureOf returns the feature a node stands in, or nil.
func (e *Engine) featureOf(n *resolve.Node) *resolve.Node {
	for x := n; x != nil; x = x.Parent {
		if project.KindPath(e.res.Checker, x) == "spec.feature" {
			return x
		}
	}
	return nil
}

// isAncestor reports whether a is n or one of n's parents.
func isAncestor(a, n *resolve.Node) bool {
	for x := n; x != nil; x = x.Parent {
		if x == a {
			return true
		}
	}
	return false
}
