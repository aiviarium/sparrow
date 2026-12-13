package rpc

// Named views (sparrow.views.reactive): a facet that imports std/views
// declares a view as `name: view(…)`, or in place as `view(name = …)`, and
// writes it in structure, in markup, or both. Either is read into the same
// tree of reactiveNodes, and that tree is compiled to the sparrow.views
// model the map values of view(…) compile to, against the names the view
// declares: its input, its state, its reads and its derived values, and the
// item and the result at hand inside a repeated body or a command's success.
//
// This file is the shared core. The expressions of a view are compiled by
// expr and invoke (reactive_expr.go), and every element beyond the core
// ones, a user-defined element's portable expansion included, by enhance
// (reactive_enhance.go), with the helpers here.

import (
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// reactive compiles one named view. The names in scope are vars; a name it
// declares is compiled the first time it is needed, so declarations may come
// in any order, and one that needs itself is reported.
type reactive struct {
	expanding []string // the chain of custom element definitions at this use
	*viewCompiler
	out      *viewsiface.View
	vars     map[string]binding       // the names in scope
	decls    map[string]*reactiveNode // the declarations not compiled yet
	order    []string                 // the names declared, in order
	visiting map[string]bool          // the declarations being compiled
	broken   map[string]bool          // the declarations that failed, reported already
	hidden   map[string]string        // the items no longer at hand, with the reason
	items    []string                 // the names of the items at hand, outermost first
}

// binding is a value a name stands for: where a renderer reads it, and its
// type, unknown where the facet can't say.
type binding struct {
	src viewsiface.Source
	typ atHand
}

// reactiveNode is one node of a view as written, in structure or in markup:
// an element with its attributes and body, or a run of text. In structure,
// `id: stack(axis = horizontal) { … }` has the kind stack, the id id, an
// attribute axis and a body; `<stack id="id" axis="horizontal">…</stack>` is
// the same node. A member `title = "…"` of a body is an attribute, flags
// `<searchable>` and bare attributes are true, and `@display(…)` and
// `@display="…"` are notes.
type reactiveNode struct {
	Kind  string         // the element's name, its path's last segment; "" for text
	ID    string         // the id it has or the name it is declared with; "" for none
	IDAt  *syntax.Node   // where ID is written
	Attrs []reactiveAttr // its attributes and named arguments, in order
	Pos   []reactiveAttr // its positional arguments, in structure
	Notes []reactiveAttr // its annotations, by name, with their first argument
	Body  []*reactiveNode
	Text  []reactivePart // a text's Markdown and inserts
	At    *syntax.Node   // where it is written
}

// reactiveAttr is an attribute, an argument or an annotation. Value is nil
// for a flag, which is true, and for an argument that is no expression, as a
// type, which Whole holds as written.
type reactiveAttr struct {
	Name  string
	Value ast.Expr
	At    *syntax.Node // its value, or else all of it
	Whole *syntax.Node // all of it: name = value, name={value} or value
	Flag  bool
}

// written is an attribute's value as written: its text after its name,
// without the braces or quotes around it.
func (a reactiveAttr) written() string {
	text := a.At.Text()
	if a.Whole != nil {
		text = a.Whole.Text()
		if _, v, ok := strings.Cut(text, "="); ok && a.Name != "" {
			text = v
		}
	}
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "{") && strings.HasSuffix(text, "}") || strings.HasPrefix(text, `"`) && strings.HasSuffix(text, `"`) {
		text = text[1 : len(text)-1]
	}
	return strings.Join(strings.Fields(text), "")
}

// reactivePart is a part of a text: authored Markdown, or an insert.
type reactivePart struct {
	Markdown string
	Insert   *ast.Insert
}

// attr is the value of the attribute name, nil where it is absent or a flag.
func (n *reactiveNode) attr(name string) ast.Expr {
	if a := n.named(name); a != nil {
		return a.Value
	}
	return nil
}

// named is the attribute name, or nil.
func (n *reactiveNode) named(name string) *reactiveAttr {
	for i := range n.Attrs {
		if n.Attrs[i].Name == name {
			return &n.Attrs[i]
		}
	}
	return nil
}

// has reports whether the node has the attribute name, a flag included.
func (n *reactiveNode) has(name string) bool { return n.named(name) != nil }

// arg is the argument named name, or else the positional one at index i.
func (n *reactiveNode) arg(i int, name string) *reactiveAttr {
	if a := n.named(name); a != nil {
		return a
	}
	if i >= 0 && i < len(n.Pos) {
		return &n.Pos[i]
	}
	return nil
}

// site is where an attribute is written, or else the node.
func (n *reactiveNode) site(name string) *syntax.Node {
	if a := n.named(name); a != nil {
		return a.At
	}
	return n.At
}

// --- registration ---

// isReactive reports whether a view(…) statement is a named view of
// std/views rather than a view value of std/sparrow, whose second argument
// is its map.
func isReactive(s *bind.Stmt) bool {
	if s.Pkg != "sparrow" || s.Kind != "view" {
		return false
	}
	_, legacy := s.Args.Get(1, "value").(ast.MapExpr)
	return !legacy
}

// viewNameArg is the name a view gives explicitly, or nil.
func viewNameArg(s *bind.Stmt) ast.Expr {
	if e := s.Args.Named["name"]; e != nil {
		return e
	}
	if len(s.Args.Pos) > 0 {
		if _, ok := s.Args.Pos[0].(ast.StringLit); ok {
			return s.Args.Pos[0]
		}
	}
	return nil
}

// viewName is the name of the view a statement authors: a named view's
// own, or else the name it is declared with (sparrow.views.reactive.semantic_tree).
func viewName(s *bind.Stmt) string {
	if !isReactive(s) {
		return s.Args.String(0, "name")
	}
	if e := viewNameArg(s); e != nil {
		return bind.Text(e)
	}
	return s.Node.Name
}

// --- reading: structure and markup into nodes ---

// nodeOf reads a declaration, an invocation or an element as a node, nil
// where it is none of them.
func (r *reactive) nodeOf(n *syntax.Node) *reactiveNode {
	switch n.Kind {
	case syntax.Tag:
		return r.tagNode(n)
	case syntax.Declare:
		d := ast.Declare{N: n}
		out := &reactiveNode{ID: resolve.PathText(d.Path().N), IDAt: d.Path().N, At: n}
		t, ok := d.Type().(ast.NamedType)
		if !ok {
			r.errorAt(n, "%s is declared as a part of the view, as %s: stack(…) or %s: state(…)", out.ID, out.ID, out.ID)
			return nil
		}
		out.Kind = last(resolve.PathSegs(t.Path().N))
		r.args(out, t.Args(), t.Flags())
		r.notes(out, d.Annotations())
		r.bodyOf(out, d.Body())
		return out
	case syntax.TextNode:
		t := ast.TextNode{N: n}
		out := &reactiveNode{Kind: last(resolve.PathSegs(t.Path().N)), At: n}
		r.notes(out, t.Annotations())
		r.bodyOf(out, t.ProseBlock())
		return out
	case syntax.Invoke:
		inv := ast.Invoke{N: n}
		out := &reactiveNode{Kind: last(resolve.PathSegs(inv.Path().N)), At: n}
		r.args(out, inv.Args(), inv.Flags())
		r.notes(out, inv.Annotations())
		r.bodyOf(out, inv.Body())
		return out
	}
	r.errorAt(n, "this isn't a part of a view: write an element, a declaration or text")
	return nil
}

// args reads an invocation's arguments and flags as a node's attributes.
func (r *reactive) args(n *reactiveNode, args ast.Args, flags ast.Flags) {
	if flags.N != nil {
		for _, t := range flags.Idents() {
			n.Attrs = append(n.Attrs, reactiveAttr{Name: t.Text, At: flags.N, Flag: true})
		}
	}
	if args.N == nil {
		return
	}
	for _, a := range args.Args() {
		switch a := a.(type) {
		case ast.NamedArg:
			if a.Ident() != nil {
				n.Attrs = append(n.Attrs, reactiveAttr{Name: a.Ident().Text, Value: a.Expr(), At: valueNode(a.N), Whole: a.N})
			}
		case ast.PositionalArg:
			n.Pos = append(n.Pos, reactiveAttr{Value: a.Expr(), At: a.N, Whole: a.N})
		}
	}
}

