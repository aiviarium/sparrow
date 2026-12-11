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

// view compiles a View: its title, summary, icon, input, actions, body and
// the title of the section of the rest.
func (v *viewCompiler) view(e ast.Expr) *viewsiface.View {
	mm := v.members(e, "a view", "title", "summary", "icon", "input", "actions", "body", "rest")
	if mm == nil {
		return nil
	}
	out := &viewsiface.View{}
	v.texts(mm, map[string]*string{"title": &out.Title, "summary": &out.Summary, "icon": &out.Icon, "rest": &out.Rest})
	if e := mm["input"]; e != nil {
		if t := v.typeNamed(e); t != nil {
			out.Input, v.input = t.ID, at(SparrowRef{Kind: schema.RefNamed, Type: t})
		}
	}
	out.Actions = v.body(mm["actions"], atHand{})
	out.Body = v.body(mm["body"], atHand{})
	return out
}

// texts reads the members of mm that are text into the strings dst names.
func (v *viewCompiler) texts(mm map[string]ast.Expr, dst map[string]*string) {
	for k, p := range dst {
		if mm[k] != nil {
			*p = v.text(mm[k], k)
		}
	}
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

// elementNames are the variants of Element, as the contract names them.
var elementNames = []string{"text", "show", "form", "action", "link", "section", "collection", "record", "content", "metric", "notice", "tabs", "embed"}

// element compiles an Element: one variant, written as a map with its tag as
// the one key.
func (v *viewCompiler) element(e ast.Expr, item atHand) viewsiface.Element {
	mm := v.members(e, "an element", elementNames...)
	if len(mm) != 1 {
		if mm != nil {
			v.errorf(e, "an element is one of %s", strings.Join(elementNames, ", "))
		}
		return viewsiface.Element{}
	}
	for tag, x := range mm {
		out := viewsiface.Element{Tag: uint64(slices.Index(elementNames, tag))}
		switch tag {
		case "text":
			out.Text = v.text(x, "text")
		case "show":
			out.Show = v.show(x, item)
		case "form":
			out.Form = v.form(x, item)
		case "action":
			out.Action, _, _ = v.action(x, item, "an action")
		case "link":
			out.Link = v.link(x, item)
		case "section":
			out.Section = v.section(x, item)
		case "collection":
			out.Collection = v.collection(x, item)
		case "record":
			out.Record = v.record(x, item)
		case "content":
			out.Content = v.content(x, item)
		case "metric":
			out.Metric = v.metric(x, item)
		case "notice":
			out.Notice = v.notice(x)
		case "tabs":
			if t := v.members(x, "tabs", "tabs")["tabs"]; t == nil {
				v.errorf(x, "tabs has a list of sections")
			} else {
				for _, s := range v.list(t, "tabs") {
					out.Tabs = append(out.Tabs, v.section(s, item))
				}
			}
		case "embed":
			out.Embed = v.embed(x, item)
		}
		return out
	}
	return viewsiface.Element{}
}

// section compiles a Section.
func (v *viewCompiler) section(e ast.Expr, item atHand) viewsiface.Section {
	mm := v.members(e, "a section", "title", "summary", "icon", "collapsed", "body")
	out := viewsiface.Section{Body: v.body(mm["body"], item)}
	v.texts(mm, map[string]*string{"title": &out.Title, "summary": &out.Summary, "icon": &out.Icon})
	if mm["collapsed"] != nil {
		out.Collapsed = v.boolean(mm["collapsed"], "collapsed")
	}
	return out
}

// embed compiles an Embed: the name of a web asset, the height to start
// with and the elements drawn wherever it doesn't run.
func (v *viewCompiler) embed(e ast.Expr, item atHand) viewsiface.Embed {
	mm := v.members(e, "an embed", "web", "height", "fallback")
	out := viewsiface.Embed{}
	if mm["web"] == nil {
		v.errorf(e, "an embed names its web asset")
		return out
	}
	out.Web = v.text(mm["web"], "web")
	if h := mm["height"]; h != nil {
		n, err := strconv.ParseUint(strings.TrimSpace(h.Syntax().Text()), 10, 64)
		if err != nil {
			v.errorf(h, "height is written as a whole number of CSS pixels")
		}
		out.Height = n
	}
	if mm["fallback"] != nil {
		out.Fallback = v.body(mm["fallback"], item)
	}
	return out
}

// notice compiles a Notice.
func (v *viewCompiler) notice(e ast.Expr) viewsiface.Notice {
	mm := v.members(e, "a notice", "tone", "title", "text")
	out := viewsiface.Notice{}
	if mm["tone"] == nil || mm["text"] == nil {
		v.errorf(e, "a notice has a tone and a text")
		return out
	}
	out.Tone = viewsiface.ToneNeutral + viewsiface.Tone(v.name(mm["tone"], "a tone", "neutral", "info", "positive", "caution", "critical"))
	v.texts(mm, map[string]*string{"title": &out.Title, "text": &out.Text})
	return out
}

// name reads an enum's value, written as its name, and returns its position
// among names, or 0 where it is none.
func (v *viewCompiler) name(e ast.Expr, what string, names ...string) int {
	if pe, ok := e.(ast.PathExpr); ok {
		if i := slices.Index(names, resolve.PathText(pe.Path().N)); i >= 0 {
			return i
		}
	}
	v.errorf(e, "%s is one of %s", what, strings.Join(names, ", "))
	return 0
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

// action compiles an Action, the value of an action, or the part of a form
// that is one, with the members extra a form adds. It returns what it read
// for the form to go on with, and the method.
func (v *viewCompiler) action(e ast.Expr, item atHand, what string, extra ...string) (viewsiface.Action, map[string]ast.Expr, *SparrowMethod) {
	mm := v.members(e, what, append([]string{"call", "label", "icon", "intent", "confirm", "result", "then"}, extra...)...)
	var out viewsiface.Action
	var res atHand
	var me *SparrowMethod
	if mm["call"] == nil {
		v.errorf(e, "%s has a call", what)
	} else {
		out.Call, me = v.call(mm["call"], item)
		res = result(me)
	}
	v.texts(mm, map[string]*string{"label": &out.Label, "icon": &out.Icon, "confirm": &out.Confirm})
	if mm["intent"] != nil {
		out.Intent = viewsiface.IntentNormal + viewsiface.Intent(v.name(mm["intent"], "an intent", "normal", "primary", "destructive"))
	}
	if mm["result"] != nil {
		out.Result = v.display(mm["result"], res)
	}
	if mm["then"] != nil {
		l := v.link(mm["then"], res)
		out.Then = &l
	}
	return out, mm, me
}

// controls are the values of Control, as the contract names them.
var controls = []string{"text", "multiline", "markdown", "code", "secret", "choice", "toggle", "number", "date", "time", "date_time", "file", "hex"}

// control is the value of the control at i among controls: hex, added in
// 2.2, has the sigil after the other enums'.
func control(i int) viewsiface.Control {
	if controls[i] == "hex" {
		return viewsiface.ControlHex
	}
	return viewsiface.ControlText + viewsiface.Control(i)
}

// form compiles a Form: an action whose input a person fills in, the entries
// of its fields, and what an edit starts from.
func (v *viewCompiler) form(e ast.Expr, item atHand) viewsiface.Form {
	a, mm, me := v.action(e, item, "a form", "fields", "load", "initial")
	out := viewsiface.Form{Action: a}
	input := atHand{}
	if me != nil {
		input = at(me.Input)
	}
	if mm["fields"] != nil {
		out.Fields = v.fields(mm["fields"], input, "fields")
	}
	loaded := item
	if mm["load"] != nil {
		c, lm := v.call(mm["load"], atHand{})
		out.Load, loaded = &c, result(lm)
	}
	out.Initial = v.set(mm["initial"], input, loaded)
	return out
}

// fields compiles the entries of a form, or the filters of a collection, each
// a part of the call's input, of type input.
func (v *viewCompiler) fields(e ast.Expr, input atHand, what string) []viewsiface.FormField {
	out := []viewsiface.FormField{}
	for _, x := range v.list(e, what) {
		fm := v.members(x, "a field", "path", "label", "help", "control", "options")
		var f viewsiface.FormField
		if fm["path"] == nil {
			v.errorf(x, "a field has a path")
		} else {
			f.Path, _ = v.path(fm["path"], input, "the input")
		}
		v.texts(fm, map[string]*string{"label": &f.Label, "help": &f.Help})
		if fm["control"] != nil {
			f.Control = control(v.name(fm["control"], "a control", controls...))
		}
		if fm["options"] != nil {
			c := v.collection(fm["options"], atHand{})
			f.Options = &c
		}
		out = append(out, f)
	}
	return out
}

// link compiles a ViewLink: to a view of the facet, or, with a facet, of
// another, whose input is set whole from one value of a built-in type, since
// its types are the other facet's (sparrow.views.model.view_inputs).
func (v *viewCompiler) link(e ast.Expr, item atHand) viewsiface.ViewLink {
	mm := v.members(e, "a link", "view", "label", "icon", "input", "facet")
	var out viewsiface.ViewLink
	if mm["view"] != nil {
		out.View = v.text(mm["view"], "view")
		if !viewsiface.ValidName(out.View) {
			v.errorf(mm["view"], "%s isn't a view name", strconv.Quote(out.View))
		}
	}
	v.texts(mm, map[string]*string{"label": &out.Label, "icon": &out.Icon})
	other := mm["facet"] != nil
	if other {
		out.Facet = v.facetSource(mm["facet"], item)
	}
	if in := mm["input"]; in != nil {
		im := v.members(in, "a link's input", "type", "set")
		out.Input = &viewsiface.ViewInput{}
		var typ atHand
		switch {
		case other && im["type"] != nil:
			v.errorf(im["type"], "a link to another facet's view leaves the input's type out: the view it opens has its own")
		case other:
		case im["type"] == nil:
			v.errorf(in, "a link's input has a type")
		default:
			if t := v.typeNamed(im["type"]); t != nil {
				out.Input.Type, typ = t.ID, at(SparrowRef{Kind: schema.RefNamed, Type: t})
			}
		}
		out.Input.Set = v.set(im["set"], typ, item)
		if other && !v.failed && (len(out.Input.Set) != 1 || len(out.Input.Set[0].To) != 0 || !v.builtin(out.Input.Set[0].From, item)) {
			v.errorf(in, "a link to another facet's view sets its whole input from one value of a built-in type, as a key: set [{to: [], from: …}]")
		}
	}
	return out
}

// facetSource compiles a link's facet: a facet's name as text, or a source
// that reaches a String.
func (v *viewCompiler) facetSource(e ast.Expr, item atHand) *viewsiface.Source {
	if _, ok := e.(ast.MapExpr); !ok {
		name := v.text(e, "facet")
		if !names.IsNodeID(name) {
			v.errorf(e, "%s isn't a facet's name as its node publishes it", strconv.Quote(name))
		}
		return &viewsiface.Source{Tag: viewsiface.SourceValue, Value: viewsiface.Literal{Tag: viewsiface.LiteralText, Text: name}}
	}
	s := v.source(e, item)
	if r := v.sourceType(s, item); s.Tag != viewsiface.SourceValue && (!r.set || plain(r.ref).Kind != schema.RefNamed || plain(r.ref).Type != nil || plain(r.ref).Builtin != schema.TypeString) {
		v.errorf(e, "a link's facet is a String: the facet's name")
	}
	return &s
}

// builtin reports whether a source reaches a value of a built-in type, after
// aliases and optionals.
func (v *viewCompiler) builtin(s viewsiface.Source, item atHand) bool {
	if s.Tag == viewsiface.SourceValue {
		return true
	}
	r := v.sourceType(s, item)
	return r.set && plain(r.ref).Kind == schema.RefNamed && plain(r.ref).Type == nil
}

// sourceType is the type of the value an item or input source reaches.
func (v *viewCompiler) sourceType(s viewsiface.Source, item atHand) atHand {
	from := item
	if s.Tag == viewsiface.SourceInput {
		from = v.input
	}
	cur := from
	for _, tag := range s.Path {
		t := through(cur.ref)
		if !cur.set || t == nil {
			return atHand{}
		}
		var next *SparrowField
		for _, x := range t.Fields {
			if x.Tag == tag && !x.Removed {
				next = x
			}
		}
		if next == nil {
			return atHand{}
		}
		cur = at(next.Type)
	}
	return cur
}

// display compiles a Display of a value of type shown. Over a stream, its
// path, key and remove start at each item
// (sparrow.views.rendering.watched.keyed_path).
func (v *viewCompiler) display(e ast.Expr, shown atHand) *viewsiface.Display {
	mm := v.members(e, "a display", "path", "fields", "latest", "each", "key", "remove")
	out := &viewsiface.Display{}
	shown, stream := items(shown)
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

// items is the item of a stream, which its elements' paths start at, and
// whether it was one; any other value is its own.
func items(a atHand) (atHand, bool) {
	if a.set && a.ref.Kind == schema.RefStream {
		return at(*a.ref.Elem), true
	}
	return a, false
}

// layouts are the values of Layout, as the contract names them.
var layouts = []string{"list", "table", "grid", "tree", "timeline", "board", "log"}

// shown reads the value an element draws: the result of its call, or the item
// at hand, and the method.
func (v *viewCompiler) shown(e ast.Expr, mm map[string]ast.Expr, item atHand, what string) (*viewsiface.Call, atHand, *SparrowMethod) {
	if mm["call"] == nil {
		if !item.set {
			v.errorf(e, "%s with no call draws the item at hand, and this place has none", what)
		}
		return nil, item, nil
	}
	c, me := v.call(mm["call"], item)
	return &c, result(me), me
}

// paths reads a list of paths from a value.
func (v *viewCompiler) paths(e ast.Expr, from atHand, what string) [][]uint64 {
	out := [][]uint64{}
	for _, x := range v.list(e, what) {
		p, _ := v.path(x, from, "the thing")
		out = append(out, p)
	}
	return out
}

// pathsOf reads the members of mm that are paths from a value into dst.
func (v *viewCompiler) pathsOf(mm map[string]ast.Expr, from atHand, dst map[string]*[]uint64) {
	for k, p := range dst {
		if mm[k] != nil {
			*p, _ = v.path(mm[k], from, "the thing")
		}
	}
}

// item compiles an Item: the parts of a thing, each a path into it.
func (v *viewCompiler) item(e ast.Expr, thing atHand) *viewsiface.Item {
	mm := v.members(e, "an item", "title", "subtitle", "summary", "status", "time", "person", "image", "badges")
	out := &viewsiface.Item{}
	v.pathsOf(mm, thing, map[string]*[]uint64{"title": &out.Title, "subtitle": &out.Subtitle, "summary": &out.Summary, "status": &out.Status,
		"time": &out.Time, "person": &out.Person, "image": &out.Image})
	if mm["badges"] != nil {
		out.Badges = v.paths(mm["badges"], thing, "badges")
	}
	return out
}

// collection compiles a Collection. Its paths start at the thing, except the
// key and the remove of a stream, which start at each item
// (sparrow.views.contract), and the query, the filters and the page, which
// start at the call's input and result.
func (v *viewCompiler) collection(e ast.Expr, item atHand) viewsiface.Collection {
	mm := v.members(e, "a collection", "call", "path", "key", "remove", "item", "columns", "layout", "parent", "group", "open", "actions", "add", "query", "filters", "page", "empty")
	var out viewsiface.Collection
	var value atHand
	var me *SparrowMethod
	out.Call, value, me = v.shown(e, mm, item, "a collection")
	value, stream := items(value)
	whole := value
	if mm["path"] != nil {
		out.Path, value = v.path(mm["path"], value, "the value shown")
	}
	thing := value
	if value.set {
		thing = at(elemOf(value.ref))
	}
	from := thing
	if stream {
		from = whole
	}
	var key, remove atHand
	if mm["key"] != nil {
		out.Key, key = v.path(mm["key"], from, "each item")
	}
	if mm["remove"] != nil {
		out.Remove, remove = v.path(mm["remove"], whole, "each item")
	}
	switch {
	case mm["remove"] != nil && !stream:
		v.errorf(mm["remove"], "remove is for the items of a stream, and this collection shows another value")
	case key.set && remove.set && plain(key.ref).String() != plain(remove.ref).String():
		v.errorf(mm["remove"], "remove reaches a %s, and key a %s: both are the key of an entry", plain(remove.ref), plain(key.ref))
	}
	if mm["item"] != nil {
		out.Item = v.item(mm["item"], thing)
	}
	if mm["columns"] != nil {
		out.Columns = v.paths(mm["columns"], thing, "columns")
	}
	if mm["layout"] != nil {
		out.Layout = viewsiface.LayoutList + viewsiface.Layout(v.name(mm["layout"], "a layout", layouts...))
	}
	v.pathsOf(mm, thing, map[string]*[]uint64{"parent": &out.Parent, "group": &out.Group})
	if mm["open"] != nil {
		l := v.link(mm["open"], thing)
		out.Open = &l
	}
	out.Actions = v.body(mm["actions"], thing)
	if mm["add"] != nil {
		f := v.form(mm["add"], atHand{})
		out.Add = &f
	}
	var in, res atHand
	if me != nil {
		in, res = at(me.Input), at(me.Output)
	}
	if mm["query"] != nil {
		out.Query, _ = v.path(mm["query"], in, "the call's input")
	}
	if mm["filters"] != nil {
		if me == nil && out.Call == nil {
			v.errorf(mm["filters"], "a collection with filters has a call, whose input they set")
		}
		out.Filters = v.fields(mm["filters"], in, "filters")
	}
	if mm["page"] != nil {
		pm := v.members(mm["page"], "a page", "token", "next")
		if pm["token"] == nil || pm["next"] == nil {
			v.errorf(mm["page"], "a page has a token and a next")
		} else {
			out.Page = &viewsiface.Paging{}
			out.Page.Token, _ = v.path(pm["token"], in, "the call's input")
			out.Page.Next, _ = v.path(pm["next"], res, "the call's result")
		}
	}
	if mm["empty"] != nil {
		out.Empty = v.text(mm["empty"], "empty")
	}
	return out
}

// record compiles a Record: the thing a call gives, or the item at hand.
func (v *viewCompiler) record(e ast.Expr, item atHand) viewsiface.Record {
	mm := v.members(e, "a record", "call", "path", "item", "groups", "actions")
	var out viewsiface.Record
	var thing atHand
	out.Call, thing, _ = v.shown(e, mm, item, "a record")
	if mm["path"] != nil {
		out.Path, thing = v.path(mm["path"], thing, "the value shown")
	}
	if mm["item"] != nil {
		out.Item = v.item(mm["item"], thing)
	}
	if mm["groups"] != nil {
		out.Groups = []viewsiface.FieldGroup{}
		for _, x := range v.list(mm["groups"], "groups") {
			gm := v.members(x, "a group of fields", "title", "fields")
			var g viewsiface.FieldGroup
			v.texts(gm, map[string]*string{"title": &g.Title})
			if gm["fields"] == nil {
				v.errorf(x, "a group of fields has fields")
			} else {
				g.Fields = v.paths(gm["fields"], thing, "fields")
			}
			out.Groups = append(out.Groups, g)
		}
	}
	out.Actions = v.body(mm["actions"], thing)
	return out
}

// content compiles a Content: a body of text or bytes.
func (v *viewCompiler) content(e ast.Expr, item atHand) viewsiface.Content {
	mm := v.members(e, "a content", "call", "path", "media_type", "actions")
	var out viewsiface.Content
	var value atHand
	out.Call, value, _ = v.shown(e, mm, item, "a content")
	if mm["path"] != nil {
		each, _ := items(value)
		out.Path, _ = v.path(mm["path"], each, "the value shown")
	}
	v.texts(mm, map[string]*string{"media_type": &out.MediaType})
	out.Actions = v.body(mm["actions"], value)
	return out
}

// metric compiles a Metric: one value drawn large.
func (v *viewCompiler) metric(e ast.Expr, item atHand) viewsiface.Metric {
	mm := v.members(e, "a metric", "call", "path", "label", "of")
	var out viewsiface.Metric
	var value atHand
	out.Call, value, _ = v.shown(e, mm, item, "a metric")
	each, _ := items(value)
	v.pathsOf(mm, each, map[string]*[]uint64{"path": &out.Path, "of": &out.Of})
	v.texts(mm, map[string]*string{"label": &out.Label})
	return out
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
