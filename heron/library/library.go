// Package library checks and evaluates a Heron tree inside another
// program: a definition its users write in a package of kinds the program
// supplies. It reads only the files and packages the caller hands over,
// installs nothing, and runs a task's code without any grant, the
// environment, the clock or randomness. It is the same parser, checker and
// interpreter as the heron command of the same version.
package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/aiviarium/sparrow/heron/internal/core/ast"
	"github.com/aiviarium/sparrow/heron/internal/core/check"
	"github.com/aiviarium/sparrow/heron/internal/core/diag"
	"github.com/aiviarium/sparrow/heron/internal/core/eval"
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/syntax"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
)

// DefaultSteps is the step budget of a call when Options.Steps is 0.
const DefaultSteps = 1_000_000

// root is where the caller's file systems are mounted: a path no tree on
// disk is read from, since the loader reads nothing but the mounts.
const root = "/.heron-library"

// Options say what a tree is made of.
type Options struct {
	// Files are the tree's files, and Entry the slash path of its entry
	// file in them, as "plugin.heron".
	Files fs.FS
	Entry string
	// Packages are the packages the caller supplies, by the import entry
	// a tree writes, as "git+https://github.com/acme/kinds//kinds@v1" or
	// "acme/kinds@1". Each file system holds the package's package.heron
	// at its root.
	Packages map[string]fs.FS
	// Std names the standard packages a file of the tree or of a supplied
	// package may import, as "std/types". The prelude needs no entry.
	Std []string
	// Steps bounds how many steps one call of a task may take: each
	// statement and each call is one. 0 takes DefaultSteps.
	Steps int64
}

// ErrSteps is the error of a call that took more steps than its budget.
var ErrSteps = errors.New("heron: the run took more steps than its budget")

// Severity is a diagnostic's severity.
type Severity string

// The severities.
const (
	Error   Severity = "error"
	Warning Severity = "warning"
	Hint    Severity = "hint"
)

// Diagnostic is one finding of the check, at a file of the tree or of a
// supplied package, by its slash path there.
type Diagnostic struct {
	File     string
	Line     int
	Column   int
	Severity Severity
	Code     string
	Message  string
}

func (d Diagnostic) String() string {
	return fmt.Sprintf("%s:%d:%d: %s: %s", d.File, d.Line, d.Column, d.Severity, d.Message)
}

// Ref is a reference to a node of the tree, as a value: the node's path.
type Ref string

// Type is a type as written: the declaration it names and the types it's
// written with.
type Type struct {
	// Name is the declaration's name, as "String", "List" or "HostType";
	// "" for a type the checker doesn't narrow, such as a union.
	Name string
	// Path is a declared type's path in its tree, and Package the package
	// that declares it, as written in an import or as "std/types"; both
	// are "" for a builtin type such as String or List.
	Path, Package string
	Args          []Type
	Optional      bool
	// Variants are an enum's values, in order.
	Variants []string
	// Record is set for a record type, whose members Tree.Members gives.
	Record bool
}

// Annotation is an annotation on a node, a member or a parameter.
type Annotation struct {
	// Name is the annotation's name, and Package the package declaring it.
	Name, Package string
	// Args are its arguments by the annotation's parameter names.
	Args map[string]any
}

// Member is a member of a record type or a parameter of a node.
type Member struct {
	Name        string
	Type        Type
	Optional    bool
	HasDefault  bool
	Default     any
	Annotations []Annotation
	Doc         string
}

// Node is a node of the tree.
type Node struct {
	Path string
	Name string
	// Kind is the name of the kind it's an instance of, and KindPackage
	// the package declaring the kind; both are "" for a node of no kind.
	Kind, KindPackage string
	// Type is the type of a typed member, as `keep: Int = 0`, or nil.
	Type *Type
	// Params are the parameters it declares in its own `( … )`.
	Params []Member
	// Args are its kind's arguments by parameter name: those written, and
	// the defaults of the others that have one.
	Args map[string]any
	// Value is the value it's set to, as in `name: Type = value` or
	// `name = value`; HasValue says whether it has one.
	Value       any
	HasValue    bool
	Annotations []Annotation
	Doc         string
	// File and Line are where it's declared.
	File     string
	Line     int
	Children []*Node

	n *resolve.Node
}