// valueNode is the value an argument or a member holds: its last node.
func valueNode(n *syntax.Node) *syntax.Node {
	for i := len(n.Children) - 1; i >= 0; i-- {
		if c, ok := n.Children[i].(*syntax.Node); ok {
			return c
		}
	}
	return n
}

// notes reads a declaration's annotations as a node's notes.
func (r *reactive) notes(n *reactiveNode, anns []ast.Annotation) {
	for _, a := range anns {
		x := reactiveAttr{Name: resolve.PathText(a.Path().N), At: a.N, Flag: true}
		if a.Args().N != nil {
			if args := a.Args().Args(); len(args) > 0 {
				if p, ok := args[0].(ast.PositionalArg); ok {
					x.Value, x.At, x.Flag = p.Expr(), valueNode(p.N), false
				}
			}
		}
		n.Notes = append(n.Notes, x)
	}
}

// bodyOf reads a body: members in structure, each an element, a
// declaration, an attribute or text, or one text in markup.
func (r *reactive) bodyOf(n *reactiveNode, b ast.Body) {
	switch b := b.(type) {
	case ast.StructBody:
		for _, m := range b.Members() {
			x := m.Syntax()
			switch x.Kind {
			case syntax.CommentLine, syntax.Doc:
			case syntax.Set:
				s := ast.Set{N: x}
				n.Attrs = append(n.Attrs, reactiveAttr{Name: resolve.PathText(s.Path().N), Value: s.Expr(), At: valueNode(x)})
			case syntax.ProseLines, syntax.ProseBlock:
				n.Body = append(n.Body, r.prose([]syntax.Elem{x}, x)...)
			default:
				if c := r.nodeOf(x); c != nil {
					n.Body = append(n.Body, c)
				}
			}
		}
	case ast.ProseBlock:
		n.Body = append(n.Body, r.prose(b.N.Children, b.N)...)
	case ast.DoBlock:
		r.errorAt(b.N, "a view holds elements, declarations and text, not code")
	}
}

// tagNode reads an element written in markup: its attributes, its id, its
// `@name` notes, and its content.
func (r *reactive) tagNode(tag *syntax.Node) *reactiveNode {
	t := ast.Tag{N: tag}
	n := &reactiveNode{Kind: last(resolve.PathSegs(t.Path().N)), At: tag}
	for _, a := range t.TagAttrs() {
		id := a.Ident()
		if id == nil {
			continue
		}
		x := reactiveAttr{Name: id.Text, At: a.N, Whole: a.N}
		switch {
		case a.LBrace() != nil && a.Expr() == nil:
			r.errorAt(a.N, "%s holds an expression between its braces", id.Text)
			continue
		case a.LBrace() != nil:
			x.Value = a.Expr()
		case a.StringLit().N != nil:
			x.Value = a.StringLit()
		default:
			x.Flag = true
		}
		if x.Value != nil {
			x.At = x.Value.Syntax()
		}
		switch {
		case a.At() != nil:
			n.Notes = append(n.Notes, x)
		case id.Text == "id":
			if s, ok := x.Value.(ast.StringLit); ok {
				n.ID, _ = resolve.StringValue(s.N)
				n.IDAt = s.N
			} else {
				r.errorAt(a.N, "an element's id is written as text: id=\"…\"")
			}
		default:
			n.Attrs = append(n.Attrs, x)
		}
	}
	n.Body = r.prose(tagContent(tag), tag)
	return n
}

// tagContent is what stands between an element's start and its end.
func tagContent(tag *syntax.Node) []syntax.Elem {
	start := -1
	for i, c := range tag.Children {
		switch c := c.(type) {
		case *syntax.Token:
			if c.Kind == syntax.TagSelfEnd {
				return nil
			}
			if c.Kind == syntax.TagEnd && start < 0 {
				start = i + 1
			}
		case *syntax.Node:
			if c.Kind == syntax.TagClose {
				if start < 0 {
					return nil
				}
				return tag.Children[start:i]
			}
		}
	}
	if start < 0 {
		return nil
	}
	return tag.Children[start:]
}

// prose reads text: each element in it is a node, and the text between
// them, its Markdown and inserts, a text node.
func (r *reactive) prose(es []syntax.Elem, at *syntax.Node) []*reactiveNode {
	p := proseReader{r: r}
	p.elems(es, at)
	p.flush()
	return p.out
}

// proseReader reads text into nodes. A run is the text since the last
// element, with a NUL where each insert stands.
type proseReader struct {
	r       *reactive
	out     []*reactiveNode
	b       strings.Builder
	inserts []ast.Insert
	at      *syntax.Node
	pipe    bool // the next text follows a line's |
}

func (p *proseReader) elems(es []syntax.Elem, at *syntax.Node) {
	for _, c := range es {
		switch c := c.(type) {
		case *syntax.Token:
			p.token(c, at)
		case *syntax.Node:
			switch c.Kind {
			case syntax.Tag:
				p.flush()
				p.out = append(p.out, p.r.tagNode(c))
			case syntax.Insert:
				p.mark(c)
				p.b.WriteByte(0)
				p.inserts = append(p.inserts, ast.Insert{N: c})
			case syntax.ProseLine, syntax.ProseLines, syntax.ProseBlock, syntax.DocLine:
				p.elems(c.Children, c)
			default:
				p.mark(c)
				p.b.WriteString(c.Text())
			}
		}
	}
}

func (p *proseReader) token(t *syntax.Token, at *syntax.Node) {
	switch t.Kind {
	case syntax.LBrace2, syntax.RBrace2:
		return
	case syntax.Pipe:
		// A line's indentation, before its |, isn't text, nor is the space
		// after it.
		s := p.b.String()
		p.b.Reset()
		p.b.WriteString(strings.TrimRight(s, " \t"))
		p.pipe = true
		return
	}
	text := t.Text
	if p.pipe {
		text, p.pipe = strings.TrimPrefix(text, " "), false
	}
	if strings.TrimSpace(text) != "" {
		p.mark(at)
	}
	p.b.WriteString(text)
}

func (p *proseReader) mark(n *syntax.Node) {
	if p.at == nil {
		p.at = n
	}
}

// flush ends a run, a text node where it holds anything.
func (p *proseReader) flush() {
	s, inserts, at := cleanProse(p.b.String()), p.inserts, p.at
	p.b.Reset()
	p.inserts, p.at, p.pipe = nil, nil, false
	if len(inserts) == 0 && strings.TrimSpace(s) == "" {
		return
	}
	n := &reactiveNode{At: at}
	for i, seg := range strings.Split(s, "\x00") {
		if seg != "" {
			n.Text = append(n.Text, reactivePart{Markdown: seg})
		}
		if i < len(inserts) {
			n.Text = append(n.Text, reactivePart{Insert: &inserts[i]})
		}
	}
	p.out = append(p.out, n)
}

