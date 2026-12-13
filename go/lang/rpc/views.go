package rpc

// The views a facet authors (sparrow.language.apis.sparrow.descriptions.authored_views):
// the `view(name, value)` statements of std/sparrow, written in its
// `sparrow.views` annotation as viewsiface reads them, and `views_from(name)`,
// written as the annotation's text. A view's value is a map that follows the
// View type of sparrow.views, in which a method is written as its call, a
// type as itself and a path as the members it follows; each is compiled to the
// id or tag the facet gives it, and the one that names what the facet lacks is
// reported at its place. viewfill.go reads the members that need no type, and
// navigation.go the places that share this compiler.

import (
	"encoding/hex"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// maxViews is the most the annotation takes in its encoding
// (sparrow.views.serving.annotation.authored_annotation).
const maxViews = 64 << 10

// viewStmt reads a facet's view(…) and views_from(…) statement, reporting a
// facet that has both, or the same one twice
// (sparrow.language.apis.sparrow.descriptions.views_or_provider).
func (m *Model) viewStmt(f *SparrowFacet, s *bind.Stmt) {
	has := func(what string) {
		m.errorf(s.Site(), "sparrow", "%s has %s already: a facet has its own views, each named once, or one facet that provides them", f.Name, what)
	}
	name := viewName(s)
	switch {
	case s.Kind == "views_from" && f.viewsFrom != nil:
		has("views_from(" + strconv.Quote(f.viewsFrom.Args.String(0, "name")) + ")")
	case s.Kind == "views_from" && len(f.views) > 0:
		has("view(" + strconv.Quote(viewName(f.views[0])) + ", …)")
	case s.Kind == "views_from":
		if !names.IsFacetName(name) {
			m.errorf(s.Site(), "sparrow", "%s isn't a facet name: views_from(…) names the facet of the same node that provides the views", name)
			return
		}
		f.viewsFrom = s
	case f.viewsFrom != nil:
		has("views_from(" + strconv.Quote(f.viewsFrom.Args.String(0, "name")) + ")")
	case isReactive(s) && s.Node.Name == "" && viewNameArg(s) == nil:
		m.errorf(s.Site(), "sparrow", "a view written in place gives its name: view(name = \"…\"), or declare it as name: view(…)")
	case !viewsiface.ValidName(name):
		m.errorf(s.Site(), "sparrow", "%s isn't a view name: it's empty for the main view, or in the grammar of facet names", strconv.Quote(name))
	default:
		for _, x := range f.views {
			if viewName(x) == name {
				has("a view named " + strconv.Quote(name))
				return
			}
		}
		f.views = append(f.views, s)
	}
}

// viewsAnnotation is the annotation that carries the facet's views, with its
// key, or nil: its `sparrow.views`, or with view_assets its `sparrow.assets`,
// which names the manifest of the views written as assets.
func (m *Model) viewsAnnotation(f *SparrowFacet) (string, cbor.Raw) {
	if f.viewAssets && len(f.views) == 0 {
		m.errorf(f.node.Decl, "sparrow", "%s sets view_assets, but authors no view(…) to write as an asset", f.Name)
		return "", nil
	}
	if f.viewsFrom != nil {
		raw, _ := cbor.Encode(f.viewsFrom.Args.String(0, "name"))
		return viewsiface.Annotation, raw
	}
	authored := map[string]*viewsiface.View{}
	for _, s := range f.views {
		v := m.newCompiler(f, s.Args)
		var view *viewsiface.View
		if isReactive(s) {
			view = v.reactiveView(s)
		} else {
			view = v.view(s.Args.Get(1, "value"))
		}
		if view != nil && !v.failed {
			authored[viewName(s)] = view
		}
	}
	if len(authored) == 0 {
		return "", nil
	}
	if f.viewAssets {
		return m.viewAssetsAnnotation(f, authored)
	}
	raw, err := viewsiface.AuthoredAnnotation(authored)
	switch {
	case err != nil:
		m.errorf(f.views[0].Site(), "sparrow", "the views of %s can't be encoded: %v", f.Name, err)
	case len(raw) > maxViews:
		m.errorf(f.views[0].Site(), "sparrow", "the views of %s take %d bytes, over the 64 KiB an annotation may hold", f.Name, len(raw))
	default:
		return viewsiface.Annotation, raw
	}
	return "", nil
}

// viewAssetsAnnotation writes a facet's views as assets
// (sparrow.language.apis.sparrow.descriptions.view_assets): each view's bytes,
// and the manifest that lists them in ascending order of name, are the
// facet's Assets, and the manifest's hash is the value of its
// `sparrow.assets`.
func (m *Model) viewAssetsAnnotation(f *SparrowFacet, authored map[string]*viewsiface.View) (string, cbor.Raw) {
	var man assets.Manifest
	var files []File
	for _, name := range slices.Sorted(maps.Keys(authored)) {
		raw, err := viewsiface.Encode(authored[name])
		switch {
		case err != nil:
			m.errorf(f.views[0].Site(), "sparrow", "the view %q of %s can't be encoded: %v", name, f.Name, err)
			return "", nil
		case len(raw) > viewsiface.MaxAsset:
			m.errorf(f.views[0].Site(), "sparrow", "the view %q of %s takes %d bytes, over the 1 MiB a view asset may take", name, f.Name, len(raw))
			return "", nil
		}
		man.Assets = append(man.Assets, viewsiface.AssetEntry(name, raw))
		files = append(files, assetFile(raw))
	}
	manifest := assets.Encode(&man)
	f.Assets = append(files, assetFile(manifest))
	return assets.Annotation, cbor.AppendBytes(nil, assets.Hash(manifest))
}

// assetFile is an asset as `sparrow generate sparrow` writes it: named by its
// hash in hex.
func assetFile(b []byte) File {
	return File{Path: "assets/" + hex.EncodeToString(assets.Hash(b)), Content: b}
}

// viewCompiler compiles the value of one view(…) or nav(…) statement.
type viewCompiler struct {
	m      *Model
	f      *SparrowFacet
	args   bind.Args
	input  atHand               // the view's input
	state  map[string]viewState // the values of state it declares
	ids    map[string]bool      // the ids its elements have given themselves
	failed bool
}

func (m *Model) newCompiler(f *SparrowFacet, args bind.Args) *viewCompiler {
	return &viewCompiler{m: m, f: f, args: args, state: map[string]viewState{}, ids: map[string]bool{}}
}

// atHand is the type of a value a path starts from: the item at hand, the
// view's input or a call's input. Its zero value is none; an unknown one is a
// value there is, of a type the facet doesn't hold, which only the whole of it
// can be used as.
type atHand struct {
	ref     SparrowRef
	set     bool
	unknown bool
}

func at(r SparrowRef) atHand { return atHand{ref: r, set: true} }

// otherType is the thing at hand of a place that stands under a kind of
// another facet's thing: its key, of a type this facet can't see.
var otherType = atHand{set: true, unknown: true}

// known reports whether the type of the value is known.
func (a atHand) known() bool { return a.set && !a.unknown }

// A viewState is a value of a view's state: the type of its values, one or a
// list of them.
type viewState struct {
	ref  SparrowRef
	many bool
}

func (s viewState) typ() SparrowRef {
	if s.many {
		return wrapRef(schema.RefList, s.ref)
	}
	return s.ref
}

func (v *viewCompiler) errorf(e ast.Expr, format string, args ...any) {
	v.failed = true
	v.m.errorf(v.args.SiteOf(e), "sparrow", format, args...)
}

// errorAt reports what is wrong at a node of the view's syntax, the
// statement's own place where it is nil.
func (v *viewCompiler) errorAt(n *syntax.Node, format string, args ...any) {
	v.failed = true
	site := v.args.Site
	if n != nil {
		site = resolve.Site{File: site.File, N: n, Scope: site.Scope}
	}
	v.m.errorf(site, "sparrow", format, args...)
}

func (v *viewCompiler) list(e ast.Expr, what string) []ast.Expr {
	a, ok := e.(ast.ArrayExpr)
	if !ok {
		v.errorf(e, "%s is written as a list", what)
		return nil
	}
	return a.Exprs()
}

func (v *viewCompiler) text(e ast.Expr, what string) string {
	s, ok := resolve.StringValue(e.Syntax())
	if !ok {
		v.errorf(e, "%s is written as text", what)
	}
	return s
}

// idGrammar is the grammar of an element id (sparrow.views.model.element_id),
// and stateGrammar that of the name of a value of a view's state
// (sparrow.views.state.declaring.state_names).
var (
	idGrammar    = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)
	stateGrammar = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

// elementID takes an element's id, reporting one that breaks the grammar or
// that another element of the view has (sparrow.views.model.ids.unique_ids).
func (v *viewCompiler) elementID(site *syntax.Node, id string) {
	switch {
	case !idGrammar.MatchString(id):
		v.errorAt(site, "%s isn't an element id: it has 1 to 64 of the characters A-Z, a-z, 0-9, _, . and -", strconv.Quote(id))
	case v.ids[id]:
		v.errorAt(site, "two elements of the view have the id %s", strconv.Quote(id))
	default:
		v.ids[id] = true
	}
}

// view compiles a View: its input and its state first, which what follows
// refers to.
func (v *viewCompiler) view(e ast.Expr) *viewsiface.View {
	var out viewsiface.View
	mm := v.fill(e, &out, scope{}, "input", "state", "actions", "body")
	if mm == nil {
		return nil
	}
	if x := mm["input"]; x != nil {
		if t := v.typeNamed(x); t != nil {
			out.Input, v.input = t.ID, at(SparrowRef{Kind: schema.RefNamed, Type: t})
		}
	}
	if x := mm["state"]; x != nil {
		out.State = v.states(x)
	}
	if x := mm["actions"]; x != nil {
		out.Actions = v.elements(x, atHand{})
	}
	if x := mm["body"]; x != nil {
		out.Body = v.elements(x, atHand{})
	}
	return &out
}

// builtinTypes are the built-in types a view's state may hold, by the names
// the language gives them.
var builtinTypes = map[string]uint64{
	"String": schema.TypeString, "Prose": schema.TypeString, "Decimal": schema.TypeString, "Bool": schema.TypeBool, "Bytes": schema.TypeBytes,
	"Int": schema.TypeInt, "i8": schema.TypeInt, "i16": schema.TypeInt, "i32": schema.TypeInt, "i64": schema.TypeInt, "Duration": schema.TypeInt,
	"u8": schema.TypeUint, "u16": schema.TypeUint, "u32": schema.TypeUint, "u64": schema.TypeUint,
	"Float": schema.TypeFloat64, "f64": schema.TypeFloat64, "f32": schema.TypeFloat32, "Timestamp": schema.TypeTimestamp, "Uuid": schema.TypeUUID,
}

// states declares the values of a view's state, each once, and then reads
// their initial values, which are literals or parts of the view's input
// (sparrow.views.state.declaring).
func (v *viewCompiler) states(e ast.Expr) []viewsiface.State {
	out := []viewsiface.State{}
	var initial []ast.Expr
	for _, x := range v.list(e, "the state") {
		var st viewsiface.State
		mm := v.fill(x, &st, scope{}, "type", "initial")
		var ref SparrowRef
		if t := mm["type"]; t != nil {
			st.Type, ref = v.stateType(t)
		}
		_, twice := v.state[st.Name]
		switch n := mm["name"]; {
		case n == nil:
		case !stateGrammar.MatchString(st.Name):
			v.errorf(n, "%s isn't the name of a value of state: it starts with a letter a-z, then has a-z, 0-9 and _", strconv.Quote(st.Name))
		case twice:
			v.errorf(n, "the view declares the state %s twice", st.Name)
		default:
			v.state[st.Name] = viewState{ref, st.Many}
		}
		initial = append(initial, mm["initial"])
		out = append(out, st)
	}
	for i, x := range initial {
		if x == nil {
			continue
		}
		src, t := v.source(x, atHand{})
		if src.Tag == viewsiface.SourceItem || src.Tag == viewsiface.SourceState {
			v.errorf(x, "the initial value of a state is a literal or a part of the view's input")
		}
		v.holds(x, out[i].Name, t, "its initial value")
		out[i].Initial = &src
	}
	return out
}

// stateType reads the type of a value of state: a type of the facet, or a
// built-in type, by its name.
func (v *viewCompiler) stateType(e ast.Expr) (uint64, SparrowRef) {
	if pe, ok := e.(ast.PathExpr); ok {
		name := resolve.PathText(pe.Path().N)
		if t := v.f.typeNamed(name); t != nil {
			return t.ID, SparrowRef{Kind: schema.RefNamed, Type: t}
		}
		if id, ok := builtinTypes[name]; ok {
			return id, builtinRef(id)
		}
		v.errorf(e, "%s has no type %s, and it is no built-in type", v.f.Name, name)
		return 0, SparrowRef{}
	}
	v.errorf(e, "a type is written as itself")
	return 0, SparrowRef{}
}

// declared finds the value of state a name names, reporting one the view
// doesn't declare.
func (v *viewCompiler) declared(e ast.Expr, name string) (viewState, bool) {
	st, ok := v.state[name]
	if !ok {
		v.errorf(e, "the view declares no state %s: declare it in state, as {name = %s, type = …}", name, strconv.Quote(name))
	}
	return st, ok
}

// holds checks that a value of the type want, which an element writes into the
// state name, is of the state's type, a list of it where it holds several
// (sparrow.views.state.writing.write_types). A state that isn't declared is
// reported already.
func (v *viewCompiler) holds(e ast.Expr, name string, want atHand, what string) {
	if st, ok := v.state[name]; ok && want.known() && !same(st.typ(), want.ref) {
		v.errorf(e, "%s is a %s, and the state %s holds %s", what, want.ref, name, st.typ())
	}
}

// same reports whether two types are one, after optionals and aliases.
func same(a, b SparrowRef) bool {
	a, b = plain(a), plain(b)
	if a.Kind != b.Kind || a.Type != b.Type || a.Builtin != b.Builtin {
		return false
	}
	return a.Elem == nil || same(*a.Elem, *b.Elem)
}

// variant reads a union, written as a map with its variant's name as its one
// key, and returns the variant and its value.
func (v *viewCompiler) variant(e ast.Expr, t reflect.Type) (viewMember, ast.Expr) {
	mm := v.members(e, reflect.New(t).Interface())
	if len(mm) != 1 {
		if mm != nil {
			v.errorf(e, "%s is one of %s", words(t), memberNames(membersOf(t)))
		}
		return viewMember{}, nil
	}
	for _, m := range membersOf(t) {
		if x := mm[m.name]; x != nil {
			return m, x
		}
	}
	return viewMember{}, nil
}

func (v *viewCompiler) elements(e ast.Expr, item atHand) []viewsiface.Element {
	out := []viewsiface.Element{}
	for _, x := range v.list(e, "a list of elements") {
		out = append(out, v.element(x, item))
	}
	return out
}

// element compiles an Element: one variant, written as a map with its name as
// the one key. A text is also written as the text alone.
func (v *viewCompiler) element(e ast.Expr, item atHand) viewsiface.Element {
	t := reflect.TypeFor[viewsiface.Element]()
	m, x := v.variant(e, t)
	switch m.name {
	case "":
		return viewsiface.Element{}
	case "text":
		if _, ok := x.(ast.MapExpr); !ok {
			return viewsiface.El(viewsiface.Text{Text: v.text(x, "text")})
		}
	case "show":
		return viewsiface.El(v.show(x, item))
	case "form":
		return viewsiface.El(v.form(x, item))
	case "action":
		return viewsiface.El(v.action(x, item))
	case "link":
		return viewsiface.El(v.link(x, item))
	case "collection":
		c, _ := v.collection(x, item)
		return viewsiface.El(c)
	case "record":
		return viewsiface.El(v.record(x, item))
	case "content":
		return viewsiface.El(v.content(x, item))
	case "metric":
		return viewsiface.El(v.metric(x, item))
	}
	p := reflect.New(t.FieldByIndex(m.index).Type)
	v.fill(x, p.Interface(), scope{item: item})
	switch y := p.Interface().(type) {
	case *viewsiface.Tabs:
		v.holds(x, y.State, at(builtinRef(schema.TypeString)), "the id of the section shown by tabs")
	case *viewsiface.Stack:
		v.enhanced(x, y)
	}
	return viewsiface.El(p.Elem().Interface())
}

// enhanced checks a stack's enhancements: each with a body and the names of
// variants it requires, and the stack's body a portable baseline of core
// elements (sparrow.views.model.enhancements.baseline_given).
func (v *viewCompiler) enhanced(e ast.Expr, s *viewsiface.Stack) {
	if len(s.Enhancements) == 0 {
		return
	}
	if !viewsiface.Portable(s) {
		v.errorf(e, "a stack with enhancements has a body to draw where a renderer supports none of them, of text, show, input, action, form, link and stack only, however deep")
	}
	for _, en := range s.Enhancements {
		if len(en.Body) == 0 {
			v.errorf(e, "an enhancement of a stack has a body")
		}
		for _, r := range en.Requires {
			if !viewsiface.Capability(r) {
				v.errorf(e, "an enhancement requires %s, which is no element", strconv.Quote(r))
			}
		}
	}
}

// condition compiles a Condition: whether the source holds a value, how a
// value compares with a literal, or not, all or any of other conditions.
func (v *viewCompiler) condition(e ast.Expr, item atHand) *viewsiface.Condition {
	m, x := v.variant(e, reflect.TypeFor[viewsiface.Condition]())
	out := &viewsiface.Condition{Tag: m.tag}
	switch m.name {
	case "holds":
		out.Holds, _ = v.source(x, item)
	case "compare":
		out.Compare = fillOf[viewsiface.Comparison](v, x, scope{item: item})
	case "not":
		out.Not = v.condition(x, item)
	case "all", "any":
		cs := []viewsiface.Condition{}
		for _, y := range v.list(x, m.name) {
			cs = append(cs, *v.condition(y, item))
		}
		if m.name == "all" {
			out.All = cs
		} else {
			out.Any = cs
		}
	}
	return out
}

// source compiles a Source: a part of the item at hand, of the view's input or
// of a value of its state, or a literal, which stands for itself where it is
// written alone. It returns the type of the value it reaches, none for a
// literal.
func (v *viewCompiler) source(e ast.Expr, item atHand) (viewsiface.Source, atHand) {
	if _, ok := e.(ast.MapExpr); !ok {
		return viewsiface.Source{Tag: viewsiface.SourceValue, Value: v.literal(e)}, atHand{}
	}
	m, x := v.variant(e, reflect.TypeFor[viewsiface.Source]())
	out := viewsiface.Source{Tag: m.tag}
	var end atHand
	switch m.name {
	case "item":
		if out.Item = []uint64{}; !item.set {
			v.errorf(x, "there is no item at hand: this place draws no thing")
		} else {
			out.Item, end = v.path(x, item, "the item at hand")
		}
	case "input":
		if out.Input = []uint64{}; !v.input.set {
			v.errorf(x, "the view has no input: give it one with input = Type")
		} else {
			out.Input, end = v.path(x, v.input, "the view's input")
		}
	case "value":
		out.Value = v.literal(x)
	case "read", "compute":
		v.errorf(x, "%s requires a markup declaration in a named view", m.name)
	case "state":
		out.State, end = v.stateRef(x)
	}
	return out, end
}

// stateRef compiles the part of a value of the view's state a source reaches,
// by its path from the state's type.
func (v *viewCompiler) stateRef(e ast.Expr) (viewsiface.StateRef, atHand) {
	var out viewsiface.StateRef
	mm := v.members(e, &out)
	var end atHand
	if n := mm["name"]; n != nil {
		out.Name = v.text(n, "name")
		if st, ok := v.declared(n, out.Name); ok {
			end = at(st.typ())
		}
	}
	if x := mm["path"]; x != nil {
		out.Path, end = v.path(x, end, "the state "+out.Name)
	}
	return out, end
}

// show compiles a Show: a call whose result is shown, a source, or the item at
// hand.
func (v *viewCompiler) show(e ast.Expr, item atHand) viewsiface.Show {
	var out viewsiface.Show
	mm := v.members(e, &out)
	v.apply(&out, mm, scope{item: item}, "call", "from", "display")
	shown := item
	switch {
	case mm["call"] != nil:
		c, me := v.call(mm["call"], item)
		out.Call, shown = &c, result(me)
	case mm["from"] != nil:
		var src viewsiface.Source
		src, shown = v.source(mm["from"], item)
		out.From = &src
	case mm != nil && !item.set:
		v.errorf(e, "a show with no call or source shows the item at hand, and this place has none")
	}
	if x := mm["display"]; x != nil {
		out.Display = v.display(x, shown)
	}
	return out
}

// display compiles a Display of a value of type shown. Over a stream, its
// path, key and remove start at each item
// (sparrow.views.rendering.watched.keyed_path).
func (v *viewCompiler) display(e ast.Expr, shown atHand) *viewsiface.Display {
	var out viewsiface.Display
	mm := v.members(e, &out)
	shown, stream := items(shown)
	whole := shown
	if x := mm["path"]; x != nil {
		out.Path, shown = v.path(x, shown, "the value shown")
	}
	item := shown
	if shown.set {
		item = at(elemOf(shown.ref))
	}
	v.apply(&out, mm, scope{from: item}, "path", "each", "key", "remove")
	if x := mm["each"]; x != nil {
		out.Each = v.elements(x, item)
	}
	v.keys(e, mm, &out, whole, stream)
	return &out
}

// keys compiles the key and the remove of a display of a stream whose items
// are of type whole, and checks that they reach values of the same type
// (sparrow.views.rendering.watched.key_types).
func (v *viewCompiler) keys(e ast.Expr, mm map[string]ast.Expr, out *viewsiface.Display, whole atHand, stream bool) {
	var key, remove atHand
	if mm["key"] != nil {
		out.Key, key = v.path(mm["key"], whole, "each item")
	}
	if mm["remove"] != nil {
		out.Remove, remove = v.path(mm["remove"], whole, "each item")
	}
	switch {
	case (mm["key"] != nil || mm["remove"] != nil) && !stream:
		v.errorf(e, "key and remove are for the items of a stream, and this display shows another value")
	case mm["remove"] != nil && mm["key"] == nil:
		v.errorf(mm["remove"], "a display with a remove has a key: remove names the entry to drop by its key")
	case key.known() && remove.known() && plain(key.ref).String() != plain(remove.ref).String():
		v.errorf(mm["remove"], "remove reaches a %s, and key a %s: both are the key of an entry", plain(remove.ref), plain(key.ref))
	}
}

// items is the item of a stream, which its elements' paths start at, and
// whether it was one; any other value is its own.
func items(a atHand) (atHand, bool) {
	if a.known() && a.ref.Kind == schema.RefStream {
		return at(*a.ref.Elem), true
	}
	return a, false
}

// action compiles an Action: a button that makes a call, or only writes the
// view's state.
func (v *viewCompiler) action(e ast.Expr, item atHand) viewsiface.Action {
	var out viewsiface.Action
	mm := v.members(e, &out)
	v.apply(&out, mm, scope{item: item}, "call", "result", "then", "write", "undo")
	v.command(mm, &out.Command, item)
	if x := mm["undo"]; x != nil {
		c, _ := v.call(x, item)
		out.Undo = &c
	}
	return out
}

// form compiles a Form: a call whose input a person fills in, the entries of
// its fields, and what an edit starts from.
func (v *viewCompiler) form(e ast.Expr, item atHand) viewsiface.Form {
	var out viewsiface.Form
	mm := v.members(e, &out)
	if mm != nil && mm["call"] == nil {
		v.errorf(e, "a form has a call")
	}
	me, _ := v.command(mm, &out.Command, item)
	var input atHand
	if me != nil {
		input = at(me.Input)
	}
	loaded := item
	if x := mm["load"]; x != nil {
		c, lm := v.call(x, item)
		out.Load, loaded = &c, result(lm)
	}
	if x := mm["initial"]; x != nil {
		out.Initial, _ = v.set(x, input, loaded)
	}
	v.apply(&out, mm, scope{item: item, from: input}, "call", "result", "then", "write", "load", "initial")
	return out
}

// command compiles what an action and a form have of a command: its call,
// whose result is the item at hand of what follows it, or the item at hand
// where it has no call. It returns the call's method and what follows it have
// at hand.
func (v *viewCompiler) command(mm map[string]ast.Expr, out *viewsiface.Command, item atHand) (*SparrowMethod, atHand) {
	var me *SparrowMethod
	res := item
	if x := mm["call"]; x != nil {
		var c viewsiface.Call
		c, me = v.call(x, item)
		out.Call, res = &c, result(me)
	}
	if x := mm["result"]; x != nil {
		out.Result = v.display(x, res)
	}
	if x := mm["then"]; x != nil {
		l := v.link(x, res)
		out.Then = &l
	}
	if x := mm["write"]; x != nil {
		out.Write = []viewsiface.Write{}
		for _, y := range v.list(x, "write") {
			var w viewsiface.Write
			wm := v.fill(y, &w, scope{item: res}, "from")
			if f := wm["from"]; f != nil {
				src, t := v.source(f, res)
				w.From = &src
				v.holds(f, w.State, t, "the value written")
			}
			out.Write = append(out.Write, w)
		}
	}
	return me, res
}

// field compiles an entry of a form or a filter of a collection, a part of the
// call's input, and checks the state it writes holds values of its type
// (sparrow.views.state.writing.write_types).
func (v *viewCompiler) field(e ast.Expr, s scope) viewsiface.FormField {
	var out viewsiface.FormField
	mm := v.members(e, &out)
	v.apply(&out, mm, s, "path", "parameters")
	var t atHand
	if x := mm["path"]; x != nil {
		out.Path, t = v.path(x, s.from, "the input")
	}
	if x := mm["parameters"]; x != nil {
		if r := plain(t.ref); t.known() && (r.Kind != schema.RefMap || !same(plain(*r.Key), builtinRef(schema.TypeString))) {
			v.errorf(x, "parameters needs a map keyed by strings")
		}
		p := &viewsiface.Parameters{}
		pm := v.fill(x, p, s, "facet", "input")
		if y := pm["facet"]; y != nil {
			path, f := v.path(y, s.from, "the input")
			if r := plain(f.ref); f.known() && !same(r, builtinRef(schema.TypeString)) && !(p.Variants != "" && r.Type != nil && r.Type.Kind == schema.KindEnum) {
				v.errorf(y, "the facet path of parameters must reach a string")
			}
			p.Facet = path
		}
		if y := pm["input"]; y != nil {
			p.Input = []uint64{}
			for _, tag := range v.list(y, "a list of field tags") {
				p.Input = append(p.Input, v.number(tag, "field tag"))
			}
		}
		out.Parameters = p
	}
	if x := mm["state"]; x != nil {
		v.holds(x, out.State, t, "the entry")
	}
	return out
}

// link compiles a ViewLink: to a view of the facet, or, with a facet, of
// another, whose input is set whole from one value of a built-in type, since
// its types are the other facet's (sparrow.views.model.view_inputs).
func (v *viewCompiler) link(e ast.Expr, item atHand) viewsiface.ViewLink {
	var out viewsiface.ViewLink
	mm := v.fill(e, &out, scope{item: item}, "input", "facet")
	if mm["view"] != nil && !viewsiface.ValidName(out.View) {
		v.errorf(mm["view"], "%s isn't a view name", strconv.Quote(out.View))
	}
	other := mm["facet"] != nil
	if other {
		out.Facet = v.facetSource(mm["facet"], item)
	}
	if x := mm["input"]; x != nil {
		var in viewsiface.ViewInput
		im := v.members(x, &in)
		var typ atHand
		switch {
		case other && im["type"] != nil:
			v.errorf(im["type"], "a link to another facet's view leaves the input's type out: the view it opens has its own")
		case other:
		case im["type"] == nil:
			v.errorf(x, "a link's input has a type")
		default:
			if t := v.typeNamed(im["type"]); t != nil {
				in.Type, typ = t.ID, at(SparrowRef{Kind: schema.RefNamed, Type: t})
			}
		}
		var types []atHand
		if y := im["set"]; y != nil {
			in.Set, types = v.set(y, typ, item)
		}
		if other && !v.failed && (len(in.Set) != 1 || len(in.Set[0].To) != 0 || !builtin(in.Set[0].From, types[0])) {
			v.errorf(x, "a link to another facet's view sets its whole input from one value of a built-in type, as a key: set [{to: [], from: …}]")
		}
		out.Input = &in
	}
	return out
}

// facetSource compiles a link's facet: a facet's name as text, or a source
// that reaches a String.
func (v *viewCompiler) facetSource(e ast.Expr, item atHand) *viewsiface.Source {
	s, t := v.source(e, item)
	switch {
	case s.Tag == viewsiface.SourceValue && (s.Value.Tag != viewsiface.LiteralText || !names.IsNodeID(s.Value.Text)):
		v.errorf(e, "that isn't a facet's name as its node publishes it")
	case s.Tag != viewsiface.SourceValue && t.known() && !same(t.ref, builtinRef(schema.TypeString)):
		v.errorf(e, "a link's facet is a String: the facet's name")
	}
	return &s
}

// builtin reports whether a source reaches a value of a built-in type, of type
// t, after aliases and optionals.
func builtin(s viewsiface.Source, t atHand) bool {
	return s.Tag == viewsiface.SourceValue || t.known() && plain(t.ref).Kind == schema.RefNamed && plain(t.ref).Type == nil
}

// shown reads the value an element draws: the result of its call, or the item
// at hand, and the method.
func (v *viewCompiler) shown(e ast.Expr, mm map[string]ast.Expr, item atHand, what string) (*viewsiface.Call, atHand, *SparrowMethod) {
	if mm["call"] == nil {
		if mm != nil && !item.set {
			v.errorf(e, "%s with no call draws the item at hand, and this place has none", what)
		}
		return nil, item, nil
	}
	c, me := v.call(mm["call"], item)
	return &c, result(me), me
}

// collection compiles a Collection. Its paths start at the thing, except the
// remove and progress of a stream, which start at each item
// (sparrow.views.contract), and the query, the filters and the page, which
// start at the call's input and result.
func (v *viewCompiler) collection(e ast.Expr, item atHand) (viewsiface.Collection, atHand) {
	var out viewsiface.Collection
	mm := v.members(e, &out)
	var value atHand
	var me *SparrowMethod
	out.Call, value, me = v.shown(e, mm, item, "a collection")
	value, stream := items(value)
	whole := value
	if x := mm["path"]; x != nil {
		out.Path, value = v.path(x, value, "the value shown")
	}
	thing := value
	if value.set {
		thing = at(elemOf(value.ref))
	}
	var key, remove atHand
	if x := mm["key"]; x != nil {
		// Earlier versions took a stream's key from the whole event.
		// Accept that spelling too, storing only the path within the entry.
		legacy := false
		if a, ok := x.(ast.ArrayExpr); ok && stream && len(out.Path) > 0 && len(a.Exprs()) > 0 {
			if first, ok := a.Exprs()[0].(ast.PathExpr); ok {
				t := through(thing.ref)
				if t == nil || v.m.memberNamed(t, resolve.PathText(first.Path().N)) == nil {
					legacy = true
				}
			}
		}
		if legacy {
			out.Key, key = v.path(x, whole, "each item")
			if len(out.Key) < len(out.Path) || !slices.Equal(out.Key[:len(out.Path)], out.Path) {
				v.errorf(x, "the key must be part of the collection's entry")
			} else {
				out.Key = out.Key[len(out.Path):]
			}
		} else {
			out.Key, key = v.path(x, thing, "each item")
		}
	} else {
		key = v.keyOf(thing)
	}
	if x := mm["remove"]; x != nil {
		out.Remove, remove = v.path(x, whole, "each item")
	}
	switch {
	case mm["remove"] != nil && !stream:
		v.errorf(mm["remove"], "remove is for the items of a stream, and this collection shows another value")
	case mm["key"] != nil && key.known() && remove.known() && plain(key.ref).String() != plain(remove.ref).String():
		v.errorf(mm["remove"], "remove reaches a %s, and key a %s: both are the key of an entry", plain(remove.ref), plain(key.ref))
	}
	v.apply(&out, mm, scope{item: item, from: thing},
		"call", "path", "key", "remove", "open", "actions", "bulk", "group", "group_actions", "add", "query", "filters", "page", "select", "each", "follow")
	var group atHand
	if x := mm["group"]; x != nil {
		out.Group, group = v.path(x, thing, "a thing")
	}
	if x := mm["open"]; x != nil {
		l := v.link(x, thing)
		out.Open = &l
	}
	for name, dst := range map[string]*[]viewsiface.Element{"actions": &out.Actions, "bulk": &out.Bulk, "each": &out.Each} {
		if x := mm[name]; x != nil {
			*dst = v.elements(x, thing)
		}
	}
	if x := mm["group_actions"]; x != nil {
		out.GroupActions = v.elements(x, group)
	}
	if x := mm["add"]; x != nil {
		f := v.form(x, item)
		out.Add = &f
	}
	var in, res atHand
	if me != nil {
		in, res = at(me.Input), at(me.Output)
	}
	if x := mm["query"]; x != nil {
		out.Query, _ = v.path(x, in, "the call's input")
	}
	if x := mm["filters"]; x != nil {
		if me == nil && out.Call == nil {
			v.errorf(x, "a collection with filters has a call, whose input they set")
		}
		out.Filters = []viewsiface.FormField{}
		for _, y := range v.list(x, "filters") {
			out.Filters = append(out.Filters, v.field(y, scope{item: item, from: in}))
		}
	}
	if x := mm["page"]; x != nil {
		var p viewsiface.Paging
		pm := v.members(x, &p)
		if pm["token"] != nil && pm["next"] != nil {
			p.Token, _ = v.path(pm["token"], in, "the call's input")
			p.Next, _ = v.path(pm["next"], res, "the call's result")
		}
		out.Page = &p
	}
	if x := mm["select"]; x != nil {
		sel := fillOf[viewsiface.Selection](v, x, scope{})
		out.Select = &sel
		v.selects(x, sel, key)
	}
	if x := mm["follow"]; x != nil {
		if !stream || me == nil || out.Layout != viewsiface.LayoutLog || out.Page != nil || out.Remove != nil || out.Query != nil || len(out.Filters) != 0 ||
			viewsiface.EffectOf(&schema.Method{Name: me.Name, Annotations: me.Annotations}) != viewsiface.EffectRead {
			v.errorf(x, "follow needs a read-only stream of log entries without query, filters, paging or removal")
		} else {
			out.Follow = v.follow(x, &out, in, whole, key)
		}
	}
	return out, thing
}

// The sequence belongs to an entry. Progress can arrive in a different
// variant of the same stream (sparrow.views.rendering.collections.follow_log).
func (v *viewCompiler) follow(e ast.Expr, c *viewsiface.Collection, in, event, key atHand) *viewsiface.Follow {
	var out viewsiface.Follow
	mm := v.members(e, &out)
	if !key.known() || plain(key.ref).Builtin != schema.TypeUint {
		v.errorf(e, "follow needs an unsigned integer entry key")
	}
	if x := mm["after"]; x != nil {
		path, field := v.path(x, in, "the call's input")
		t := through(in.ref)
		if len(path) != 1 || t == nil || t.Kind != schema.KindStruct || !field.known() || plain(field.ref).Builtin != schema.TypeUint ||
			!slices.ContainsFunc(t.Fields, func(f *SparrowField) bool { return f.Tag == path[0] && f.Optional }) {
			v.errorf(x, "after needs an optional unsigned integer field of the call's input")
		} else if slices.ContainsFunc(c.Call.Set, func(a viewsiface.Assign) bool { return len(a.To) == 0 || a.To[0] == path[0] }) {
			v.errorf(x, "after names a field the call already sets")
		}
		out.After = path
	}
	for _, p := range []struct {
		name string
		dst  *[]uint64
	}{{"done", &out.Done}, {"total", &out.Total}, {"note", &out.Note}} {
		if x := mm[p.name]; x != nil {
			path, field := v.path(x, event, "each item")
			*p.dst = path
			switch typ := plain(field.ref).Builtin; {
			case !field.known():
			case p.name == "note":
				if typ != schema.TypeString {
					v.errorf(x, "a follow note is text")
				}
			case typ != schema.TypeInt && typ != schema.TypeUint && typ != schema.TypeFloat32 && typ != schema.TypeFloat64:
				v.errorf(x, "a follow %s is a number", p.name)
			}
		}
	}
	return &out
}

// selects checks that the state a collection chooses into holds what it
// chooses: the key of an entry, or with many a list of them
// (sparrow.views.state.writing.write_types).
func (v *viewCompiler) selects(e ast.Expr, sel viewsiface.Selection, key atHand) {
	st, ok := v.state[sel.State]
	switch {
	case !ok:
	case sel.Many && !st.many:
		v.errorf(e, "a select with many chooses several keys, and the state %s holds one value", sel.State)
	case !sel.Many && st.many:
		v.errorf(e, "a select chooses one key, and the state %s holds a list: add many = true", sel.State)
	case key.known() && !same(st.ref, key.ref):
		v.errorf(e, "a select chooses the key of an entry, a %s, and the state %s holds %s", key.ref, sel.State, st.typ())
	}
}

// keyOf is the type of the key of a thing: its field of role id
// (sparrow.views.descriptions.roles.key_type), none for a type with no such
// field.
func (v *viewCompiler) keyOf(thing atHand) atHand {
	t := through(thing.ref)
	if !thing.known() || t == nil || t.Kind != schema.KindStruct || t.def == nil {
		return atHand{}
	}
	for tag, r := range viewsiface.Roles(v.f.typeDefs(), t.def) {
		if r != viewsiface.RoleID {
			continue
		}
		for _, x := range t.Fields {
			if x.Tag == tag {
				return at(x.Type)
			}
		}
	}
	return atHand{}
}

// typeDefs are the definitions of the facet's types by id.
func (f *SparrowFacet) typeDefs() map[uint64]*schema.TypeDef {
	out := map[uint64]*schema.TypeDef{}
	for _, t := range f.Types {
		if t.def != nil {
			out[t.ID] = t.def
		}
	}
	return out
}

// record compiles a Record: the thing a call gives, or the item at hand.
func (v *viewCompiler) record(e ast.Expr, item atHand) viewsiface.Record {
	var out viewsiface.Record
	mm := v.members(e, &out)
	var thing atHand
	out.Call, thing, _ = v.shown(e, mm, item, "a record")
	if x := mm["path"]; x != nil {
		out.Path, thing = v.path(x, thing, "the value shown")
	}
	v.apply(&out, mm, scope{item: item, from: thing}, "call", "path", "actions")
	if x := mm["actions"]; x != nil {
		out.Actions = v.elements(x, thing)
	}
	return out
}

// content compiles a Content: a body of text or bytes.
func (v *viewCompiler) content(e ast.Expr, item atHand) viewsiface.Content {
	var out viewsiface.Content
	mm := v.members(e, &out)
	var value atHand
	out.Call, value, _ = v.shown(e, mm, item, "a content")
	if x := mm["path"]; x != nil {
		each, _ := items(value)
		out.Path, _ = v.path(x, each, "the value shown")
	}
	v.apply(&out, mm, scope{item: item}, "call", "path", "actions")
	if x := mm["actions"]; x != nil {
		out.Actions = v.elements(x, value)
	}
	return out
}

// metric compiles a Metric: one value drawn large.
func (v *viewCompiler) metric(e ast.Expr, item atHand) viewsiface.Metric {
	var out viewsiface.Metric
	mm := v.members(e, &out)
	var value atHand
	out.Call, value, _ = v.shown(e, mm, item, "a metric")
	each, _ := items(value)
	v.apply(&out, mm, scope{item: item, from: each}, "call")
	return out
}

// call compiles a Call and finds its method.
func (v *viewCompiler) call(e ast.Expr, item atHand) (viewsiface.Call, *SparrowMethod) {
	var out viewsiface.Call
	mm := v.members(e, &out)
	var me *SparrowMethod
	if x := mm["method"]; x != nil {
		if me = v.method(x); me != nil {
			out.Method = me.ID
			v.apply(&out, mm, scope{item: item, from: at(me.Input)}, "method")
		}
	}
	return out, me
}

// set compiles the assignments of a call's or a link's input, a value of type
// target, and returns the types of the values they assign.
func (v *viewCompiler) set(e ast.Expr, target, item atHand) ([]viewsiface.Assign, []atHand) {
	out := []viewsiface.Assign{}
	var types []atHand
	for _, x := range v.list(e, "set") {
		var a viewsiface.Assign
		mm := v.fill(x, &a, scope{item: item, from: target}, "from")
		var t atHand
		if f := mm["from"]; f != nil {
			a.From, t = v.source(f, item)
		}
		out, types = append(out, a), append(types, t)
	}
	return out, types
}

// method finds the method a call is written as: the call's name, with its
// service's before it where several have it.
func (v *viewCompiler) method(e ast.Expr) *SparrowMethod {
	pe, ok := e.(ast.PathExpr)
	if !ok {
		v.errorf(e, "a method is written as its call")
		return nil
	}
	return v.methodNamed(e.Syntax(), resolve.PathSegs(pe.Path().N))
}

// methodNamed finds the method of the facet a call's name names, written
// at site.
func (v *viewCompiler) methodNamed(site *syntax.Node, segs []string) *SparrowMethod {
	if len(segs) == 0 || len(segs) > 2 {
		v.errorAt(site, "a call is named as method or service.method")
		return nil
	}
	var found []*SparrowMethod
	for _, svc := range v.f.Services {
		if len(segs) > 1 && svc.API.Name != segs[0] && svc.Name != segs[0] {
			continue
		}
		for _, me := range svc.Methods {
			if n := last(segs); me.Op != nil && me.Op.Name == n || me.Name == n {
				found = append(found, me)
			}
		}
	}
	switch len(found) {
	case 0:
		v.errorAt(site, "%s has no call %s", v.f.Name, strings.Join(segs, "."))
		return nil
	case 1:
		return found[0]
	}
	v.errorAt(site, "%s is a call of several services: write it as service.%s", last(segs), last(segs))
	return nil
}

// typeNamed finds the facet's type a type is written as.
func (v *viewCompiler) typeNamed(e ast.Expr) *SparrowType {
	pe, ok := e.(ast.PathExpr)
	if !ok {
		v.errorf(e, "a type is written as itself")
		return nil
	}
	name := resolve.PathText(pe.Path().N)
	if t := v.f.typeNamed(name); t != nil {
		return t
	}
	v.errorf(e, "%s has no type %s", v.f.Name, name)
	return nil
}

// paths reads a list of paths from a value.
func (v *viewCompiler) paths(e ast.Expr, from atHand, what string) [][]uint64 {
	out := [][]uint64{}
	for _, x := range v.list(e, what) {
		p, _ := v.path(x, from, "the value")
		out = append(out, p)
	}
	return out
}

// path compiles the members a path follows from a value of type from to the
// tags the facet gives them, and returns the type it ends at. A member is a
// struct's field or a union's variant, by the name the tree gives it or the
// facet's, through optionals and aliases.
func (v *viewCompiler) path(e ast.Expr, from atHand, what string) ([]uint64, atHand) {
	out := []uint64{}
	a, ok := e.(ast.ArrayExpr)
	if !ok {
		v.errorf(e, "a path is written as the list of the members it follows")
		return out, atHand{}
	}
	cur := from
	for _, s := range a.Exprs() {
		pe, ok := s.(ast.PathExpr)
		if !ok {
			v.errorf(s, "a member of a path is written as its name")
			return out, atHand{}
		}
		tag, next, ok := v.step(s.Syntax(), cur, resolve.PathText(pe.Path().N), what)
		if !ok {
			return out, atHand{}
		}
		out, cur = append(out, tag), next
	}
	return out, cur
}

// step follows one member, by its name, from a value of type cur, written
// at site, and returns its tag and type.
func (v *viewCompiler) step(site *syntax.Node, cur atHand, name, what string) (uint64, atHand, bool) {
	if !cur.set {
		v.errorAt(site, "%s has no member %s: there is no value to follow it from", what, name)
		return 0, atHand{}, false
	}
	if cur.unknown {
		v.errorAt(site, "%s is of another facet, and only its key is known here: use it whole", what)
		return 0, atHand{}, false
	}
	t := through(cur.ref)
	var x *SparrowField
	if t != nil && (t.Kind == schema.KindStruct || t.Kind == schema.KindUnion) {
		x = v.m.memberNamed(t, name)
	}
	if x == nil {
		v.errorAt(site, "%s has no member %s", cur.ref, name)
		return 0, atHand{}, false
	}
	return x.Tag, at(x.Type), true
}

// memberNamed is the field or variant of a struct or union with a name, by
// the tree's name or the facet's, that isn't a tombstone.
func (m *Model) memberNamed(t *SparrowType, name string) *SparrowField {
	var params []param
	if t.Method != nil {
		params, _ = m.r.opSignature(t.Method.Op)
	}
	for i, x := range t.Fields {
		own := x.Name
		switch {
		case x.Node != nil:
			own = x.Node.Name
		case t.Method != nil && i < len(params):
			own = params[i].name
		}
		if !x.Removed && (own == name || x.Name == name) {
			return x
		}
	}
	return nil
}

// plain is a reference after its optionals and aliases.
func plain(r SparrowRef) SparrowRef {
	for i := 0; i < 8; i++ {
		switch {
		case r.Kind == schema.RefOptional:
			r = *r.Elem
		case r.Kind == schema.RefNamed && r.Type != nil && r.Type.Kind == schema.KindAlias:
			r = r.Type.Target
		default:
			return r
		}
	}
	return r
}

// through is the struct, union or other type a reference names after its
// optionals and aliases.
func through(r SparrowRef) *SparrowType { return plain(r).Type }

// elemOf is the item of a list or stream, after optionals and aliases; any
// other value is its own item (sparrow.views.model.item_at_hand).
func elemOf(r SparrowRef) SparrowRef {
	if r = plain(r); r.Kind == schema.RefList || r.Kind == schema.RefStream {
		return *r.Elem
	}
	return r
}

// result is the value of a call's result, the item at hand of its form.
func result(me *SparrowMethod) atHand {
	if me == nil {
		return atHand{}
	}
	return at(me.Output)
}