// Child is the child of the node named name, or nil.
func (n *Node) Child(name string) *Node {
	for _, c := range n.Children {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// Tree is a checked tree. A Tree serializes its calls, so it may be shared.
type Tree struct {
	// Diagnostics are the check's findings, errors first. A tree with
	// errors is still answered; the caller decides whether it's usable.
	Diagnostics []Diagnostic
	// Nodes are the tree's own top-level nodes, in the order written.
	Nodes []*Node

	mu     sync.Mutex
	res    *check.Result
	steps  int64
	byPath map[string]*Node
	mounts map[string]string // mount root → what a diagnostic calls it
}

// HasErrors reports whether a diagnostic is an error.
func (t *Tree) HasErrors() bool {
	for _, d := range t.Diagnostics {
		if d.Severity == Error {
			return true
		}
	}
	return false
}

// Node finds a node by its path, as "notes.server.Config"; nil when there
// is none.
func (t *Tree) Node(path string) *Node { return t.byPath[path] }

// Check reads and checks the tree the options give. It returns an error
// only when it can't: a missing entry, or a context that ended.
func Check(ctx context.Context, o Options) (*Tree, error) {
	if o.Files == nil || o.Entry == "" {
		return nil, errors.New("heron: a tree needs its files and an entry file")
	}
	if _, err := fs.Stat(o.Files, o.Entry); err != nil {
		return nil, fmt.Errorf("heron: the entry file %s: %w", o.Entry, err)
	}
	s := check.NewSession()
	l := s.Loader
	l.Closed = true
	l.Ctx = ctx
	l.Mounts = map[string]fs.FS{}
	s.Ctx = ctx
	t := &Tree{steps: o.Steps, mounts: map[string]string{}}
	if t.steps <= 0 {
		t.steps = DefaultSteps
	}
	tree := root + "/tree"
	l.Mounts[tree] = o.Files
	t.mounts[tree] = ""
	r := s.Resolver
	r.Closed = true
	r.AllowStd = map[string]bool{}
	for _, name := range o.Std {
		r.AllowStd[name] = true
	}
	r.Supplied = map[string]resolve.FileID{}
	specs := make([]string, 0, len(o.Packages))
	for spec := range o.Packages {
		specs = append(specs, spec)
	}
	sort.Strings(specs)
	for i, spec := range specs {
		key, err := packageKey(spec)
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(key, "std/") {
			return nil, fmt.Errorf("heron: a supplied package can't take the name of a standard package: %s", spec)
		}
		mount := root + "/packages/" + strconv.Itoa(i)
		l.Mounts[mount] = o.Packages[spec]
		t.mounts[mount] = spec
		r.Supplied[key] = resolve.FileID(mount + "/package.heron")
	}
	entry := resolve.FileID(path.Join(tree, path.Clean(o.Entry)))
	done := make(chan struct{})
	go func() {
		defer close(done)
		t.res = s.Check(entry)
	}()
	select {
	case <-ctx.Done():
		// The loader and the checker stop at the next file or node, so
		// joining is quick; the goroutine is never left running.
		<-done
		return nil, ctx.Err()
	case <-done:
	}
	t.res.Complete()
	for _, d := range t.res.Diags {
		t.Diagnostics = append(t.Diagnostics, t.diagnostic(l, d))
	}
	sort.SliceStable(t.Diagnostics, func(i, j int) bool {
		return t.Diagnostics[i].Severity == Error && t.Diagnostics[j].Severity != Error
	})
	m := t.machine()
	t.byPath = map[string]*Node{}
	for _, c := range t.res.Tree.Root.Children {
		if own(c) {
			t.Nodes = append(t.Nodes, t.node(ctx, m, c))
		}
	}
	return t, nil
}

// packageKey is what an import entry resolves to: a git import's name and
// major, or a package name and its major.
func packageKey(spec string) (string, error) {
	if strings.HasPrefix(spec, "git+") {
		g, err := resolve.ParseGitImport(spec)
		if err != nil {
			return "", fmt.Errorf("heron: %w", err)
		}
		return g.Name + "@" + strconv.Itoa(g.Major), nil
	}
	at := strings.LastIndexByte(spec, '@')
	if at <= 0 {
		return "", fmt.Errorf("heron: the supplied package %s names no major version", spec)
	}
	v, err := strconv.Atoi(strings.TrimPrefix(spec[at+1:], "v"))
	if err != nil {
		return "", fmt.Errorf("heron: the supplied package %s names no major version", spec)
	}
	return spec[:at] + "@" + strconv.Itoa(v), nil
}

// own reports whether a node is declared by the tree, not mounted from a
// package or made up by the resolver.
func own(n *resolve.Node) bool {
	return n.Origin == nil && n.Package == nil && n.Shape != resolve.ShapeMounted && n.Shape != resolve.ShapeImplicit
}

func (t *Tree) diagnostic(l *resolve.Loader, d diag.Diagnostic) Diagnostic {
	out := Diagnostic{File: t.fileName(d.File), Severity: Severity(d.Severity.String()), Code: d.Code, Message: d.Message}
	if f := l.Cached(resolve.FileID(d.File)); f != nil {
		out.Line, out.Column = syntax.LineCol(f.Src, d.Start)
	}
	return out
}

// fileName is a file's slash path in the file system it came from, a
// supplied package's prefixed with its import entry.
func (t *Tree) fileName(id string) string {
	for mount, spec := range t.mounts {
		if rel, ok := strings.CutPrefix(id, mount+"/"); ok {
			if spec == "" {
				return rel
			}
			return spec + ":" + rel
		}
	}
	if s, ok := strings.CutPrefix(id, "std:"); ok {
		return "std/" + s
	}
	return id
}

// machine is an interpreter for the tree with no capability but the log,
// whose lines it hands to out, and a permit that refuses every access.
func (t *Tree) machine() *eval.Machine {
	m := eval.New(t.res.Tree, t.res.Checker, registry.New(), eval.Caps{
		Processes: noCaps{}, Files: noCaps{}, Net: noCaps{},
	})
	m.Permit = noGrants{}
	m.Budget = t.steps
	return m
}

func (t *Tree) node(ctx context.Context, m *eval.Machine, n *resolve.Node) *Node {
	c := t.res.Checker
	out := &Node{Path: n.Path(), Name: n.Name, n: n, Doc: docOf(n.Docs)}
	if n.Decl.File != nil && n.Decl.N != nil {
		out.File = t.fileName(string(n.Decl.File.ID))
		start, _ := n.Decl.N.Span()
		out.Line, _ = syntax.LineCol(n.Decl.File.Src, start)
	}
	if k := c.KindOf(n); k != nil {
		out.Kind, out.KindPackage = k.Name, packageName(k)
		out.Args = t.kindArgs(ctx, m, n, k)
	} else if tt := memberType(n); tt != nil {
		info := t.typeOf(c.Info(tt, n.Decl.Scope, n.Decl.File))
		out.Type = &info
	}
	for _, p := range c.Params(n) {
		out.Params = append(out.Params, t.param(ctx, m, n, p))
	}
	if n.Value != nil && len(out.Params) == 0 {
		var want types.TypeInfo
		if tt := memberType(n); tt != nil {
			want = c.Info(tt, n.Decl.Scope, n.Decl.File)
		}
		sc, file := n.ValueSite.Scope, n.ValueSite.File
		if sc == nil {
			sc, file = n.Decl.Scope, n.Decl.File
		}
		if v, err := t.value(ctx, m, n.Value, want, sc, file); err == nil {
			out.Value, out.HasValue = v, true
		}
	}
	out.Annotations = t.annotations(ctx, m, n.Annotations)
	t.byPath[out.Path] = out
	for _, ch := range n.Children {
		if own(ch) {
			out.Children = append(out.Children, t.node(ctx, m, ch))
		}
	}
	return out
}

// memberType is the type a typed member is declared with, or nil.
func memberType(n *resolve.Node) ast.Type {
	if n.Decl.N == nil {
		return nil
	}
	switch n.Decl.N.Kind {
	case syntax.Value:
		return ast.Value{N: n.Decl.N}.Type()
	case syntax.Declare:
		return ast.Declare{N: n.Decl.N}.Type()
	}
	return nil
}

func (t *Tree) kindArgs(ctx context.Context, m *eval.Machine, n, k *resolve.Node) map[string]any {
	c := t.res.Checker
	params := c.KindParams(k, n)
	args := project.KindArgs(n)
	out := map[string]any{}
	if args.N != nil {
		list := args.Args()
		slots := c.ArgSlots(args, params, n.Decl.Scope, n.Decl.File)
		for i, a := range list {
			if i >= len(slots) || slots[i] < 0 || slots[i] >= len(params) {
				continue
			}
			p := params[slots[i]]
			var e ast.Expr
			switch a := a.(type) {
			case ast.PositionalArg:
				e = a.Expr()
			case ast.NamedArg:
				e = a.Expr()
			}
			if e == nil {
				continue
			}
			v, err := t.value(ctx, m, e, p.Info(c), n.Decl.Scope, n.Decl.File)
			if err != nil {
				continue
			}
			if p.Variadic {
				l, _ := out[p.Name].([]any)
				out[p.Name] = append(l, v)
				continue
			}
			out[p.Name] = v
		}
	}
	for _, p := range params {
		if _, ok := out[p.Name]; ok {
			continue
		}
		pp := ast.Param{N: p.N}
		if pp.N == nil || pp.Default() == nil {
			continue
		}
		sc := k.Body
		if sc == nil {
			sc = k.Decl.Scope
		}
		if v, err := t.value(ctx, m, pp.Default(), p.Info(c), sc, k.Decl.File); err == nil {
			out[p.Name] = v
		}
	}
	return out
}

func (t *Tree) param(ctx context.Context, m *eval.Machine, n *resolve.Node, p types.Param) Member {
	c := t.res.Checker
	pp := ast.Param{N: p.N}
	sc := n.Body
	if sc == nil {
		sc = n.Decl.Scope
	}
	mem := Member{Name: p.Name, Type: t.typeOf(p.Info(c)), Optional: pp.N != nil && pp.Question() != nil}
	if pp.N == nil {
		return mem
	}
	if d := pp.Default(); d != nil {
		if v, err := t.value(ctx, m, d, p.Info(c), sc, n.Decl.File); err == nil {
			mem.Default, mem.HasDefault = v, true
		}
	}
	mem.Doc = docText(pp.Doc())
	var sites []resolve.Site
	for _, a := range pp.Annotations() {
		sites = append(sites, resolve.Site{File: n.Decl.File, N: a.N, Scope: sc})
	}
	mem.Annotations = t.annotations(ctx, m, sites)
	return mem
}

// Members are a record type's members in order: those its body declares.
// It answers nil for a node that isn't a record type.
func (t *Tree) Members(ctx context.Context, n *Node) []Member {
	if n == nil || n.n == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.members(ctx, n.n)
}

// TypeMembers are the members of the record type a Type names, as a
// member's type, in order.
func (t *Tree) TypeMembers(ctx context.Context, ty Type) []Member {
	if !ty.Record {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	d := t.declOf(ty)
	if d == nil {
		return nil
	}
	return t.members(ctx, d)
}

func (t *Tree) declOf(ty Type) *resolve.Node {
	var found *resolve.Node
	var visit func(*resolve.Tree)
	seen := map[*resolve.Tree]bool{}
	visit = func(tr *resolve.Tree) {
		if tr == nil || seen[tr] || found != nil {
			return
		}
		seen[tr] = true
		tr.Walk(func(n *resolve.Node) {
			if found == nil && n.Path() == ty.Path && packageName(n) == ty.Package {
				found = n
			}
		})
		for _, p := range tr.Imports {
			visit(p.Tree)
		}
	}
	visit(t.res.Tree)
	return found
}

func (t *Tree) members(ctx context.Context, d *resolve.Node) []Member {
	c := t.res.Checker
	if !c.IsType(d) || c.IsEnum(d) {
		return nil
	}
	m := t.machine()
	var out []Member
	for _, ch := range d.Children {
		if ch.Shape != resolve.ShapeValue && ch.Shape != resolve.ShapeDeclared {
			continue
		}
		tt := memberType(ch)
		if tt == nil || c.KindOf(ch) != nil {
			continue
		}
		info := c.Info(tt, ch.Decl.Scope, ch.Decl.File)
		mem := Member{Name: ch.Name, Type: t.typeOf(info), Doc: docOf(ch.Docs), Annotations: t.annotations(ctx, m, ch.Annotations)}
		switch ch.Decl.N.Kind {
		case syntax.Value:
			mem.Optional = ast.Value{N: ch.Decl.N}.Question() != nil
		case syntax.Declare:
			mem.Optional = ast.Declare{N: ch.Decl.N}.Question() != nil
		}
		if ch.Value != nil {
			sc, file := ch.ValueSite.Scope, ch.ValueSite.File
			if sc == nil {
				sc, file = ch.Decl.Scope, ch.Decl.File
			}
			if v, err := t.value(ctx, m, ch.Value, info, sc, file); err == nil {
				mem.Default, mem.HasDefault = v, true
			}
		}
		out = append(out, mem)
	}
	return out
}

func (t *Tree) annotations(ctx context.Context, m *eval.Machine, sites []resolve.Site) []Annotation {
	c := t.res.Checker
	var out []Annotation
	for _, s := range sites {
		if s.N == nil || s.N.Kind != syntax.Annotation {
			continue
		}
		d := c.AnnotationDecl(s)
		if d == nil {
			continue
		}
		a := Annotation{Name: d.Name, Package: packageName(d), Args: map[string]any{}}
		args := ast.Annotation{N: s.N}.Args()
		if args.N != nil {
			params := c.Params(d)
			slots := c.ArgSlots(args, params, s.Scope, s.File)
			for i, arg := range args.Args() {
				if i >= len(slots) || slots[i] < 0 || slots[i] >= len(params) {
					continue
				}
				p := params[slots[i]]
				var e ast.Expr
				switch arg := arg.(type) {
				case ast.PositionalArg:
					e = arg.Expr()
				case ast.NamedArg:
					e = arg.Expr()
				}
				if e == nil {
					continue
				}
				if v, err := t.value(ctx, m, e, p.Info(c), s.Scope, s.File); err == nil {
					a.Args[p.Name] = v
				}
			}
		}
		out = append(out, a)
	}
	return out
}

// value evaluates an expression where a value of type want stands: a bare
// name where an enum is expected is its variant, as the checker reads it.
func (t *Tree) value(ctx context.Context, m *eval.Machine, e ast.Expr, want types.TypeInfo, sc *resolve.Scope, file *resolve.File) (any, error) {
	c := t.res.Checker
	d := want.Decl
	switch x := e.(type) {
	case ast.PathExpr:
		if d != nil && c.IsEnum(d) {
			if segs := resolve.PathSegs(x.Path().N); len(segs) == 1 {
				if v := c.Variant(d, segs[0]); v != nil {
					return v.Name, nil
				}
			}
		}
	case ast.ArrayExpr:
		var elem types.TypeInfo
		if d != nil && resolve.IsBuiltin(d) && (d.Name == "List" || d.Name == "Set") && len(want.Args) > 0 {
			elem = want.Args[0]
		}
		out := []any{}
		for _, el := range x.Exprs() {
			v, err := t.value(ctx, m, el, elem, sc, file)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case ast.MapExpr:
		var elem types.TypeInfo
		if d != nil && resolve.IsBuiltin(d) && d.Name == "Map" && len(want.Args) > 1 {
			elem = want.Args[1]
		}
		out := map[string]any{}
		for _, en := range x.MapEntries() {
			segs := resolve.PathSegs(en.Path().N)
			if len(segs) == 0 || en.Expr() == nil {
				continue
			}
			ew := elem
			if d != nil && c.IsType(d) && !resolve.IsBuiltin(d) {
				if mt := d.Child(segs[0]); mt != nil {
					if tt := memberType(mt); tt != nil {
						ew = c.Info(tt, mt.Decl.Scope, mt.Decl.File)
					}
				}
			}
			v, err := t.value(ctx, m, en.Expr(), ew, sc, file)
			if err != nil {
				return nil, err
			}
			out[strings.Join(segs, ".")] = v
		}
		return out, nil
	default:
		// Every other expression evaluates as it stands.
	}
	v, err := m.Eval(ctx, sc, file, e)
	if err != nil {
		return nil, err
	}
	return plain(v), nil
}

func (t *Tree) typeOf(in types.TypeInfo) Type {
	c := t.res.Checker
	out := Type{Optional: in.Optional}
	d := in.Decl
	if d == nil {
		return out
	}
	out.Name = d.Name
	if !resolve.IsBuiltin(d) {
		out.Path, out.Package = d.Path(), packageName(d)
		if c.IsEnum(d) {
			for _, v := range d.Children {
				out.Variants = append(out.Variants, v.Name)
			}
		} else if c.IsType(d) {
			out.Record = true
		}
	}
	for _, a := range in.Args {
		out.Args = append(out.Args, t.typeOf(a))
	}
	return out
}

// packageName is the package a node of a package's tree belongs to, as
// its import names it, or "" for the tree's own.
func packageName(n *resolve.Node) string {
	p := project.PackageOf(n)
	if p == nil {
		return ""
	}
	if p.Git != nil {
		return p.Git.Name
	}
	return p.Name
}

// plain turns an interpreter value into a plain value.
func plain(v eval.Value) any {
	switch x := v.(type) {
	case []eval.Value:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = plain(e)
		}
		return out
	case map[string]eval.Value:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = plain(e)
		}
		return out
	case *eval.Record:
		out := make(map[string]any, len(x.Fields))
		for k, e := range x.Fields {
			out[k] = plain(e)
		}
		return out
	case eval.Ref:
		return Ref(x.Node.Path())
	case eval.Text:
		return x.Text
	case eval.TypeValue:
		return x.Name()
	case int:
		return int64(x)
	default:
		return v
	}
}

// fromPlain turns a plain value a caller passes into an interpreter value.
func fromPlain(v any) eval.Value {
	switch x := v.(type) {
	case []any:
		out := make([]eval.Value, len(x))
		for i, e := range x {
			out[i] = fromPlain(e)
		}
		return out
	case []string:
		out := make([]eval.Value, len(x))
		for i, e := range x {
			out[i] = e
		}
		return out
	case map[string]any:
		out := make(map[string]eval.Value, len(x))
		for k, e := range x {
			out[k] = fromPlain(e)
		}
		return out
	case int:
		return int64(x)
	case int32:
		return int64(x)
	case uint64:
		return int64(x)
	case float32:
		return float64(x)
	case Ref:
		return string(x)
	default:
		return v
	}
}

func docOf(sites []resolve.Site) string {
	var paras []string
	for _, s := range sites {
		if s.N == nil {
			continue
		}
		if t := docText(ast.Doc{N: s.N}); t != "" {
			paras = append(paras, t)
		}
	}
	return strings.Join(paras, "\n\n")
}

func docText(d ast.Doc) string {
	if d.N == nil {
		return ""
	}
	var lines []string
	for _, l := range strings.Split(d.N.Text(), "\n") {
		l = strings.TrimSpace(l)
		if rest, ok := strings.CutPrefix(l, "///"); ok {
			lines = append(lines, strings.TrimPrefix(rest, " "))
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