// cleanProse is a run's Markdown without the indentation its lines share,
// or the spaces at their ends and the run's.
func cleanProse(s string) string {
	lines := strings.Split(s, "\n")
	indent := -1
	for i, l := range lines {
		l = strings.TrimRight(l, " \t")
		lines[i] = l
		if l == "" {
			continue
		}
		if n := len(l) - len(strings.TrimLeft(l, " \t")); indent < 0 || n < indent {
			indent = n
		}
	}
	for i, l := range lines {
		if len(l) >= indent && indent > 0 {
			lines[i] = l[indent:]
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// --- the view ---

// reactiveView compiles a named view (sparrow.views.reactive).
func (v *viewCompiler) reactiveView(s *bind.Stmt) *viewsiface.View {
	r := &reactive{viewCompiler: v, vars: map[string]binding{}, decls: map[string]*reactiveNode{},
		visiting: map[string]bool{}, broken: map[string]bool{}, hidden: map[string]string{}}
	root := r.nodeOf(s.Node.Decl.N)
	if root == nil {
		return nil
	}
	return r.compileView(root, s.Node)
}

// compileView compiles a view's node: its attributes, then its declarations,
// which what follows refers to, then its actions and its body.
func (r *reactive) compileView(root *reactiveNode, node *resolve.Node) *viewsiface.View {
	out := &viewsiface.View{}
	r.out = out
	root.ID = "" // the name it is declared with, which isn't an element's id
	if len(root.Pos) > 0 {
		if _, ok := root.Pos[0].Value.(ast.StringLit); ok {
			root.Pos = root.Pos[1:] // the view's name
		}
	}
	r.attrs(root, out, "name", "input")
	if out.Summary == "" {
		out.Summary = DocOf(node)
	}
	if e := root.attr("input"); e != nil {
		if t := r.f.typeNamed(bind.Text(e)); t != nil {
			out.Input, r.input = t.ID, at(SparrowRef{Kind: schema.RefNamed, Type: t})
			r.vars["input"] = binding{src: viewsiface.Source{Tag: viewsiface.SourceInput, Input: []uint64{}}, typ: r.input}
		} else {
			r.errorf(e, "%s has no type %s", r.f.Name, bind.Text(e))
		}
	}
	var content, actions []*reactiveNode
	for _, x := range root.Body {
		switch x.Kind {
		case "state", "read", "derived":
			r.register(x)
		case "actions":
			actions = append(actions, x)
		default:
			content = append(content, x)
		}
	}
	// The state first, in the order declared, then what needs it.
	for _, kinds := range []string{"state", ""} {
		for _, name := range r.order {
			if x := r.decls[name]; x != nil && (kinds == "" || x.Kind == kinds) {
				r.declare(nil, name)
			}
		}
	}
	for _, a := range actions {
		r.only(a, 0)
		if out.Actions == nil {
			out.Actions = []viewsiface.Element{}
		}
		out.Actions = append(out.Actions, r.contents(a.Body)...)
	}
	out.Body = r.contents(content)
	return out
}

// register takes a declaration of the view's state, a read or a derived
// value, each by its own name.
func (r *reactive) register(x *reactiveNode) {
	site := x.IDAt
	if site == nil {
		site = x.At
	}
	_, taken := r.vars[x.ID]
	switch {
	case x.ID == "":
		r.errorAt(x.At, "<%s> declares a value by its name: name: %s(…), or <%s id=\"name\">", x.Kind, x.Kind, x.Kind)
	case !stateGrammar.MatchString(x.ID):
		r.errorAt(site, "%s isn't the name of a value of a view: it starts with a letter a-z, then has a-z, 0-9 and _", strconv.Quote(x.ID))
	case taken || r.decls[x.ID] != nil:
		r.errorAt(site, "the view declares %s twice", x.ID)
	default:
		r.decls[x.ID] = x
		r.order = append(r.order, x.ID)
	}
}

// declare compiles the declaration of name, which site needs, and reports
// one that needs itself (sparrow.views.reactive.typed_bindings).
func (r *reactive) declare(site *syntax.Node, name string) (binding, bool) {
	x := r.decls[name]
	if r.visiting[name] {
		r.errorAt(site, "%s depends on itself", name)
		return binding{}, false
	}
	r.visiting[name] = true
	var b binding
	ok := false
	switch x.Kind {
	case "state":
		b, ok = r.declState(x)
	case "read":
		b, ok = r.declRead(x)
	case "derived":
		b, ok = r.declDerived(x)
	}
	delete(r.visiting, name)
	delete(r.decls, name)
	if ok {
		r.vars[name] = b
	} else {
		r.broken[name] = true
	}
	return b, ok
}

// declState declares a value of the view's state: its type, T? for one that
// starts unset and List(T) for several, and its initial value, a literal or
// a part of the view's input (sparrow.views.state.declaring).
func (r *reactive) declState(x *reactiveNode) (binding, bool) {
	r.only(x, 1, "type", "initial")
	t := x.arg(0, "type")
	if t == nil {
		r.errorAt(x.At, "the state %s has a type: %s: state(Type)", x.ID, x.ID)
		return binding{}, false
	}
	ty, ok := r.typeOf(*t)
	if !ok {
		return binding{}, false
	}
	st := viewsiface.State{Name: x.ID, Type: ty.id, Many: ty.many}
	vs := viewState{ty.ref, ty.many}
	r.state[x.ID] = vs
	init := x.attr("initial")
	switch {
	case init != nil:
		b, good := r.eval(init)
		switch {
		case !good:
		case isNull(b.src) && (ty.optional || ty.many):
		case b.src.Tag != viewsiface.SourceValue && b.src.Tag != viewsiface.SourceInput:
			r.errorf(init, "the initial value of a state is a literal or a part of the view's input")
		default:
			r.holds(init, x.ID, b.typ, "its initial value")
			src := b.src
			st.Initial = &src
		}
	case !ty.many && !ty.optional:
		r.errorAt(t.At, "the state %s starts with a value: give it one with initial = …, or write %s? for one that starts unset", x.ID, ty.name)
	}
	r.out.State = append(r.out.State, st)
	return binding{src: viewsiface.Source{Tag: viewsiface.SourceState, State: viewsiface.StateRef{Name: x.ID}}, typ: at(vs.typ())}, true
}

// stateTypeOf is the type of a value of state as written.
type stateTypeOf struct {
	name           string
	id             uint64
	ref            SparrowRef
	many, optional bool
}

// typeOf reads the type of a value of state: a type of the facet or a
// built-in type, by its name, T? or List(T).
func (r *reactive) typeOf(a reactiveAttr) (stateTypeOf, bool) {
	site, text := a.At, a.written()
	var out stateTypeOf
	if s, ok := strings.CutSuffix(text, "?"); ok {
		text, out.optional = s, true
	}
	if s, ok := strings.CutPrefix(text, "List("); ok && strings.HasSuffix(s, ")") {
		text, out.many = strings.TrimSuffix(s, ")"), true
	}
	out.name = text
	if t := r.f.typeNamed(text); t != nil {
		out.id, out.ref = t.ID, SparrowRef{Kind: schema.RefNamed, Type: t}
		return out, true
	}
	if id, ok := builtinTypes[text]; ok {
		out.id, out.ref = id, builtinRef(id)
		return out, true
	}
	r.errorAt(site, "%s has no type %s, and it is no built-in type: a state holds a type, T? where it may be unset, or List(T)", r.f.Name, text)
	return out, false
}

// declRead declares a read: a call the view makes itself and shares,
// whose result its name stands for (sparrow.views.reactive.dependencies).
func (r *reactive) declRead(x *reactiveNode) (binding, bool) {
	r.only(x, 1, "call")
	c := x.arg(0, "call")
	if c == nil || c.Value == nil {
		r.errorAt(x.At, "the read %s names the call it makes: %s: read(service.method(…))", x.ID, x.ID)
		return binding{}, false
	}
	call, t := r.invoke(c.Value, true)
	if t.known() && (t.ref.Kind == schema.RefStream || t.ref.Kind == schema.RefByteStream) {
		r.errorf(c.Value, "a named read returns one value: attach a stream directly to the element that follows it")
		return binding{}, false
	}
	if call == nil {
		return binding{}, false
	}
	r.out.Reads = append(r.out.Reads, viewsiface.Read{Name: x.ID, Call: *call})
	return binding{src: viewsiface.Source{Tag: viewsiface.SourceRead, Read: viewsiface.StateRef{Name: x.ID}}, typ: t}, true
}

// declDerived declares a derived value: its name stands for its expression,
// inlined where it is used.
func (r *reactive) declDerived(x *reactiveNode) (binding, bool) {
	r.only(x, 1, "value")
	e := x.arg(0, "value")
	if e == nil || e.Value == nil {
		r.errorAt(x.At, "the derived value %s names what it computes: %s: derived(expression)", x.ID, x.ID)
		return binding{}, false
	}
	return r.eval(e.Value)
}

// --- names ---

// lookup finds what a name written at site stands for in scope, compiling
// its declaration where it isn't yet, and reports a name the view doesn't
// have or an item no longer at hand.
func (r *reactive) lookup(site *syntax.Node, name string) (binding, bool) {
	if why, ok := r.hidden[name]; ok {
		r.errorAt(site, "%s isn't at hand here: %s", name, why)
		return binding{}, false
	}
	if b, ok := r.vars[name]; ok {
		return b, true
	}
	if r.decls[name] != nil {
		return r.declare(site, name)
	}
	if r.broken[name] {
		return binding{}, false
	}
	r.errorAt(site, "the view has no %s: declare it as %s: state(…), read(…) or derived(…)", name, name)
	return binding{}, false
}

// has reports whether a name stands for something in scope, without
// reporting anything.
func (r *reactive) has(name string) bool {
	_, hidden := r.hidden[name]
	_, bound := r.vars[name]
	return hidden || bound || r.decls[name] != nil || r.broken[name]
}

// pathOf is what a name and the members after it stand for.
func (r *reactive) pathOf(site *syntax.Node, segs []string) (binding, bool) {
	if len(segs) == 0 {
		r.errorAt(site, "a name is missing")
		return binding{}, false
	}
	b, ok := r.lookup(site, segs[0])
	for _, s := range segs[1:] {
		if !ok {
			break
		}
		b, ok = r.selectMember(ast.PathExpr{N: site}, b, s)
	}
	return b, ok
}

// names follows members, by a text of names joined by dots, as key="id"
// and field="meta.note", from a value of type from.
func (r *reactive) names(e ast.Expr, from atHand, what string) ([]uint64, atHand) {
	out := []uint64{}
	text, ok := resolve.StringValue(e.Syntax())
	if pe, isPath := e.(ast.PathExpr); !ok && isPath {
		text, ok = resolve.PathText(pe.Path().N), true
	}
	if !ok {
		r.errorf(e, "the members are written by their names, as \"id\" or \"meta.note\"")
		return out, atHand{}
	}
	cur := from
	for _, name := range strings.Split(text, ".") {
		tag, next, ok := r.step(e.Syntax(), cur, name, what)
		if !ok {
			return out, atHand{}
		}
		out, cur = append(out, tag), next
	}
	return out, cur
}

// within compiles what fn does with a new item at hand, named name where it
// isn't empty: an entry of a repeated body, or a command's result. The items
// around it are no longer at hand there, for the reason why
// (sparrow.views.reactive.typed_bindings).
func (r *reactive) within(site *syntax.Node, name string, b binding, why string, fn func()) {
	saved := map[string]*string{}
	for _, it := range r.items {
		if w, ok := r.hidden[it]; ok {
			saved[it] = &w
		} else {
			saved[it] = nil
		}
		r.hidden[it] = why
	}
	bound := false
	switch {
	case name == "":
	case !stateGrammar.MatchString(name):
		r.errorAt(site, "%s isn't a name: it starts with a letter a-z, then has a-z, 0-9 and _", strconv.Quote(name))
	case r.has(name):
		r.errorAt(site, "%s names a value of the view already: give this one another name", name)
	default:
		r.vars[name] = b
		r.items = append(r.items, name)
		bound = true
	}
	fn()
	if bound {
		delete(r.vars, name)
		r.items = r.items[:len(r.items)-1]
	}
	for it, w := range saved {
		if w == nil {
			delete(r.hidden, it)
		} else {
			r.hidden[it] = *w
		}
	}
}

// itemSrc is the item at hand, whole.
func itemSrc() viewsiface.Source {
	return viewsiface.Source{Tag: viewsiface.SourceItem, Item: []uint64{}}
}

// eval compiles an expression, and reports whether it compiled without an
// error, which it has reported.
func (r *reactive) eval(e ast.Expr) (binding, bool) {
	was := r.failed
	r.failed = false
	b := r.expr(e)
	ok := !r.failed
	r.failed = r.failed || was
	return b, ok
}

// isNull reports whether a source is null, which no value is.
func isNull(s viewsiface.Source) bool {
	return s.Tag == viewsiface.SourceCompute && s.Compute != nil && s.Compute.Op == "null"
}

// --- conditions ---

// cond compiles a test as a Condition.
func (r *reactive) cond(e ast.Expr) *viewsiface.Condition {
	b, ok := r.eval(e)
	if !ok {
		return nil
	}
	return r.condOf(e.Syntax(), b)
}

// condOf is a Bool value as a Condition. A comparison with a literal, with
// null, and the boolean operations are the conditions every renderer reads;
// any other value is compared with true.
func (r *reactive) condOf(site *syntax.Node, b binding) *viewsiface.Condition {
	if x := b.src.Compute; b.src.Tag == viewsiface.SourceCompute && x != nil {
		switch x.Op {
		case "and", "or":
			cs := []viewsiface.Condition{}
			for _, a := range x.Args {
				cs = append(cs, *r.condOf(site, binding{src: a}))
			}
			if x.Op == "and" {
				return &viewsiface.Condition{Tag: viewsiface.ConditionAll, All: cs}
			}
			return &viewsiface.Condition{Tag: viewsiface.ConditionAny, Any: cs}
		case "not":
			if len(x.Args) == 1 {
				return not(*r.condOf(site, binding{src: x.Args[0]}))
			}
		case "==", "!=", "<", ">", "<=", ">=":
			if c := compareOf(x); c != nil {
				return c
			}
		}
	}
	if b.typ.known() && !same(b.typ.ref, builtinRef(schema.TypeBool)) {
		r.errorAt(site, "a test is a Bool, and this is a %s: compare it, as x != null", b.typ.ref)
	}
	return &viewsiface.Condition{Tag: viewsiface.ConditionCompare,
		Compare: viewsiface.Comparison{Source: b.src, Value: viewsiface.Literal{Tag: viewsiface.LiteralBool, Bool: true}}}
}

func not(c viewsiface.Condition) *viewsiface.Condition {
	return &viewsiface.Condition{Tag: viewsiface.ConditionNot, Not: &c}
}

// flipped is a comparison with its sides swapped.
var flipped = map[string]string{"==": "==", "!=": "!=", "<": ">", ">": "<", "<=": ">=", ">=": "<="}

// compareOf is a comparison of a value with a literal or null as a
// Condition, nil for any other.
func compareOf(x *viewsiface.Expression) *viewsiface.Condition {
	if len(x.Args) != 2 {
		return nil
	}
	a, b, op := x.Args[0], x.Args[1], x.Op
	switch {
	case isNull(a) || isNull(b):
		if isNull(a) {
			a = b
		}
		holds := viewsiface.Condition{Tag: viewsiface.ConditionHolds, Holds: a}
		switch op {
		case "!=":
			return &holds
		case "==":
			return not(holds)
		}
		return nil
	case a.Tag == viewsiface.SourceValue && b.Tag != viewsiface.SourceValue:
		a, b, op = b, a, flipped[op]
	case b.Tag != viewsiface.SourceValue:
		return nil
	}
	cmp := func(o viewsiface.CompareOp) viewsiface.Condition {
		return viewsiface.Condition{Tag: viewsiface.ConditionCompare, Compare: viewsiface.Comparison{Source: a, Op: o, Value: b.Value}}
	}
	var c viewsiface.Condition
	switch op {
	case "==":
		c = cmp(0)
	case "!=":
		return not(cmp(0))
	case "<":
		c = cmp(viewsiface.OpLess)
	case ">":
		c = cmp(viewsiface.OpGreater)
	case "<=":
		return not(cmp(viewsiface.OpGreater))
	case ">=":
		return not(cmp(viewsiface.OpLess))
	}
	return &c
}

// when shows elements only while a condition holds: the one element itself
// where it has no condition of its own, or a stack of them.
func (r *reactive) when(els []viewsiface.Element, c *viewsiface.Condition) []viewsiface.Element {
	if len(els) == 0 || c == nil {
		return els
	}
	if len(els) == 1 {
		if cm := common(&els[0]); cm != nil && cm.When == nil {
			cm.When = c
			return els
		}
	}
	return []viewsiface.Element{viewsiface.El(viewsiface.Stack{Common: viewsiface.Common{When: c}, Body: els})}
}

// common is what every element has, its id and its condition, or nil for a
// variant this version doesn't know.
func common(el *viewsiface.Element) *viewsiface.Common {
	rv := reflect.ValueOf(el).Elem()
	for _, m := range membersOf(rv.Type()) {
		if m.tag != el.Tag {
			continue
		}
		if c := rv.FieldByIndex(m.index).FieldByName("Common"); c.IsValid() {
			return c.Addr().Interface().(*viewsiface.Common)
		}
	}
	return nil
}

// --- attributes ---

// attrs reads a node's attributes into the struct of the model dst points
// to, by the members' names, but those the caller reads itself, own: text,
// a flag or true or false, an enum's value by its name, a number, a test,
// a literal or a value. Its id is the element's, and its @display its title
// or label. Any other attribute, or a positional argument, is reported.
func (r *reactive) attrs(n *reactiveNode, dst any, own ...string) {
	rv := reflect.ValueOf(dst).Elem()
	ms := membersOf(rv.Type())
	find := func(name string) (viewMember, bool) {
		i := slices.IndexFunc(ms, func(m viewMember) bool { return m.name == name })
		if i < 0 {
			return viewMember{}, false
		}
		return ms[i], true
	}
	for _, a := range n.Attrs {
		if slices.Contains(own, a.Name) {
			continue
		}
		m, ok := find(a.Name)
		if !ok {
			r.errorAt(a.At, "<%s> has no attribute %s", n.Kind, a.Name)
			continue
		}
		r.setAttr(rv.FieldByIndex(m.index), n, a)
	}
	if n.ID != "" {
		site := n.IDAt
		if site == nil {
			site = n.At
		}
		if m, ok := find("id"); ok {
			rv.FieldByIndex(m.index).SetString(n.ID)
			r.elementID(site, n.ID)
		} else {
			r.errorAt(site, "<%s> has no id", n.Kind)
		}
	}
	for _, a := range n.Notes {
		if a.Name != "display" {
			continue
		}
		for _, name := range []string{"title", "label"} {
			if m, ok := find(name); ok && !n.has(name) {
				a.Name = name
				r.setAttr(rv.FieldByIndex(m.index), n, a)
				break
			}
		}
	}
	for _, a := range n.Pos {
		r.errorAt(a.At, "<%s> takes its attributes by name", n.Kind)
	}
}

// setAttr reads one attribute into a member, by its Go type.
func (r *reactive) setAttr(f reflect.Value, n *reactiveNode, a reactiveAttr) {
	if a.Flag && f.Kind() != reflect.Bool {
		r.errorAt(a.At, "%s of <%s> has a value", a.Name, n.Kind)
		return
	}
	if a.Value == nil && !a.Flag {
		r.errorAt(a.At, "%s of <%s> is written as a value", a.Name, n.Kind)
		return
	}
	if f.Kind() == reflect.Uint64 {
		if vals := enumValues()[f.Type().Name()]; vals != nil {
			f.SetUint(r.enumOf(a, vals))
			return
		}
	}
	switch p := f.Addr().Interface().(type) {
	case *string:
		*p = r.text(a.Value, a.Name)
		if a.Name == "id" {
			r.elementID(a.At, *p)
		}
	case *bool:
		*p = a.Flag || r.boolean(a.Value, a.Name)
	case *uint64:
		*p = r.number(a.Value, a.Name)
	case *int64:
		*p = r.integer(a.Value, a.Name)
	case *[]string:
		*p = []string{}
		for _, y := range r.list(a.Value, a.Name) {
			*p = append(*p, r.text(y, a.Name))
		}
	case **viewsiface.Condition:
		*p = r.cond(a.Value)
	case *viewsiface.Literal:
		*p = r.literal(a.Value)
	case **viewsiface.Literal:
		l := r.literal(a.Value)
		*p = &l
	case *viewsiface.Source:
		if b, ok := r.eval(a.Value); ok {
			*p = b.src
		}
	case **viewsiface.Source:
		if b, ok := r.eval(a.Value); ok {
			src := b.src
			*p = &src
		}
	default:
		r.errorAt(a.At, "%s of <%s> isn't written as an attribute", a.Name, n.Kind)
	}
}

// enumOf reads an enum's value, written as its name, quoted or not.
func (r *reactive) enumOf(a reactiveAttr, vals []enumValue) uint64 {
	name, ok := resolve.StringValue(a.Value.Syntax())
	if pe, isPath := a.Value.(ast.PathExpr); !ok && isPath {
		name = last(resolve.PathSegs(pe.Path().N))
	}
	names := make([]string, len(vals))
	for i, x := range vals {
		if x.name == name {
			return x.sigil
		}
		names[i] = x.name
	}
	r.errorAt(a.At, "%s is one of %s", a.Name, strings.Join(names, ", "))
	return 0
}

// str is the text of the attribute name, "" where it is absent.
func (r *reactive) str(n *reactiveNode, name string) string {
	if e := n.attr(name); e != nil {
		return r.text(e, name)
	}
	return ""
}

// flag reports whether the attribute name is set: a flag, or true.
func (r *reactive) flag(n *reactiveNode, name string) bool {
	a := n.named(name)
	return a != nil && (a.Flag || a.Value != nil && r.boolean(a.Value, name))
}

// only reports the attributes of a node other than names, and its
// positional arguments past the first npos.
func (r *reactive) only(n *reactiveNode, npos int, names ...string) {
	for _, a := range n.Attrs {
		if slices.Contains(names, a.Name) {
			continue
		}
		if len(names) == 0 {
			r.errorAt(a.At, "<%s> has no attributes", n.Kind)
		} else {
			r.errorAt(a.At, "<%s> has no attribute %s: it has %s", n.Kind, a.Name, strings.Join(names, ", "))
		}
	}
	for i, a := range n.Pos {
		if i >= npos {
			r.errorAt(a.At, "<%s> takes its attributes by name", n.Kind)
		}
	}
}

// --- text ---

// parts compiles text nodes, joined as paragraphs: their Markdown, and
// where they have inserts the parts a renderer concatenates, the Markdown
// as text literals and each insert as the value it stands for, which is
// data. The text returned then stands for them where parts aren't read.
func (r *reactive) parts(ns ...*reactiveNode) (string, []viewsiface.Source) {
	var text strings.Builder
	var parts []viewsiface.Source
	inserts := false
	lit := func(s string) {
		text.WriteString(s)
		parts = append(parts, viewsiface.Source{Tag: viewsiface.SourceValue, Value: viewsiface.Literal{Tag: viewsiface.LiteralText, Text: s}})
	}
	for i, x := range ns {
		if i > 0 {
			lit("\n\n")
		}
		for _, p := range x.Text {
			if p.Insert == nil {
				lit(p.Markdown)
				continue
			}
			inserts = true
			text.WriteString("…")
			if b, ok := r.insert(*p.Insert); ok {
				parts = append(parts, b.src)
			}
		}
	}
	if !inserts {
		return text.String(), nil
	}
	return text.String(), parts
}

// textOf compiles the body of an element that holds text alone, as a
// label, reporting any element in it.
func (r *reactive) textOf(ns []*reactiveNode, in *reactiveNode) (string, []viewsiface.Source) {
	var texts []*reactiveNode
	for _, x := range ns {
		if x.Kind != "" {
			r.errorAt(x.At, "<%s> holds text, and <%s> is an element", in.Kind, x.Kind)
			continue
		}
		texts = append(texts, x)
	}
	return r.parts(texts...)
}

// label compiles a body of plain text, without inserts.
func (r *reactive) label(ns []*reactiveNode, in *reactiveNode) string {
	text, parts := r.textOf(ns, in)
	if parts != nil {
		r.errorAt(in.At, "the label of <%s> is text, without inserts", in.Kind)
	}
	return text
}

// insert is the value an insert stands for: $name.member, or ${expression}.
func (r *reactive) insert(in ast.Insert) (binding, bool) {
	if in.DollarBrace() != nil {
		e := in.Expr()
		if e == nil {
			r.errorAt(in.N, "${…} holds an expression")
			return binding{}, false
		}
		return r.eval(e)
	}
	if in.Args().N != nil || in.Flags().N != nil || in.Path().N == nil {
		r.errorAt(in.N, "an insert names a value, as $name.member, or computes one, as ${…}")
		return binding{}, false
	}
	return r.pathOf(in.Path().N, resolve.PathSegs(in.Path().N))
}

// --- data ---

// data compiles the value an element draws: a call it makes, of a method
// read automatically, or a value in scope, and its type.
func (r *reactive) data(e ast.Expr) (*viewsiface.Call, *viewsiface.Source, atHand) {
	if _, ok := e.(ast.CallExpr); ok {
		c, t := r.invoke(e, true)
		return c, nil, t
	}
	b, ok := r.eval(e)
	if !ok {
		return nil, nil, atHand{}
	}
	src := b.src
	return nil, &src, b.typ
}

// itemOf is the type of an entry of a list or a stream of type t, which a
// repeated body has at hand.
func (r *reactive) itemOf(site *syntax.Node, t atHand) atHand {
	if !t.known() {
		return t
	}
	p := plain(t.ref)
	if p.Kind != schema.RefList && p.Kind != schema.RefStream {
		r.errorAt(site, "this is a %s, and a repeated body takes a list", t.ref)
		return atHand{}
	}
	return at(*p.Elem)
}

// stateTarget is the value of state an attribute names, which an element
// sets, whole.
func (r *reactive) stateTarget(e ast.Expr, n *reactiveNode, attr string) (string, bool) {
	if e == nil {
		r.errorAt(n.At, "<%s> names the state it sets: %s={name}", n.Kind, attr)
		return "", false
	}
	b, ok := r.eval(e)
	if !ok {
		return "", false
	}
	if b.src.Tag != viewsiface.SourceState || len(b.src.State.Path) > 0 {
		r.errorf(e, "%s isn't a value of the view's state, which <%s> sets whole", strings.TrimSpace(e.Syntax().Text()), n.Kind)
		return "", false
	}
	return b.src.State.Name, true
}

// methodOf finds the method an attribute names: as text, "service.method",
// or as itself.
func (r *reactive) methodOf(e ast.Expr) *SparrowMethod {
	if s, ok := resolve.StringValue(e.Syntax()); ok {
		return r.methodNamed(e.Syntax(), strings.Split(s, "."))
	}
	return r.method(e)
}

// viewInput finds a view of the facet by its name: the type of its input,
// nil where it takes none, and whether there is one.
func (r *reactive) viewInput(name string) (*SparrowType, bool) {
	for _, s := range r.f.views {
		if viewName(s) != name {
			continue
		}
		var e ast.Expr
		if isReactive(s) {
			e = s.Args.Get(-1, "input")
		} else if mp, ok := s.Args.Get(1, "value").(ast.MapExpr); ok {
			for _, en := range mp.MapEntries() {
				if resolve.PathText(en.Path().N) == "input" {
					e = en.Expr()
				}
			}
		}
		if e == nil {
			return nil, true
		}
		return r.f.typeNamed(bind.Text(e)), true
	}
	return nil, false
}

// --- the core elements ---

// contents compiles a body.
func (r *reactive) contents(ns []*reactiveNode) []viewsiface.Element {
	out := []viewsiface.Element{}
	for _, n := range ns {
		out = append(out, r.compile(n)...)
	}
	return out
}

// inside names where an element that belongs to another stands.
var inside = map[string]string{
	"else": "<if>", "success": "<button> or <form>", "failure": "<button> or <form>",
	"set": "<success> or <failure>", "refresh": "<success>", "bind": "<form>", "option": "<input>",
}

// methodOptions reports an element that gives options of the view interface
// the core elements don't: fields, commands and paths relative to a method's
// schema, checked by the same projection as a view value
// (sparrow.views.reactive.detailed_elements). A container of these elements
// keeps its original variant and ids. A mixed body compiles each child in
// its own right so expressions keep their lexical bindings
// (sparrow.views.reactive.typed_bindings). A labelled button or open whose
// call or input computes a value is a core element.
func (r *reactive) methodOptions(n *reactiveNode) bool {
	switch n.Kind {
	case "text", "notice":
		return n.has("text")
	case "collection", "record", "content", "value", "metric":
		return n.has("call") || n.has("path") || n.has("from")
	case "input":
		return n.has("state")
	case "form":
		if n.has("load") || n.has("label") {
			return true
		}
		for _, x := range n.Body {
			if x.Kind == "step" || x.Kind == "initial" || x.Kind == "result" || (x.Kind == "input" && len(x.Body) > 0 && x.Body[0].Kind != "option") {
				return true
			}
		}
	case "button":
		return n.has("label") && !n.has("set") && !r.computes(n.attr("call")) && !r.computes(n.attr("undo"))
	case "open":
		return (n.has("type") || n.has("label") || n.has("present")) && !r.computes(n.attr("input"))
	case "embed":
		return len(n.Body) > 0 && n.Body[0].Kind == "fallback"
	case "media":
		return n.has("when")
	case "divider":
		return n.has("label")
	case "card", "menu", "grid", "split", "tabs", "stack", "section", "actions", "tab", "pane":
		if len(n.Body) == 0 || len(n.Notes) > 0 {
			return false
		}
		for _, x := range n.Body {
			if n.Kind == "card" && x.Kind == "open" && len(x.Body) == 0 {
				continue
			}
			if !r.methodOptions(x) {
				return false
			}
		}
		return true
	}
	return false
}

// computes reports a value, or an argument of a call, that a detailed element
// can't draw: an operation, a read or a derived value.
func (r *reactive) computes(e ast.Expr) bool {
	e = detailUnparen(e)
	if c, ok := e.(ast.CallExpr); ok {
		if c.Args().N == nil {
			return false
		}
		for _, a := range c.Args().Args() {
			switch a := a.(type) {
			case ast.PositionalArg:
				if r.computes(a.Expr()) {
					return true
				}
			case ast.NamedArg:
				if r.computes(a.Expr()) {
					return true
				}
			}
		}
		return false
	}
	if e == nil || detailLiteral(e) || detailNull(e) {
		return false
	}
	segs, ok := detailSegs(e)
	if !ok {
		return true
	}
	b, ok := r.vars[segs[0]]
	switch {
	case !ok:
		return false
	case b.src.Tag == viewsiface.SourceState:
		return b.src.State.Name != segs[0] || len(b.src.State.Path) > 0
	case b.src.Tag == viewsiface.SourceInput:
		return segs[0] != "input"
	}
	return b.src.Tag == viewsiface.SourceRead || b.src.Tag == viewsiface.SourceCompute
}

// compile compiles one node: the core elements here, and every other by
// enhance.
func (r *reactive) compile(n *reactiveNode) []viewsiface.Element {
	one := func(x any) []viewsiface.Element { return []viewsiface.Element{viewsiface.El(x)} }
	if r.methodOptions(n) {
		return []viewsiface.Element{r.detailed(n)}
	}
	switch n.Kind {
	case "":
		return one(r.textEl(n))
	case "value":
		return one(r.valueEl(n))
	case "input":
		return one(r.inputEl(n))
	case "button":
		return one(r.buttonEl(n))
	case "form":
		return one(r.formEl(n))
	case "open":
		return one(r.openEl(n))
	case "stack":
		return one(r.stackEl(n))
	case "for":
		return one(r.forEl(n))
	case "if":
		return r.ifEl(n)
	case "state", "read", "derived", "actions":
		r.errorAt(n.At, "<%s> stands at the top of the view, beside its content", n.Kind)
		return nil
	}
	if where, ok := inside[n.Kind]; ok {
		r.errorAt(n.At, "<%s> stands inside %s", n.Kind, where)
		return nil
	}
	return r.enhance(n)
}

// textEl compiles text: Markdown, with its inserts as parts.
func (r *reactive) textEl(n *reactiveNode) viewsiface.Text {
	text, parts := r.parts(n)
	return viewsiface.Text{Text: text, Parts: parts}
}

// valueEl compiles <value of={…}/>: a value shown.
func (r *reactive) valueEl(n *reactiveNode) viewsiface.Show {
	var out viewsiface.Show
	r.attrs(n, &out, "of")
	r.empty(n)
	e := n.attr("of")
	if e == nil {
		r.errorAt(n.At, "<value> names what it shows: <value of={…}/>")
		return out
	}
	out.Call, out.From, _ = r.data(e)
	return out
}

// empty reports a body where an element holds none.
func (r *reactive) empty(n *reactiveNode) {
	if len(n.Body) > 0 {
		r.errorAt(n.Body[0].At, "<%s> holds nothing", n.Kind)
	}
}

// stackEl compiles <stack>: elements in a row or a column.
func (r *reactive) stackEl(n *reactiveNode) viewsiface.Stack {
	var out viewsiface.Stack
	r.attrs(n, &out)
	out.Body = r.contents(n.Body)
	return out
}

// inputEl compiles <input bind={…}/>: an entry that sets a value of state.
func (r *reactive) inputEl(n *reactiveNode) viewsiface.Input {
	var out viewsiface.Input
	r.attrs(n, &out, "bind", "field", "state")
	if n.has("field") {
		r.errorAt(n.site("field"), "an <input> with a field stands in a <form>")
	}
	if n.has("state") {
		r.errorAt(n.site("state"), "an <input> names its state as bind={name}")
	}
	out.State, _ = r.stateTarget(n.attr("bind"), n, "bind")
	out.Choices = r.options(n)
	return out
}

// options compiles the <option value="…">label</option>s of an input.
func (r *reactive) options(n *reactiveNode) []viewsiface.Choice {
	var out []viewsiface.Choice
	for _, x := range n.Body {
		if x.Kind != "option" {
			r.errorAt(x.At, "<%s> holds <option>s", n.Kind)
			continue
		}
		var c viewsiface.Choice
		r.attrs(x, &c)
		if !x.has("value") {
			r.errorAt(x.At, "<option> has a value")
		}
		if c.Label == "" {
			c.Label = r.label(x.Body, x)
		}
		out = append(out, c)
	}
	return out
}

// buttonEl compiles <button>: a call, writes of state, or both, labelled
// by its text.
func (r *reactive) buttonEl(n *reactiveNode) viewsiface.Action {
	var out viewsiface.Action
	r.attrs(n, &out, "call", "set", "value", "undo")
	var res atHand
	called := false
	if e := n.attr("call"); e != nil {
		out.Call, res = r.invoke(e, false)
		called = true
	}
	if e := n.attr("undo"); e != nil {
		out.Undo, _ = r.invoke(e, false)
	}
	switch {
	case n.has("set"):
		write := func() { out.Write = append(out.Write, r.write(n, "set", "value")) }
		if called {
			r.within(n.At, "", binding{}, "a button's writes follow its call, and its result is at hand", write)
		} else {
			write()
		}
	case n.has("value"):
		r.errorAt(n.site("value"), "a <button> with a value names the state it sets: set={name}")
	}
	rest := r.commandBody(n, commandEffects{&out.Command, &out.Refresh, &out.Failure}, res, called)
	if label := r.label(rest, n); out.Label == "" {
		out.Label = label
	}
	return out
}

// formEl compiles <form method="…">: the entries a person fills in, the
// parts of the input the view sets, and what follows its call.
func (r *reactive) formEl(n *reactiveNode) viewsiface.Form {
	var out viewsiface.Form
	r.attrs(n, &out, "method")
	var me *SparrowMethod
	if e := n.attr("method"); e != nil {
		me = r.methodOf(e)
	} else {
		r.errorAt(n.At, "<form> names the method it calls: method=\"service.method\"")
	}
	var in atHand
	if me != nil {
		out.Call, in = &viewsiface.Call{Method: me.ID}, at(me.Input)
	}
	rest := r.commandBody(n, commandEffects{&out.Command, &out.Refresh, &out.Failure}, result(me), me != nil)
	var summary []*reactiveNode
	for _, x := range rest {
		switch x.Kind {
		case "input":
			out.Fields = append(out.Fields, r.formField(x, in))
		case "bind":
			r.only(x, 0, "field", "value")
			to, t := r.fieldPath(x, in)
			e := x.attr("value")
			if e == nil {
				r.errorAt(x.At, "<bind> sets its field to a value: <bind field=\"…\" value={…}/>")
				continue
			}
			b, ok := r.eval(e)
			switch {
			case !ok || out.Call == nil:
			case t.known() && b.typ.known() && !same(t.ref, b.typ.ref):
				r.errorf(e, "the field is a %s, and this is a %s", t.ref, b.typ.ref)
			default:
				out.Call.Set = append(out.Call.Set, viewsiface.Assign{To: to, From: b.src})
			}
		case "":
			summary = append(summary, x)
		default:
			r.errorAt(x.At, "<form> holds <input>, <bind>, <success>, <failure> and text")
		}
	}
	if len(summary) > 0 && out.Summary == "" {
		out.Summary = r.label(summary, n)
	}
	return out
}

// fieldPath is the part of a call's input a node's field names.
func (r *reactive) fieldPath(x *reactiveNode, in atHand) ([]uint64, atHand) {
	e := x.attr("field")
	if e == nil {
		r.errorAt(x.At, "<%s> in a <form> names its field: field=\"name\"", x.Kind)
		return []uint64{}, atHand{}
	}
	return r.names(e, in, "the call's input")
}

// formField compiles an <input field="…"> of a form.
func (r *reactive) formField(x *reactiveNode, in atHand) viewsiface.FormField {
	var out viewsiface.FormField
	r.attrs(x, &out, "field", "bind", "state", "path")
	if x.has("state") || x.has("path") {
		r.errorAt(x.At, "an <input> of a <form> names its field as field=\"name\", and its state as bind={name}")
	}
	var t atHand
	out.Path, t = r.fieldPath(x, in)
	if e := x.attr("bind"); e != nil {
		if name, ok := r.stateTarget(e, x, "bind"); ok {
			out.State = name
			r.holds(e, name, t, "the entry")
		}
	}
	out.Choices = r.options(x)
	return out
}

type commandEffects struct {
	*viewsiface.Command
	refresh *[]string
	failure *[]viewsiface.Write
}

// commandBody reads a command's <success> and <failure>, and returns the
// rest of its body (sparrow.views.reactive.dependencies).
func (r *reactive) commandBody(n *reactiveNode, cmd commandEffects, res atHand, called bool) []*reactiveNode {
	var rest []*reactiveNode
	for _, x := range n.Body {
		switch x.Kind {
		case "success":
			r.success(x, cmd, res, called)
		case "failure":
			r.failure(x, cmd)
		default:
			rest = append(rest, x)
		}
	}
	return rest
}

// success reads what a command does once its call succeeds: the writes it
// applies together, the reads it refreshes, the view it opens and how it
// shows the result, which it has at hand as the name `as` gives.
func (r *reactive) success(x *reactiveNode, cmd commandEffects, res atHand, called bool) {
	r.only(x, 0, "as")
	name := r.str(x, "as")
	if name != "" && !called {
		r.errorAt(x.site("as"), "<success as=…> names the result of a call, and this command makes none")
		name = ""
	}
	body := func() {
		for _, y := range x.Body {
			switch y.Kind {
			case "set":
				r.only(y, 0, "target", "value")
				cmd.Write = append(cmd.Write, r.write(y, "target", "value"))
			case "refresh":
				r.only(y, 0, "source")
				if s, ok := r.readName(y); ok {
					*cmd.refresh = append(*cmd.refresh, s)
				}
			case "open":
				if cmd.Then != nil {
					r.errorAt(y.At, "a command opens one view once it succeeds")
				}
				l := r.openEl(y)
				cmd.Then = &l
			case "value":
				if cmd.Result != nil {
					r.errorAt(y.At, "a command shows its result once")
				}
				cmd.Result = r.result(y)
			default:
				r.errorAt(y.At, "<success> holds <set>, <refresh>, <open> and <value>")
			}
		}
	}
	if called {
		r.within(x.site("as"), name, binding{src: itemSrc(), typ: res}, "after a call, its result is at hand", body)
	} else {
		body()
	}
}

// failure reads the writes a command applies only where its call fails.
func (r *reactive) failure(x *reactiveNode, cmd commandEffects) {
	r.only(x, 0)
	r.within(x.At, "", binding{}, "a failed command has no item at hand", func() {
		for _, y := range x.Body {
			if y.Kind != "set" {
				r.errorAt(y.At, "<failure> holds <set>")
				continue
			}
			r.only(y, 0, "target", "value")
			*cmd.failure = append(*cmd.failure, r.write(y, "target", "value"))
		}
	})
}

// write compiles a write of a value of state, from the attributes target
// and value: unset where it has no value, or its value is null.
func (r *reactive) write(n *reactiveNode, target, value string) viewsiface.Write {
	name, ok := r.stateTarget(n.attr(target), n, target)
	w := viewsiface.Write{State: name}
	if e := n.attr(value); e != nil {
		if b, good := r.eval(e); good && !isNull(b.src) {
			src := b.src
			w.From = &src
			if ok {
				r.holds(e, name, b.typ, "the value written")
			}
		}
	}
	return w
}

// readName is the read a <refresh source={…}/> names.
func (r *reactive) readName(y *reactiveNode) (string, bool) {
	e := y.attr("source")
	if e == nil {
		r.errorAt(y.At, "<refresh> names the read it refreshes: <refresh source={name}/>")
		return "", false
	}
	b, ok := r.eval(e)
	if !ok {
		return "", false
	}
	if b.src.Tag != viewsiface.SourceRead || len(b.src.Read.Path) > 0 {
		r.errorf(e, "<refresh> names a read of the view, whole")
		return "", false
	}
	return b.src.Read.Name, true
}

// result compiles the <value of={…}/> of a success: the part of the result
// shown.
func (r *reactive) result(y *reactiveNode) *viewsiface.Display {
	r.only(y, 0, "of")
	e := y.attr("of")
	if e == nil {
		r.errorAt(y.At, "<value> names what it shows: <value of={…}/>")
		return nil
	}
	b, ok := r.eval(e)
	if !ok {
		return nil
	}
	if b.src.Tag != viewsiface.SourceItem {
		r.errorf(e, "a <value> in <success> shows a part of the result")
		return nil
	}
	d := &viewsiface.Display{}
	if len(b.src.Item) > 0 {
		d.Path = b.src.Item
	}
	return d
}

// openEl compiles <open>: a way to a view of the facet, by its name, with
// its input, or to another facet's view or a URL, labelled by its text.
func (r *reactive) openEl(n *reactiveNode) viewsiface.ViewLink {
	var out viewsiface.ViewLink
	r.attrs(n, &out, "view", "input", "facet", "url")
	other := n.has("facet")
	if e := n.attr("facet"); e != nil {
		if b, ok := r.eval(e); ok {
			src := b.src
			out.Facet = &src
			switch {
			case src.Tag == viewsiface.SourceValue && (src.Value.Tag != viewsiface.LiteralText || !names.IsNodeID(src.Value.Text)):
				r.errorf(e, "that isn't a facet's name as its node publishes it")
			case src.Tag != viewsiface.SourceValue && b.typ.known() && !same(b.typ.ref, builtinRef(schema.TypeString)):
				r.errorf(e, "a link's facet is a String: the facet's name")
			}
		}
	}
	if e := n.attr("url"); e != nil {
		if b, ok := r.eval(e); ok {
			src := b.src
			out.URL = &src
		}
	}
	var target *SparrowType
	found := false
	if e := n.attr("view"); e != nil {
		out.View = r.text(e, "view")
	}
	if !other && !n.has("url") {
		target, found = r.viewInput(out.View)
		switch {
		case !viewsiface.ValidName(out.View):
			r.errorAt(n.site("view"), "%s isn't a view name", strconv.Quote(out.View))
		case !found && out.View == "":
			r.errorAt(n.At, "%s has no main view: <open> names the view it opens, view=\"name\"", r.f.Name)
		case !found:
			r.errorAt(n.site("view"), "%s has no view %s", r.f.Name, strconv.Quote(out.View))
		}
	}
	if e := n.attr("input"); e != nil {
		if b, ok := r.eval(e); ok {
			in := &viewsiface.ViewInput{Set: []viewsiface.Assign{{To: []uint64{}, From: b.src}}}
			switch {
			case other:
				if !builtin(b.src, b.typ) {
					r.errorf(e, "a link to another facet's view sets its whole input from one value of a built-in type, as a key")
				}
			case target != nil:
				in.Type = target.ID
				if want := (SparrowRef{Kind: schema.RefNamed, Type: target}); b.typ.known() && !same(b.typ.ref, want) {
					r.errorf(e, "the view %s takes a %s, and this is a %s", strconv.Quote(out.View), want, b.typ.ref)
				}
			case found:
				r.errorf(e, "the view %s takes no input", strconv.Quote(out.View))
			}
			out.Input = in
		}
	} else if target != nil {
		r.errorAt(n.At, "the view %s takes a %s: give it with input={…}", strconv.Quote(out.View), target.Name)
	}
	text, parts := r.textOf(n.Body, n)
	if out.Label == "" {
		out.Label = text
	}
	out.Parts = parts
	return out
}

// forEl compiles <for each={…} as="name" key="…">: its body for each entry
// of a list, kept by its key, with the entry at hand as name
// (sparrow.views.reactive.identity).
func (r *reactive) forEl(n *reactiveNode) viewsiface.Show {
	var out viewsiface.Show
	r.attrs(n, &out, "each", "as", "key")
	e := n.attr("each")
	if e == nil {
		r.errorAt(n.At, "<for> names the list it repeats its body for: <for each={…} as=\"name\">")
		return out
	}
	var typ atHand
	out.Call, out.From, typ = r.data(e)
	entry := r.itemOf(e.Syntax(), typ)
	d := &viewsiface.Display{Template: true}
	if k := n.attr("key"); k != nil {
		d.Key, _ = r.names(k, entry, "each entry")
	}
	r.within(n.site("as"), r.str(n, "as"), binding{src: itemSrc(), typ: entry}, "inside <for>, its entry is at hand", func() {
		d.Each = r.contents(n.Body)
	})
	out.Display = d
	return out
}

// ifEl compiles <if test={…}>…<else>…</else></if>: its body while the test
// holds, and its <else> while it doesn't.
func (r *reactive) ifEl(n *reactiveNode) []viewsiface.Element {
	r.only(n, 0, "test")
	e := n.attr("test")
	if e == nil {
		r.errorAt(n.At, "<if> names its test: <if test={…}>")
		return nil
	}
	c := r.cond(e)
	var then []*reactiveNode
	var els *reactiveNode
	for _, x := range n.Body {
		if x.Kind != "else" {
			then = append(then, x)
			continue
		}
		r.only(x, 0)
		if els != nil {
			r.errorAt(x.At, "<if> has one <else>")
		}
		els = x
	}
	out := r.when(r.contents(then), c)
	if els != nil && c != nil {
		out = append(out, r.when(r.contents(els.Body), not(*c))...)
	}
	return out
}

// text also resolves a literal parameter of a custom element in a static
// string slot. Dynamic text belongs in the body as an insert.
func (r *reactive) text(e ast.Expr, what string) string {
	if p, ok := e.(ast.PathExpr); ok && len(r.expanding) > 0 {
		if b, found := r.vars[resolve.PathText(p.Path().N)]; found && b.src.Tag == viewsiface.SourceValue && b.src.Value.Tag == viewsiface.LiteralText {
			return b.src.Value.Text
		}
	}
	return r.viewCompiler.text(e, what)
}
