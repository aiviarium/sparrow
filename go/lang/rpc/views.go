package rpc

// The views a facet authors (sparrow.language.apis.sparrow.descriptions.authored_views):
// the `view(name, value)` statements of std/sparrow, written in its
// `sparrow.views` annotation as viewsiface reads them, and `views_from(name)`,
// written as the annotation's text. A view's value is a map that follows the
// View type of sparrow.views, in which a method is written as its call, a
// type as itself and a path as the members it follows; each is compiled to the
// id or tag the facet gives it, and the one that names what the facet lacks is
// reported at its place.

import (
	"encoding/hex"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/lang/resolve"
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
	name := s.Args.String(0, "name")
	switch {
	case s.Kind == "views_from" && f.viewsFrom != nil:
		has("views_from(" + strconv.Quote(f.viewsFrom.Args.String(0, "name")) + ")")
	case s.Kind == "views_from" && len(f.views) > 0:
		has("view(" + strconv.Quote(f.views[0].Args.String(0, "name")) + ", …)")
	case s.Kind == "views_from":
		if !names.IsFacetName(name) {
			m.errorf(s.Site(), "sparrow", "%s isn't a facet name: views_from(…) names the facet of the same node that provides the views", name)
			return
		}
		f.viewsFrom = s
	case f.viewsFrom != nil:
		has("views_from(" + strconv.Quote(f.viewsFrom.Args.String(0, "name")) + ")")
	case !viewsiface.ValidName(name):
		m.errorf(s.Site(), "sparrow", "%s isn't a view name: it's empty for the main view, or in the grammar of facet names", strconv.Quote(name))
	default:
		for _, x := range f.views {
			if x.Args.String(0, "name") == name {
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
		v := &viewCompiler{m: m, f: f, args: s.Args}
		if view := v.view(s.Args.Get(1, "value")); view != nil && !v.failed {
			authored[s.Args.String(0, "name")] = view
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

// viewCompiler compiles the value of one view(…) statement.
type viewCompiler struct {
	m      *Model
	f      *SparrowFacet
	args   bind.Args
	input  atHand // the view's input
	failed bool
}

// atHand is the type of a value a path starts from: the item at hand, the
// view's input or a call's input. Its zero value is none.
type atHand struct {
	ref SparrowRef
	set bool
}

func at(r SparrowRef) atHand { return atHand{r, true} }

func (v *viewCompiler) errorf(e ast.Expr, format string, args ...any) {
	v.failed = true
	v.m.errorf(v.args.SiteOf(e), "sparrow", format, args...)
}

// members reads a map whose keys are among keys.
func (v *viewCompiler) members(e ast.Expr, what string, keys ...string) map[string]ast.Expr {
	mp, ok := e.(ast.MapExpr)
	if !ok {
		v.errorf(e, "%s is written as a map, with %s", what, strings.Join(keys, ", "))
		return nil
	}
	out := map[string]ast.Expr{}
	for _, en := range mp.MapEntries() {
		key := resolve.PathText(en.Path().N)
		known := false
		for _, k := range keys {
			known = known || k == key
		}
		switch {
		case !known:
			v.errorf(en.Expr(), "%s has no member %s: it has %s", what, key, strings.Join(keys, ", "))
		case out[key] != nil:
			v.errorf(en.Expr(), "%s has %s twice", what, key)
		default:
			out[key] = en.Expr()
		}
	}
	return out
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

// view compiles a View: its title, its input and its body.
func (v *viewCompiler) view(e ast.Expr) *viewsiface.View {
	mm := v.members(e, "a view", "title", "input", "body")
	if mm == nil {
		return nil
	}
	out := &viewsiface.View{}
	if e := mm["title"]; e != nil {
		out.Title = v.text(e, "title")
	}
	if e := mm["input"]; e != nil {
		if t := v.typeNamed(e); t != nil {
			out.Input, v.input = t.ID, at(SparrowRef{Kind: schema.RefNamed, Type: t})
		}
	}
	out.Body = v.body(mm["body"], atHand{})
	return out
}

func (v *viewCompiler) body(e ast.Expr, item atHand) []viewsiface.Element {
	if e == nil {
		return nil
	}
	out := []viewsiface.Element{}
	for _, x := range v.list(e, "a body") {
		out = append(out, v.element(x, item))
	}
	return out
}

// element compiles an Element: one variant, written as a map with its tag as
// the one key.
func (v *viewCompiler) element(e ast.Expr, item atHand) viewsiface.Element {
	mm := v.members(e, "an element", "text", "show", "form", "action", "link", "group")
	if len(mm) != 1 {
		if mm != nil {
			v.errorf(e, "an element is one of text, show, form, action, link and group")
		}
		return viewsiface.Element{}
	}
	for tag, x := range mm {
		switch tag {
		case "text":
			return viewsiface.Element{Tag: viewsiface.ElementText, Text: v.text(x, "text")}
		case "show":
			return viewsiface.Element{Tag: viewsiface.ElementShow, Show: v.show(x, item)}
		case "form":
			return viewsiface.Element{Tag: viewsiface.ElementForm, Form: v.form(x, item)}
		case "action":
			return viewsiface.Element{Tag: viewsiface.ElementAction, Form: v.form(x, item)}
		case "link":
			return viewsiface.Element{Tag: viewsiface.ElementLink, Link: v.link(x, item)}
		case "group":
			g := v.members(x, "a group", "title", "body")
			out := viewsiface.Group{Body: v.body(g["body"], item)}
			if g["title"] != nil {
				out.Title = v.text(g["title"], "title")
			}
			return viewsiface.Element{Tag: viewsiface.ElementGroup, Group: out}
		}
	}
	return viewsiface.Element{}
}

// show compiles a Show: a call whose result is shown, or the item at hand.
func (v *viewCompiler) show(e ast.Expr, item atHand) viewsiface.Show {
	mm := v.members(e, "a show", "call", "display")
	var out viewsiface.Show
	shown := item
	if mm["call"] != nil {
		c, me := v.call(mm["call"], item)
		out.Call = &c
		shown = result(me)
	} else if !item.set {
		v.errorf(e, "a show with no call shows the item at hand, and this place has none")
	}
	if mm["display"] != nil {
		out.Display = v.display(mm["display"], shown)
	}
	return out
}

// form compiles a Form, the value of a form or an action.
func (v *viewCompiler) form(e ast.Expr, item atHand) viewsiface.Form {
	mm := v.members(e, "a form", "call", "label", "confirm", "result", "then")
	var out viewsiface.Form
	var res atHand
	if mm["call"] == nil {
		v.errorf(e, "a form has a call")
	} else {
		var me *SparrowMethod
		out.Call, me = v.call(mm["call"], item)
		res = result(me)
	}
	if mm["label"] != nil {
		out.Label = v.text(mm["label"], "label")
	}
	if mm["confirm"] != nil {
		out.Confirm = v.text(mm["confirm"], "confirm")
	}
	if mm["result"] != nil {
		out.Result = v.display(mm["result"], res)
	}
	if mm["then"] != nil {
		l := v.link(mm["then"], res)
		out.Then = &l
	}
	return out
}

// link compiles a ViewLink.
func (v *viewCompiler) link(e ast.Expr, item atHand) viewsiface.ViewLink {
	mm := v.members(e, "a link", "view", "label", "input")
	var out viewsiface.ViewLink
	if mm["view"] != nil {
		out.View = v.text(mm["view"], "view")
		if !viewsiface.ValidName(out.View) {
			v.errorf(mm["view"], "%s isn't a view name", strconv.Quote(out.View))
		}
	}
	if mm["label"] != nil {
		out.Label = v.text(mm["label"], "label")
	}
	if in := mm["input"]; in != nil {
		im := v.members(in, "a link's input", "type", "set")
		out.Input = &viewsiface.ViewInput{}
		var typ atHand
		if im["type"] == nil {
			v.errorf(in, "a link's input has a type")
		} else if t := v.typeNamed(im["type"]); t != nil {
			out.Input.Type, typ = t.ID, at(SparrowRef{Kind: schema.RefNamed, Type: t})
		}
		out.Input.Set = v.set(im["set"], typ, item)
	}
	return out
}

// display compiles a Display of a value of type shown. Over a stream, its
// path, key and remove start at each item
// (sparrow.views.rendering.watched.keyed_path).
func (v *viewCompiler) display(e ast.Expr, shown atHand) *viewsiface.Display {
	mm := v.members(e, "a display", "path", "fields", "latest", "each", "key", "remove")
	out := &viewsiface.Display{}
	stream := shown.set && shown.ref.Kind == schema.RefStream
	if stream {
		shown = at(*shown.ref.Elem)
	}
	whole := shown
	if mm["path"] != nil {
		out.Path, shown = v.path(mm["path"], shown, "the value shown")
	}
	item := shown
	if shown.set {
		item = at(elemOf(shown.ref))
	}
	if mm["fields"] != nil {
		out.Fields = [][]uint64{}
		for _, x := range v.list(mm["fields"], "fields") {
			p, _ := v.path(x, item, "each item")
			out.Fields = append(out.Fields, p)
		}
	}
	if mm["latest"] != nil {
		out.Latest = v.boolean(mm["latest"], "latest")
	}
	out.Each = v.body(mm["each"], item)
	v.keys(e, mm, out, whole, stream)
	return out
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
	case key.set && remove.set && plain(key.ref).String() != plain(remove.ref).String():
		v.errorf(mm["remove"], "remove reaches a %s, and key a %s: both are the key of an entry", plain(remove.ref), plain(key.ref))
	}
}

// call compiles a Call and finds its method.
func (v *viewCompiler) call(e ast.Expr, item atHand) (viewsiface.Call, *SparrowMethod) {
	mm := v.members(e, "a call", "method", "set")
	var out viewsiface.Call
	var me *SparrowMethod
	if mm["method"] == nil {
		v.errorf(e, "a call has a method")
		return out, nil
	}
	if me = v.method(mm["method"]); me != nil {
		out.Method = me.ID
		out.Set = v.set(mm["set"], at(me.Input), item)
	}
	return out, me
}

// set compiles the assignments of a call's or a link's input, a value of type
// target.
func (v *viewCompiler) set(e ast.Expr, target, item atHand) []viewsiface.Assign {
	if e == nil {
		return nil
	}
	out := []viewsiface.Assign{}
	for _, x := range v.list(e, "set") {
		mm := v.members(x, "an assignment", "to", "from")
		var a viewsiface.Assign
		if mm["to"] == nil || mm["from"] == nil {
			v.errorf(x, "an assignment has to and from")
			continue
		}
		a.To, _ = v.path(mm["to"], target, "the input")
		a.From = v.source(mm["from"], item)
		out = append(out, a)
	}
	return out
}

// source compiles a Source: a part of the item at hand or of the view's
// input, or a literal.
func (v *viewCompiler) source(e ast.Expr, item atHand) viewsiface.Source {
	mm := v.members(e, "a source", "item", "input", "value")
	if len(mm) != 1 {
		if mm != nil {
			v.errorf(e, "a source is one of item, input and value")
		}
		return viewsiface.Source{}
	}
	for tag, x := range mm {
		switch tag {
		case "item":
			p, _ := v.path(x, item, "the item at hand")
			return viewsiface.Source{Tag: viewsiface.SourceItem, Path: p}
		case "input":
			p, _ := v.path(x, v.input, "the view's input")
			return viewsiface.Source{Tag: viewsiface.SourceInput, Path: p}
		case "value":
			return viewsiface.Source{Tag: viewsiface.SourceValue, Value: v.literal(x)}
		}
	}
	return viewsiface.Source{}
}

// literal compiles a Literal: a boolean, an integer or text.
func (v *viewCompiler) literal(e ast.Expr) viewsiface.Literal {
	mm := v.members(e, "a literal", "bool", "int", "text")
	if len(mm) != 1 {
		if mm != nil {
			v.errorf(e, "a literal is one of bool, int and text")
		}
		return viewsiface.Literal{}
	}
	for tag, x := range mm {
		switch tag {
		case "bool":
			return viewsiface.Literal{Tag: viewsiface.LiteralBool, Bool: v.boolean(x, "bool")}
		case "int":
			n, err := strconv.ParseInt(strings.ReplaceAll(strings.TrimSpace(x.Syntax().Text()), " ", ""), 10, 64)
			if err != nil {
				v.errorf(x, "int is written as a whole number")
			}
			return viewsiface.Literal{Tag: viewsiface.LiteralInt, Int: n}
		case "text":
			return viewsiface.Literal{Tag: viewsiface.LiteralText, Text: v.text(x, "text")}
		}
	}
	return viewsiface.Literal{}
}

func (v *viewCompiler) boolean(e ast.Expr, what string) bool {
	switch t := strings.TrimSpace(e.Syntax().Text()); t {
	case "true", "false":
		return t == "true"
	}
	v.errorf(e, "%s is true or false", what)
	return false
}

// method finds the method a call is written as: the call's name, with its
// service's before it where several have it.
func (v *viewCompiler) method(e ast.Expr) *SparrowMethod {
	pe, ok := e.(ast.PathExpr)
	if !ok {
		v.errorf(e, "a method is written as its call")
		return nil
	}
	segs := resolve.PathSegs(pe.Path().N)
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
		v.errorf(e, "%s has no call %s", v.f.Name, strings.Join(segs, "."))
		return nil
	case 1:
		return found[0]
	}
	v.errorf(e, "%s is a call of several services: write it as service.%s", last(segs), last(segs))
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

// path compiles the members a path follows from a value of type from to the
// tags the facet gives them, and returns the type it ends at. A member is a
// struct's field or a union's variant, by the name the tree gives it or the
// facet's, through optionals and aliases.
func (v *viewCompiler) path(e ast.Expr, from atHand, what string) ([]uint64, atHand) {
	out := []uint64{}
	var steps []ast.Expr
	if a, ok := e.(ast.ArrayExpr); ok {
		steps = a.Exprs()
	} else {
		v.errorf(e, "a path is written as the list of the members it follows")
		return out, atHand{}
	}
	cur := from
	for _, s := range steps {
		pe, ok := s.(ast.PathExpr)
		if !ok {
			v.errorf(s, "a member of a path is written as its name")
			return out, atHand{}
		}
		name := resolve.PathText(pe.Path().N)
		if !cur.set {
			v.errorf(s, "%s has no member %s: there is no value to follow it from", what, name)
			return out, atHand{}
		}
		t := through(cur.ref)
		var x *SparrowField
		if t != nil && (t.Kind == schema.KindStruct || t.Kind == schema.KindUnion) {
			x = v.m.memberNamed(t, name)
		}
		if x == nil {
			v.errorf(s, "%s has no member %s", cur.ref, name)
			return out, atHand{}
		}
		out = append(out, x.Tag)
		cur = at(x.Type)
	}
	return out, cur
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
