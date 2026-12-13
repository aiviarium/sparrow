package rpc

// Detailed elements (sparrow.views.reactive.detailed_elements): an element of
// a named view that gives the options of an element of sparrow.views in full,
// as a collection with its own call, its entry, sorts, filters and actions, or
// a form in steps that loads what it edits. It is lowered to the value a
// view(…) of std/sparrow writes as a map, built as syntax where the markup
// stands, and that value is compiled by the compiler of views.go: the same
// members, methods, paths and checks, so both spellings mean one thing.
//
// The markup names what the map writes as sources: the item at hand as item,
// a command's result as result, what a form loads as loaded, the view's input
// as input and a value of state by its name. A path is a dotted text, a call
// is written as itself, method(key = value) or method(value) for its whole
// input, and a test as holds(x), a comparison with a literal, not, and and or.

import (
	"reflect"
	"slices"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// detailed compiles one detailed element and the detailed elements in it. The
// item at hand where it stands is the innermost item of the view, by the name
// it has there; a failure's writes, which the map doesn't hold, are compiled
// apart and set on the command they belong to.
func (r *reactive) detailed(n *reactiveNode) viewsiface.Element {
	d := &detail{r: r}
	var item atHand
	if k := len(r.items); k > 0 {
		name := r.items[k-1]
		_, hidden := r.hidden[name]
		if b, ok := r.vars[name]; ok && !hidden && b.src.Tag == viewsiface.SourceItem && len(b.src.Item) == 0 {
			d.item, item = name, b.typ
		}
	}
	was := r.failed
	r.failed = false
	root := d.element(n)
	bad := r.failed || root == nil
	r.failed = r.failed || was
	if bad {
		// What the markup says is wrong is reported; what the map would
		// then say of it is no news.
		return viewsiface.Element{}
	}
	detailPlace(root)
	el := r.viewCompiler.element(ast.MapExpr{N: root}, item)
	for _, f := range d.failures {
		if cmd, ok := detailLocate(reflect.ValueOf(&el).Elem(), f.at); ok {
			cmd.FieldByName("Failure").Set(reflect.ValueOf(f.writes))
		}
	}
	return el
}

// detail lowers a detailed element.
type detail struct {
	r        *reactive
	item     string // the name of the item at hand here, "" where there is none
	at       []any  // where the value lowered stands in the element: members by name, entries of lists by index
	failures []detailFailure
}

// detailFailure is the writes of a command's <failure>, and where the command
// stands in the element.
type detailFailure struct {
	at     []any
	writes []viewsiface.Write
}

// with lowers what fn does with the item at hand named name.
func (d *detail) with(name string, fn func()) {
	saved := d.item
	d.item = name
	fn()
	d.item = saved
}

// under lowers what fn does at a place within the value being lowered.
func (d *detail) under(steps []any, fn func()) {
	k := len(d.at)
	d.at = append(d.at, steps...)
	fn()
	d.at = d.at[:k]
}

var (
	detailElement    = reflect.TypeFor[viewsiface.Element]()
	detailElements   = reflect.TypeFor[[]viewsiface.Element]()
	detailLink       = reflect.TypeFor[viewsiface.ViewLink]()
	detailForm       = reflect.TypeFor[viewsiface.Form]()
	detailCollection = reflect.TypeFor[viewsiface.Collection]()
	detailFieldList  = reflect.TypeFor[[]viewsiface.FormField]()
	detailWrite      = reflect.TypeFor[viewsiface.Write]()
)

// detailVariants are the elements whose markup has another name than their
// variant: a button is an action, an open a link and a value a show.
var detailVariants = map[string]string{"button": "action", "open": "link", "value": "show"}

// detailRebinds are the places of an element where the item at hand is
// another, by the name the markup gives it: the thing of a collection, record
// or content, and the entry a display repeats its elements for.
var detailRebinds = map[reflect.Type]map[string]string{
	detailCollection:                      {"open": "item", "actions": "item", "bulk": "item", "each": "item", "group_actions": "item"},
	reflect.TypeFor[viewsiface.Record]():  {"actions": "item"},
	reflect.TypeFor[viewsiface.Content](): {"actions": "item"},
	reflect.TypeFor[viewsiface.Display](): {"each": "item"},
}

// detailItems are the names the item at hand has in a detailed element.
var detailItems = map[string]bool{"item": true, "result": true, "loaded": true}

// detailInline are the structs of the model written as attributes, never as
// elements of their own.
var detailInline = map[reflect.Type]bool{
	reflect.TypeFor[viewsiface.Call]():       true,
	reflect.TypeFor[viewsiface.Condition]():  true,
	reflect.TypeFor[viewsiface.Comparison](): true,
	reflect.TypeFor[viewsiface.Source]():     true,
	reflect.TypeFor[viewsiface.Literal]():    true,
	reflect.TypeFor[viewsiface.StateRef]():   true,
	reflect.TypeFor[viewsiface.ViewInput]():  true,
	reflect.TypeFor[viewsiface.Assign]():     true,
	reflect.TypeFor[viewsiface.Write]():      true,
	reflect.TypeFor[viewsiface.Argument]():   true,
	reflect.TypeFor[viewsiface.Expression](): true,
	reflect.TypeFor[viewsiface.Read]():       true,
	detailElement:                            true,
}

// detailUnmapped reports a member the map of a view doesn't write: the parts
// of a text, the computed values and arguments of the reactive model, and a
// command's failure, which detailed lowers itself.
func detailUnmapped(name string, f reflect.Type) bool {
	switch f {
	case reflect.TypeFor[[]viewsiface.Source](), reflect.TypeFor[[]viewsiface.Argument](),
		reflect.TypeFor[*viewsiface.Expression](), reflect.TypeFor[[]viewsiface.Read]():
		return true
	}
	return name == "failure" && f == reflect.SliceOf(detailWrite)
}

// --- elements ---

// element lowers an element: text, or {variant = {…}}.
func (d *detail) element(c *reactiveNode) *syntax.Node {
	s := synOf(c.At)
	if c.Kind == "" {
		text, ok := d.markdown(c)
		if !ok {
			return nil
		}
		return s.object(detailEntry{name: "text", value: s.str(text)})
	}
	name := c.Kind
	if v, ok := detailVariants[name]; ok {
		name = v
	} else {
		for markup, variant := range detailVariants {
			if name == variant {
				d.r.errorAt(c.At, "<%s> is written <%s>", name, markup)
				return nil
			}
		}
	}
	var t reflect.Type
	for _, m := range membersOf(detailElement) {
		if m.name == name {
			t = detailElement.FieldByIndex(m.index).Type
		}
	}
	if t == nil {
		d.r.errorAt(c.At, "<%s> isn't an element a detailed element holds", c.Kind)
		return nil
	}
	var body *syntax.Node
	d.under([]any{name}, func() { body = d.object(c, t) })
	if body == nil {
		return nil
	}
	return s.object(detailEntry{name: name, value: body})
}

// markdown is the Markdown of a text, which in a detailed element has no
// inserts: the map of a view writes text as it is.
func (d *detail) markdown(c *reactiveNode) (string, bool) {
	var b strings.Builder
	for _, p := range c.Text {
		if p.Insert != nil {
			d.r.errorAt(p.Insert.N, "the text of a detailed element is Markdown without inserts: write this text in a plain element, or show the value with <value>")
			return "", false
		}
		b.WriteString(p.Markdown)
	}
	return b.String(), true
}

// --- structs ---

// detailObj is a struct of the model being lowered from a node.
type detailObj struct {
	d       *detail
	n       *reactiveNode
	t       reflect.Type
	ms      []viewMember
	entries []detailEntry
	items   map[string][]*syntax.Node // the entries of the members that are lists
	call    *reactiveAttr             // the call, as call, method or of
	input   *reactiveAttr             // a link's whole input
	typ     *reactiveAttr             // the type of a link's input
	sel     *reactiveAttr             // a collection's selection
	many    *reactiveAttr             // whether it selects several
	binds   []*reactiveNode           // the <bind>s of its call or its link's input
	success bool
}

// detailEntry is a member of a map, a list where its entries are in items.
type detailEntry struct {
	name  string
	value *syntax.Node
	list  bool
}

// object lowers a node to the map of a struct of type t: its attributes, its
// id and @display, and its content.
func (d *detail) object(n *reactiveNode, t reflect.Type) *syntax.Node {
	o := &detailObj{d: d, n: n, t: t, ms: membersOf(t), items: map[string][]*syntax.Node{}}
	for _, a := range n.Attrs {
		o.attr(a)
	}
	if n.ID != "" {
		site := n.IDAt
		if site == nil {
			site = n.At
		}
		if o.has("id") {
			o.put("id", synOf(site).str(n.ID), site)
		} else {
			d.r.errorAt(site, "<%s> has no id", n.Kind)
		}
	}
	for _, a := range n.Notes {
		if a.Name != "display" || a.Value == nil {
			continue
		}
		for _, name := range []string{"title", "label"} {
			if o.has(name) && !o.set(name) {
				o.put(name, a.Value.Syntax(), a.At)
				break
			}
		}
	}
	for _, a := range n.Pos {
		d.r.errorAt(a.At, "<%s> takes its attributes by name", n.Kind)
	}
	for _, c := range n.Body {
		o.child(c)
	}
	o.finish()
	return synOf(n.At).object(o.entries...)
}

func (o *detailObj) member(name string) (viewMember, bool) {
	i := slices.IndexFunc(o.ms, func(m viewMember) bool { return m.name == name })
	if i < 0 {
		return viewMember{}, false
	}
	return o.ms[i], true
}

func (o *detailObj) has(name string) bool {
	_, ok := o.member(name)
	return ok
}

// field is the Go type of the member name.
func (o *detailObj) field(name string) (reflect.Type, bool) {
	m, ok := o.member(name)
	if !ok {
		return nil, false
	}
	return o.t.FieldByIndex(m.index).Type, true
}

func (o *detailObj) set(name string) bool {
	return slices.ContainsFunc(o.entries, func(e detailEntry) bool { return e.name == name })
}

// put writes a member once.
func (o *detailObj) put(name string, v *syntax.Node, site *syntax.Node) {
	if v == nil {
		return
	}
	if site == nil {
		site = o.n.At
	}
	if o.set(name) {
		o.d.r.errorAt(site, "<%s> gives its %s twice", o.n.Kind, name)
		return
	}
	o.entries = append(o.entries, detailEntry{name: name, value: v})
}

// add appends an entry to the list a member holds.
func (o *detailObj) add(name string, v *syntax.Node, site *syntax.Node) {
	if v == nil {
		return
	}
	i := slices.IndexFunc(o.entries, func(e detailEntry) bool { return e.name == name })
	switch {
	case i < 0:
		o.entries = append(o.entries, detailEntry{name: name, list: true})
	case !o.entries[i].list:
		o.d.r.errorAt(site, "<%s> gives its %s twice", o.n.Kind, name)
		return
	}
	o.items[name] = append(o.items[name], v)
}

// command reports whether the struct is a command: an action or a form.
func (o *detailObj) command() bool {
	_, ok := o.t.FieldByName("Command")
	return ok
}

// body is the member that holds the elements written directly inside, "" for
// none.
func (o *detailObj) body() string {
	for _, name := range []string{"body", "items"} {
		if f, ok := o.field(name); ok && f == detailElements {
			return name
		}
	}
	return ""
}

// alias is the member an attribute names: field for a path, bind for the
// state an entry writes, and searchable for search.
func (o *detailObj) alias(name string) string {
	switch {
	case o.has(name):
	case name == "field" && o.has("path"):
		return "path"
	case name == "bind" && o.has("state"):
		return "state"
	case name == "searchable" && o.has("search"):
		return "search"
	}
	return name
}

// attr lowers an attribute.
func (o *detailObj) attr(a reactiveAttr) {
	d := o.d
	name := o.alias(a.Name)
	switch {
	case (name == "call" || name == "method" && !o.has("method")) && o.has("call"):
		o.setCall(a)
	case name == "of" && !o.has("of") && o.has("call") && o.has("from"):
		if _, isCall := a.Value.(ast.CallExpr); isCall {
			o.setCall(a)
		} else if a.Value == nil {
			d.r.errorAt(a.At, "of of <%s> is written as a value", o.n.Kind)
		} else {
			o.put("from", d.source(a.Value), a.At)
		}
	case o.t == detailLink && (name == "input" || name == "type"):
		if a.Value == nil {
			d.r.errorAt(a.At, "%s of <%s> is written as a value", a.Name, o.n.Kind)
		} else if name == "input" {
			o.input = &a
		} else {
			o.typ = &a
		}
	case o.t == detailCollection && name == "select":
		o.sel = &a
	case o.t == detailCollection && name == "many":
		o.many = &a
	default:
		f, ok := o.field(name)
		if !ok {
			d.r.errorAt(a.At, "<%s> has no attribute %s", o.n.Kind, a.Name)
			return
		}
		o.put(name, d.value(name, f, o.n, a), a.At)
	}
}

func (o *detailObj) setCall(a reactiveAttr) {
	switch {
	case a.Value == nil:
		o.d.r.errorAt(a.At, "%s of <%s> is written as a call: %s={method(…)}", a.Name, o.n.Kind, a.Name)
	case o.call != nil:
		o.d.r.errorAt(a.At, "<%s> makes one call", o.n.Kind)
	default:
		o.call = &a
	}
}

// child lowers a node of the content.
func (o *detailObj) child(c *reactiveNode) {
	d := o.d
	switch {
	case c.Kind == "":
		o.text(c)
	case c.Kind == "bind" && (o.has("call") || o.t == detailLink):
		o.binds = append(o.binds, c)
	case c.Kind == "success" && o.command():
		o.succeed(c)
	case c.Kind == "failure" && o.command():
		o.fail(c)
	case c.Kind == "input" && o.fields():
		i := len(o.items["fields"])
		d.under([]any{"fields", i}, func() { o.add("fields", d.object(c, detailFieldList.Elem()), c.At) })
	case c.Kind == "initial" && o.t == detailForm:
		d.r.only(c, 0, "field", "value")
		d.with("loaded", func() { o.add("initial", d.assign(c), c.At) })
	default:
		body := o.body()
		// An inline <open> draws its view where it stands: in a card it is
		// content, not the view the card leads to.
		if name, ok := o.childMember(c.Kind); ok && (body == "" || !detailInlineLink(c)) {
			o.nested(name, c)
			return
		}
		if body != "" {
			i := len(o.items[body])
			d.under([]any{body, i}, func() { o.add(body, d.element(c), c.At) })
			return
		}
		d.r.errorAt(c.At, "<%s> holds no <%s>", o.n.Kind, c.Kind)
	}
}

// fields reports whether <input>s inside are the entries of a form.
func (o *detailObj) fields() bool {
	f, ok := o.field("fields")
	return ok && f == detailFieldList
}

// text lowers text inside: an element of a body, a form's summary, a label,
// or a text's or a notice's text.
func (o *detailObj) text(c *reactiveNode) {
	d := o.d
	if body := o.body(); body != "" {
		i := len(o.items[body])
		d.under([]any{body, i}, func() { o.add(body, d.element(c), c.At) })
		return
	}
	text, ok := d.markdown(c)
	if !ok {
		return
	}
	for _, name := range []string{"summary", "label", "text"} {
		if name == "summary" && o.t != detailForm || !o.has(name) {
			continue
		}
		o.put(name, synOf(c.At).str(text), c.At)
		return
	}
	d.r.errorAt(c.At, "<%s> holds no text", o.n.Kind)
}

// childMember is the member a node inside writes: a list of elements by its
// name, as <actions>, or a struct by its name, or an entry of a list of them
// by its name without the s, as <sort>, <filter> and <tab>. An <entry> is a
// thing's item.
func (o *detailObj) childMember(kind string) (string, bool) {
	if kind == "entry" {
		kind = "item"
	}
	for _, name := range []string{kind, kind + "s"} {
		f, ok := o.field(name)
		if !ok {
			continue
		}
		switch {
		case f == detailElements:
			if name == kind {
				return name, true
			}
		case f.Kind() == reflect.Slice, f.Kind() == reflect.Pointer:
			if detailNested(f.Elem()) {
				return name, true
			}
		case detailNested(f):
			return name, true
		}
	}
	return "", false
}

// detailInlineLink reports whether a node is an <open present="inline">.
func detailInlineLink(c *reactiveNode) bool {
	if c.Kind != "open" || c.attr("present") == nil {
		return false
	}
	v, ok := resolve.StringValue(c.attr("present").Syntax())
	return ok && v == "inline"
}

func detailNested(t reflect.Type) bool { return t.Kind() == reflect.Struct && !detailInline[t] }

// nested lowers a node inside that writes the member name.
func (o *detailObj) nested(name string, c *reactiveNode) {
	d := o.d
	f, _ := o.field(name)
	run := func(fn func()) { fn() }
	if item, ok := detailRebinds[o.t][name]; ok {
		run = func(fn func()) { d.with(item, fn) }
	}
	switch {
	case f == detailElements:
		d.r.only(c, 0)
		run(func() {
			for _, x := range c.Body {
				i := len(o.items[name])
				d.under([]any{name, i}, func() { o.add(name, d.element(x), x.At) })
			}
		})
		if len(c.Body) == 0 && !o.set(name) {
			o.entries = append(o.entries, detailEntry{name: name, list: true})
		}
	case f.Kind() == reflect.Slice:
		i := len(o.items[name])
		run(func() { d.under([]any{name, i}, func() { o.add(name, d.object(c, f.Elem()), c.At) }) })
	default:
		t := f
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		run(func() { d.under([]any{name}, func() { o.put(name, d.object(c, t), c.At) }) })
	}
}

// finish lowers what the attributes and the content give together: the call
// with its binds, a link's input, a collection's selection, the lists, and
// the empty body of an element that holds nothing.
func (o *detailObj) finish() {
	d := o.d
	s := synOf(o.n.At)
	switch {
	case o.t == detailLink:
		o.linkInput()
	case o.call != nil:
		o.put("call", d.call(o.call.Value, o.binds), o.call.At)
	case len(o.binds) > 0:
		d.r.errorAt(o.binds[0].At, "<bind> sets a part of the input of the call <%s> makes: give it one with call={method(…)}", o.n.Kind)
	}
	if o.sel != nil {
		o.selection(*o.sel)
	} else if o.many != nil {
		d.r.errorAt(o.many.At, "many goes with select={name}: the state the collection chooses into")
	}
	for i, e := range o.entries {
		if e.list {
			o.entries[i].value = s.list(o.items[e.name]...)
		}
	}
	for _, m := range o.ms {
		if f, _ := o.field(m.name); m.req && f == detailElements && !o.set(m.name) {
			o.entries = append(o.entries, detailEntry{name: m.name, value: s.list()})
		}
	}
}

// linkInput lowers the input of a link: the whole of it from input={…}, and
// its parts from its <bind>s, of the type given or else of the view it opens.
func (o *detailObj) linkInput() {
	d := o.d
	if o.input == nil && len(o.binds) == 0 {
		if o.typ != nil {
			d.r.errorAt(o.typ.At, "type goes with the input of <open>: input={…} or <bind>")
		}
		return
	}
	site := o.n.At
	if o.input != nil {
		site = o.input.At
	}
	s := synOf(site)
	var set []*syntax.Node
	if o.input != nil {
		set = append(set, s.object(detailEntry{name: "to", value: s.list()}, detailEntry{name: "from", value: d.source(o.input.Value)}))
	}
	for _, b := range o.binds {
		set = append(set, d.assign(b))
	}
	var es []detailEntry
	switch {
	case o.typ != nil:
		es = append(es, detailEntry{name: "type", value: o.typ.Value.Syntax()})
	case !o.n.has("facet") && !o.n.has("url"):
		view := ""
		if e := o.n.attr("view"); e != nil {
			view, _ = resolve.StringValue(e.Syntax())
		}
		if typ := d.inputType(view); typ != "" {
			es = append(es, detailEntry{name: "type", value: s.name(strings.Split(typ, ".")...)})
		}
	}
	es = append(es, detailEntry{name: "set", value: s.list(set...)})
	o.put("input", s.object(es...), site)
}

// inputType is the type of the input of the facet's view name, as written,
// "" where it takes none or there is no such view, which the compiler
// reports.
func (d *detail) inputType(view string) string {
	for _, st := range d.r.f.views {
		if viewName(st) != view {
			continue
		}
		var e ast.Expr
		if isReactive(st) {
			e = st.Args.Get(-1, "input")
		} else if mp, ok := st.Args.Get(1, "value").(ast.MapExpr); ok {
			for _, en := range mp.MapEntries() {
				if resolve.PathText(en.Path().N) == "input" {
					e = en.Expr()
				}
			}
		}
		return bind.Text(e)
	}
	return ""
}

// selection lowers select={name} and many: the state a collection chooses
// into.
func (o *detailObj) selection(a reactiveAttr) {
	d := o.d
	if a.Value == nil {
		d.r.errorAt(a.At, "select of <%s> names the state it chooses into: select={name}", o.n.Kind)
		return
	}
	if _, isMap := a.Value.(ast.MapExpr); isMap {
		if o.many != nil {
			d.r.errorAt(o.many.At, "many goes with select={name}: the state the collection chooses into")
		}
		o.put("select", a.Value.Syntax(), a.At)
		return
	}
	name, ok := d.stateName(a.Value)
	if !ok {
		d.r.errorAt(a.At, "select of <%s> names a value of state: select={name}", o.n.Kind)
		return
	}
	s := synOf(a.At)
	es := []detailEntry{{name: "state", value: s.str(name)}}
	if o.many != nil {
		es = append(es, detailEntry{name: "many", value: d.value("many", reflect.TypeFor[bool](), o.n, *o.many)})
	}
	o.put("select", s.object(es...), a.At)
}

// stateName is the value of state an expression names whole, by its name or
// as text.
func (d *detail) stateName(e ast.Expr) (string, bool) {
	if v, ok := resolve.StringValue(e.Syntax()); ok {
		return v, v != ""
	}
	segs, ok := detailSegs(e)
	if !ok || len(segs) != 1 {
		return "", false
	}
	return segs[0], true
}

// --- commands ---

// succeed lowers a command's <success>: the writes it applies, the reads it
// refreshes, the view it opens and how it shows the result, which it has at
// hand as result, or the name as gives.
func (o *detailObj) succeed(c *reactiveNode) {
	d := o.d
	if o.success {
		d.r.errorAt(c.At, "<%s> has one <success>", o.n.Kind)
		return
	}
	o.success = true
	d.r.only(c, 0, "as")
	name := "result"
	if e := c.attr("as"); e != nil {
		name = d.r.text(e, "as")
	}
	d.with(name, func() {
		for _, y := range c.Body {
			switch y.Kind {
			case "set":
				o.add("write", d.write(y), y.At)
			case "refresh":
				if !o.has("refresh") {
					d.r.errorAt(y.At, "<%s> refreshes no read", o.n.Kind)
					continue
				}
				o.add("refresh", d.refresh(y), y.At)
			case "open":
				d.under([]any{"then"}, func() { o.put("then", d.object(y, detailLink), y.At) })
			case "result":
				d.under([]any{"result"}, func() { o.put("result", d.object(y, reflect.TypeFor[viewsiface.Display]()), y.At) })
			case "value":
				o.put("result", d.shown(y, name), y.At)
			case "":
				d.r.errorAt(y.At, "<success> holds <set>, <refresh>, <open>, <result> and <value>, not text")
			default:
				d.r.errorAt(y.At, "<success> holds <set>, <refresh>, <open>, <result> and <value>")
			}
		}
	})
}

// fail compiles the writes of a command's <failure>, which have no item at
// hand, and keeps them for the command where it stands.
func (o *detailObj) fail(c *reactiveNode) {
	d := o.d
	if f, ok := o.field("failure"); !ok || f != reflect.SliceOf(detailWrite) {
		d.r.errorAt(c.At, "<%s> has no <failure>", o.n.Kind)
		return
	}
	if slices.ContainsFunc(d.failures, func(f detailFailure) bool { return slices.Equal(f.at, d.at) }) {
		d.r.errorAt(c.At, "<%s> has one <failure>", o.n.Kind)
		return
	}
	d.r.only(c, 0)
	writes := []viewsiface.Write{}
	d.with("", func() {
		for _, y := range c.Body {
			if y.Kind != "set" {
				d.r.errorAt(y.At, "<failure> holds <set>")
				continue
			}
			w := d.write(y)
			if w == nil {
				continue
			}
			detailPlace(w)
			var out viewsiface.Write
			v := d.r.viewCompiler
			wm := v.fill(ast.MapExpr{N: w}, &out, scope{}, "from")
			if f := wm["from"]; f != nil {
				src, t := v.source(f, atHand{})
				out.From = &src
				v.holds(f, out.State, t, "the value written")
			}
			writes = append(writes, out)
		}
	})
	d.failures = append(d.failures, detailFailure{at: slices.Clone(d.at), writes: writes})
}

// write lowers <set target={name} value={…}/>: a write of a value of state,
// unset where it has no value or the value is null.
func (d *detail) write(y *reactiveNode) *syntax.Node {
	d.r.only(y, 0, "target", "value")
	s := synOf(y.At)
	te := y.attr("target")
	if te == nil {
		d.r.errorAt(y.At, "<set> names the state it writes: target={name}")
		return nil
	}
	name, ok := d.stateName(te)
	if !ok {
		d.r.errorAt(te.Syntax(), "<set> writes a value of state whole: target={name}")
		return nil
	}
	es := []detailEntry{{name: "state", value: synOf(te.Syntax()).str(name)}}
	if v := y.attr("value"); v != nil && !detailNull(v) {
		src := d.source(v)
		if src == nil {
			return nil
		}
		es = append(es, detailEntry{name: "from", value: src})
	}
	return s.object(es...)
}

// refresh lowers <refresh source={name}/>: a read of the view, by its name.
func (d *detail) refresh(y *reactiveNode) *syntax.Node {
	d.r.only(y, 0, "source")
	e := y.attr("source")
	if e == nil {
		d.r.errorAt(y.At, "<refresh> names the read it refreshes: <refresh source={name}/>")
		return nil
	}
	segs, ok := detailSegs(e)
	if !ok || len(segs) != 1 {
		d.r.errorAt(e.Syntax(), "<refresh> names a read of the view, whole")
		return nil
	}
	b, ok := d.r.lookup(e.Syntax(), segs[0])
	if !ok {
		return nil
	}
	if b.src.Tag != viewsiface.SourceRead {
		d.r.errorAt(e.Syntax(), "<refresh> names a read of the view, and %s isn't one", segs[0])
		return nil
	}
	return synOf(e.Syntax()).str(segs[0])
}

// shown lowers the <value of={result.…}/> of a success: the part of the
// result shown.
func (d *detail) shown(y *reactiveNode, result string) *syntax.Node {
	d.r.only(y, 0, "of")
	e := y.attr("of")
	if e == nil {
		d.r.errorAt(y.At, "<value> names what it shows: <value of={%s.…}/>", result)
		return nil
	}
	segs, ok := detailSegs(e)
	if !ok || segs[0] != result {
		d.r.errorAt(e.Syntax(), "a <value> in <success> shows a part of the result: of={%s.…}", result)
		return nil
	}
	s := synOf(e.Syntax())
	if len(segs) == 1 {
		return s.object()
	}
	return s.object(detailEntry{name: "path", value: s.names(segs[1:])})
}

// assign lowers a <bind field="…" value={…}/> or an <initial>: the part of
// an input its field names, set from a value.
func (d *detail) assign(b *reactiveNode) *syntax.Node {
	if b.Kind == "bind" {
		d.r.only(b, 0, "field", "value")
	}
	f, v := b.attr("field"), b.attr("value")
	if f == nil || v == nil {
		d.r.errorAt(b.At, "<%s> sets a field to a value: <%s field=\"…\" value={…}/>", b.Kind, b.Kind)
		return nil
	}
	src := d.source(v)
	if src == nil {
		return nil
	}
	s := synOf(b.At)
	return s.object(detailEntry{name: "to", value: d.path(f)}, detailEntry{name: "from", value: src})
}

// --- values ---

// value lowers the value of an attribute as the member name of Go type f
// reads it.
func (d *detail) value(name string, f reflect.Type, n *reactiveNode, a reactiveAttr) *syntax.Node {
	s := synOf(a.At)
	if a.Flag {
		if f.Kind() == reflect.Bool {
			return s.yes()
		}
		d.r.errorAt(a.At, "%s of <%s> has a value", a.Name, n.Kind)
		return nil
	}
	if a.Value == nil {
		d.r.errorAt(a.At, "%s of <%s> is written as a value", a.Name, n.Kind)
		return nil
	}
	e := a.Value
	if f.Kind() == reflect.Uint64 && enumValues()[f.Name()] != nil {
		if v, ok := resolve.StringValue(e.Syntax()); ok {
			return synOf(e.Syntax()).name(v)
		}
		return e.Syntax()
	}
	switch {
	case detailUnmapped(name, f):
		d.r.errorAt(a.At, "%s of <%s> isn't written in a detailed element", a.Name, n.Kind)
		return nil
	case f == detailElements:
		d.r.errorAt(a.At, "%s of <%s> holds elements: write them inside it, as <%s>…</%s>", a.Name, n.Kind, name, name)
		return nil
	}
	switch f {
	case reflect.TypeFor[string]():
		// A value of state is named by its name, as state={tab}.
		if segs, ok := detailSegs(e); ok && len(segs) == 1 {
			if _, isState := d.r.state[segs[0]]; isState {
				return synOf(e.Syntax()).str(segs[0])
			}
		}
	case reflect.TypeFor[[]uint64]():
		return d.path(e)
	case reflect.TypeFor[[][]uint64]():
		return d.paths(e)
	case reflect.TypeFor[viewsiface.Source](), reflect.TypeFor[*viewsiface.Source]():
		return d.source(e)
	case reflect.TypeFor[*viewsiface.Condition]():
		return d.cond(e)
	case reflect.TypeFor[*viewsiface.Call]():
		return d.call(e, nil)
	}
	return e.Syntax()
}

// path lowers a path: "a.b" as [a, b], "" as []. A list is written as the
// map writes it, as the field tags of parameters.
func (d *detail) path(e ast.Expr) *syntax.Node {
	s := synOf(e.Syntax())
	if v, ok := resolve.StringValue(e.Syntax()); ok {
		if v == "" {
			return s.list()
		}
		return s.names(strings.Split(v, "."))
	}
	if segs, ok := detailSegs(e); ok {
		return s.names(segs)
	}
	return e.Syntax()
}

// paths lowers a list of paths, each as path does.
func (d *detail) paths(e ast.Expr) *syntax.Node {
	a, ok := e.(ast.ArrayExpr)
	if !ok {
		return e.Syntax()
	}
	var out []*syntax.Node
	for _, x := range a.Exprs() {
		out = append(out, d.path(x))
	}
	return synOf(e.Syntax()).list(out...)
}

// call lowers a call: method(key = value, …), or method(value) for its whole
// input, with the parts its <bind>s set after.
func (d *detail) call(e ast.Expr, binds []*reactiveNode) *syntax.Node {
	s := synOf(e.Syntax())
	var method *syntax.Node
	var set []*syntax.Node
	switch x := e.(type) {
	case ast.StringLit:
		if v, ok := resolve.StringValue(x.N); ok && v != "" {
			method = s.name(strings.Split(v, ".")...)
		}
	case ast.PathExpr, ast.FieldExpr:
		method = d.methodName(e)
	case ast.CallExpr:
		method = d.methodName(x.Callee())
		if x.Flags().N != nil {
			d.r.errorAt(x.Flags().N, "a call in a detailed element takes arguments, not flags")
			return nil
		}
		whole := false
		if x.Args().N != nil {
			for _, a := range x.Args().Args() {
				var to *syntax.Node
				var v ast.Expr
				switch a := a.(type) {
				case ast.PositionalArg:
					if whole {
						d.r.errorAt(a.N, "a call takes one value for its whole input: name the others, as method(key = value)")
						return nil
					}
					whole, to, v = true, synOf(a.N).list(), a.Expr()
				case ast.NamedArg:
					if a.Ident() == nil {
						continue
					}
					to, v = synOf(a.N).names([]string{a.Ident().Text}), a.Expr()
				}
				if v == nil {
					continue
				}
				from := d.source(v)
				if from == nil {
					return nil
				}
				set = append(set, synOf(a.Syntax()).object(detailEntry{name: "to", value: to}, detailEntry{name: "from", value: from}))
			}
		}
	default:
		// Other expressions cannot name a method.
	}
	if method == nil {
		d.r.errorAt(e.Syntax(), "a call is written as method(key = value, …), or as the method's name")
		return nil
	}
	for _, b := range binds {
		a := d.assign(b)
		if a == nil {
			return nil
		}
		set = append(set, a)
	}
	es := []detailEntry{{name: "method", value: method}}
	if len(set) > 0 {
		es = append(es, detailEntry{name: "set", value: s.list(set...)})
	}
	return s.object(es...)
}

// methodName is the method a call names, as the map writes it.
func (d *detail) methodName(e ast.Expr) *syntax.Node {
	if p, ok := e.(ast.PathExpr); ok {
		return p.N
	}
	if segs, ok := detailSegs(e); ok {
		return synOf(e.Syntax()).name(segs...)
	}
	return nil
}

// source lowers a value: a literal as itself, and a name with the members
// after it as the item at hand, the input or a value of state.
func (d *detail) source(e ast.Expr) *syntax.Node {
	e = detailUnparen(e)
	if detailLiteral(e) {
		return e.Syntax()
	}
	if segs, ok := detailSegs(e); ok {
		return d.named(e.Syntax(), segs)
	}
	d.r.errorAt(e.Syntax(), "a detailed element draws a value from the item at hand, the input or the state, or writes a literal: compute this one in a plain element")
	return nil
}

// named lowers a name and the members after it.
func (d *detail) named(site *syntax.Node, segs []string) *syntax.Node {
	s := synOf(site)
	head, rest := segs[0], segs[1:]
	if head == d.item && head != "" {
		return s.object(detailEntry{name: "item", value: s.names(rest)})
	}
	notHere := func() *syntax.Node {
		if d.item == "" {
			d.r.errorAt(site, "%s isn't at hand here: this place has no item at hand", head)
		} else {
			d.r.errorAt(site, "%s isn't at hand here: the item at hand is %s", head, d.item)
		}
		return nil
	}
	if detailItems[head] && !d.r.has(head) {
		return notHere()
	}
	if head == "null" && !d.r.has(head) {
		d.r.errorAt(site, "null is no value: a write without one unsets the state, and a test compares with it")
		return nil
	}
	b, ok := d.r.lookup(site, head)
	if !ok {
		return nil
	}
	switch b.src.Tag {
	case viewsiface.SourceState:
		es := []detailEntry{{name: "name", value: s.str(head)}}
		if len(rest) > 0 {
			es = append(es, detailEntry{name: "path", value: s.names(rest)})
		}
		return s.object(detailEntry{name: "state", value: s.object(es...)})
	case viewsiface.SourceInput:
		return s.object(detailEntry{name: "input", value: s.names(rest)})
	case viewsiface.SourceItem:
		return notHere()
	}
	d.r.errorAt(site, "%s is a read or a derived value, and a detailed element draws from the item at hand, the input and the state: use it in a plain element", head)
	return nil
}

// --- conditions ---

// cond lowers a test: holds(x), a comparison of a value with a literal or
// null, not, and, or, or a Bool value, which is compared with true.
func (d *detail) cond(e ast.Expr) *syntax.Node {
	s := synOf(e.Syntax())
	switch x := e.(type) {
	case ast.ParenExpr:
		return d.cond(x.Expr())
	case ast.UnaryExpr:
		if x.KwNot() != nil {
			c := d.cond(x.Expr())
			if c == nil {
				return nil
			}
			return s.object(detailEntry{name: "not", value: c})
		}
	case ast.CallExpr:
		if p, ok := x.Callee().(ast.PathExpr); ok && resolve.PathText(p.Path().N) == "holds" {
			var args []ast.Arg
			if x.Args().N != nil {
				args = x.Args().Args()
			}
			if a, ok := detailOne(args); ok {
				return detailOr(d.source(a), func(src *syntax.Node) *syntax.Node {
					return s.object(detailEntry{name: "holds", value: src})
				})
			}
			d.r.errorAt(x.N, "holds takes one value: holds(x)")
			return nil
		}
	case ast.BinaryExpr:
		switch op := detailOp(x.N); op {
		case syntax.KwAnd, syntax.KwOr:
			var cs []*syntax.Node
			for _, y := range detailChain(x, op) {
				c := d.cond(y)
				if c == nil {
					return nil
				}
				cs = append(cs, c)
			}
			key := "all"
			if op == syntax.KwOr {
				key = "any"
			}
			return s.object(detailEntry{name: key, value: s.list(cs...)})
		case syntax.EqEq, syntax.NotEq, syntax.Lt, syntax.LtEq, syntax.Gt, syntax.GtEq:
			return d.compare(x, op)
		}
	case ast.PathExpr, ast.FieldExpr:
		return detailOr(d.source(e), func(src *syntax.Node) *syntax.Node {
			return s.object(detailEntry{name: "compare", value: s.object(
				detailEntry{name: "source", value: src}, detailEntry{name: "value", value: s.yes()})})
		})
	default:
		// Report unsupported tests below.
	}
	d.r.errorAt(e.Syntax(), "a test of a detailed element is holds(x), a comparison of a value with a literal or null, not, and, or, or a Bool value")
	return nil
}

// compare lowers a comparison: with null, whether the value holds one; with
// a literal, on either side, how the value compares with it.
func (d *detail) compare(x ast.BinaryExpr, op syntax.Kind) *syntax.Node {
	s := synOf(x.N)
	l, r := detailUnparen(x.Lhs()), detailUnparen(x.Rhs())
	if l == nil || r == nil {
		d.r.errorAt(x.N, "a comparison has a value on each side")
		return nil
	}
	if detailNull(l) || detailNull(r) {
		v := l
		if detailNull(l) {
			v = r
		}
		src := d.source(v)
		if src == nil {
			return nil
		}
		holds := s.object(detailEntry{name: "holds", value: src})
		switch op {
		case syntax.NotEq:
			return holds
		case syntax.EqEq:
			return s.object(detailEntry{name: "not", value: holds})
		}
		d.r.errorAt(x.N, "a value is compared with null by == or !=")
		return nil
	}
	if detailLiteral(l) && !detailLiteral(r) {
		l, r, op = r, l, detailFlipped[op]
	}
	if !detailLiteral(r) {
		d.r.errorAt(x.N, "a comparison of a detailed element compares a value with a literal")
		return nil
	}
	src := d.source(l)
	if src == nil {
		return nil
	}
	cmp := func(o viewsiface.CompareOp) *syntax.Node {
		es := []detailEntry{{name: "source", value: src}}
		if o != 0 {
			es = append(es, detailEntry{name: "op", value: s.name(detailCompareName(o))})
		}
		es = append(es, detailEntry{name: "value", value: r.Syntax()})
		return s.object(detailEntry{name: "compare", value: s.object(es...)})
	}
	not := func(c *syntax.Node) *syntax.Node { return s.object(detailEntry{name: "not", value: c}) }
	switch op {
	case syntax.NotEq:
		return not(cmp(0))
	case syntax.Lt:
		return cmp(viewsiface.OpLess)
	case syntax.Gt:
		return cmp(viewsiface.OpGreater)
	case syntax.LtEq:
		return not(cmp(viewsiface.OpGreater))
	case syntax.GtEq:
		return not(cmp(viewsiface.OpLess))
	}
	return cmp(0)
}

// detailFlipped is a comparison with its sides swapped.
var detailFlipped = map[syntax.Kind]syntax.Kind{
	syntax.EqEq: syntax.EqEq, syntax.NotEq: syntax.NotEq,
	syntax.Lt: syntax.Gt, syntax.Gt: syntax.Lt, syntax.LtEq: syntax.GtEq, syntax.GtEq: syntax.LtEq,
}

// detailCompareName is the name of an operator of a comparison.
func detailCompareName(o viewsiface.CompareOp) string {
	for _, v := range enumValues()["CompareOp"] {
		if v.sigil == uint64(o) {
			return v.name
		}
	}
	return ""
}

// detailOp is the operator of a binary expression.
func detailOp(n *syntax.Node) syntax.Kind {
	for _, c := range n.Children {
		if t, ok := c.(*syntax.Token); ok {
			switch t.Kind {
			case syntax.EqEq, syntax.NotEq, syntax.Lt, syntax.LtEq, syntax.Gt, syntax.GtEq,
				syntax.Plus, syntax.Minus, syntax.Star, syntax.Slash, syntax.Percent,
				syntax.KwAnd, syntax.KwOr, syntax.KwIn, syntax.KwIs:
				return t.Kind
			}
		}
	}
	return syntax.KindNone
}

// detailChain is the operands of a run of one boolean operator, a and b and c.
func detailChain(x ast.BinaryExpr, op syntax.Kind) []ast.Expr {
	var out []ast.Expr
	for _, y := range []ast.Expr{x.Lhs(), x.Rhs()} {
		if b, ok := y.(ast.BinaryExpr); ok && detailOp(b.N) == op {
			out = append(out, detailChain(b, op)...)
		} else {
			out = append(out, y)
		}
	}
	return out
}

// detailOne is the one positional argument of a call.
func detailOne(args []ast.Arg) (ast.Expr, bool) {
	if len(args) != 1 {
		return nil, false
	}
	p, ok := args[0].(ast.PositionalArg)
	if !ok || p.Expr() == nil {
		return nil, false
	}
	return p.Expr(), true
}

// detailOr is fn of a node, nil where it is.
func detailOr(n *syntax.Node, fn func(*syntax.Node) *syntax.Node) *syntax.Node {
	if n == nil {
		return nil
	}
	return fn(n)
}

// detailSegs is the names a path or a chain of members is written with.
func detailSegs(e ast.Expr) ([]string, bool) {
	switch x := e.(type) {
	case ast.PathExpr:
		segs := resolve.PathSegs(x.Path().N)
		return segs, len(segs) > 0
	case ast.FieldExpr:
		head, ok := detailSegs(x.Expr())
		if !ok || x.Ident() == nil {
			return nil, false
		}
		return append(head, x.Ident().Text), true
	case ast.ParenExpr:
		return detailSegs(x.Expr())
	default:
		return nil, false
	}
}

func detailUnparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.Expr()
	}
}

// detailLiteral reports whether an expression is a literal: text, true or
// false, or a number, negative too.
func detailLiteral(e ast.Expr) bool {
	switch x := detailUnparen(e).(type) {
	case ast.StringLit, ast.Literal:
		return true
	case ast.UnaryExpr:
		_, lit := x.Expr().(ast.Literal)
		return x.Minus() != nil && lit
	default:
		return false
	}
}

func detailNull(e ast.Expr) bool {
	p, ok := detailUnparen(e).(ast.PathExpr)
	return ok && resolve.PathText(p.Path().N) == "null"
}

// --- locating a command ---

// detailLocate finds the command a path reaches in a compiled element:
// members by name, entries of lists by index.
func detailLocate(v reflect.Value, at []any) (reflect.Value, bool) {
	deref := func() bool {
		for v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return false
			}
			v = v.Elem()
		}
		return true
	}
	for _, s := range at {
		if !deref() {
			return v, false
		}
		switch s := s.(type) {
		case string:
			if v.Kind() != reflect.Struct {
				return v, false
			}
			ms := membersOf(v.Type())
			i := slices.IndexFunc(ms, func(m viewMember) bool { return m.name == s })
			if i < 0 {
				return v, false
			}
			v = v.FieldByIndex(ms[i].index)
		case int:
			if v.Kind() != reflect.Slice || s >= v.Len() {
				return v, false
			}
			v = v.Index(s)
		}
	}
	if !deref() || v.Kind() != reflect.Struct {
		return v, false
	}
	f := v.FieldByName("Failure")
	return v, f.IsValid() && f.CanSet() && f.Type() == reflect.SliceOf(detailWrite)
}

// --- syntax ---

// syn builds the syntax of a map at an offset of the markup, so what the
// compiler reports of it points there.
type syn int

// synOf builds at where a node starts.
func synOf(n *syntax.Node) syn {
	if n == nil {
		return 0
	}
	s, _ := n.Span()
	return syn(s)
}

// detailPlace gives the nodes built their spans, from their tokens.
func detailPlace(n *syntax.Node) { syntax.Shift(n, func(o int) int { return o }) }

func (s syn) tok(k syntax.Kind, text string) *syntax.Token {
	return &syntax.Token{Kind: k, Text: text, Start: int(s)}
}

// name is a path: a name, or names joined by dots.
func (s syn) name(segs ...string) *syntax.Node {
	p := &syntax.Node{Kind: syntax.Path}
	for i, seg := range segs {
		if i > 0 {
			p.Children = append(p.Children, s.tok(syntax.Dot, "."))
		}
		p.Children = append(p.Children, s.tok(syntax.Ident, seg))
	}
	return &syntax.Node{Kind: syntax.PathExpr, Children: []syntax.Elem{p}}
}

// names is the list of the members a path follows, as [a, b].
func (s syn) names(segs []string) *syntax.Node {
	var out []*syntax.Node
	for _, seg := range segs {
		out = append(out, s.name(seg))
	}
	return s.list(out...)
}

func (s syn) str(v string) *syntax.Node {
	n := &syntax.Node{Kind: syntax.StringLit, Children: []syntax.Elem{s.tok(syntax.Quote, `"`)}}
	if v != "" {
		n.Children = append(n.Children, s.tok(syntax.StringText, v))
	}
	n.Children = append(n.Children, s.tok(syntax.Quote, `"`))
	return n
}

func (s syn) yes() *syntax.Node {
	return &syntax.Node{Kind: syntax.Literal, Children: []syntax.Elem{s.tok(syntax.KwTrue, "true")}}
}

func (s syn) list(xs ...*syntax.Node) *syntax.Node {
	n := &syntax.Node{Kind: syntax.ArrayExpr, Children: []syntax.Elem{s.tok(syntax.LBracket, "[")}}
	first := true
	for _, x := range xs {
		if x == nil {
			continue
		}
		if !first {
			n.Children = append(n.Children, s.tok(syntax.Comma, ","))
		}
		n.Children = append(n.Children, x)
		first = false
	}
	n.Children = append(n.Children, s.tok(syntax.RBracket, "]"))
	return n
}

func (s syn) object(es ...detailEntry) *syntax.Node {
	n := &syntax.Node{Kind: syntax.MapExpr, Children: []syntax.Elem{s.tok(syntax.LBrace, "{")}}
	first := true
	for _, e := range es {
		if e.value == nil {
			continue
		}
		if !first {
			n.Children = append(n.Children, s.tok(syntax.Comma, ","))
		}
		key := &syntax.Node{Kind: syntax.Path, Children: []syntax.Elem{s.tok(syntax.Ident, e.name)}}
		n.Children = append(n.Children, &syntax.Node{Kind: syntax.MapEntry, Children: []syntax.Elem{key, s.tok(syntax.Eq, "="), e.value}})
		first = false
	}
	n.Children = append(n.Children, s.tok(syntax.RBrace, "}"))
	return n
}
