package viewsiface

import (
	"slices"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/schema"
)

// Derive is the main view the hub derives for a facet that authors none
// (sparrow.views.derived.main): links to the views the facet authors, named by
// authored, a collection of each thing the facet lists, then the elements of
// the methods that are drawn. allowed says which methods the caller may call
// (hub.authorization.allowed).
func Derive(f *schema.Facet, authored []string, allowed func(*schema.Method) bool) *View {
	d := newDeriver(f, allowed)
	v := &View{Body: []Element{}}
	// sparrow.views.derived.main.derived_layout
	for _, name := range slices.Sorted(slices.Values(authored)) {
		if name != "" {
			v.Body = append(v.Body, El(ViewLink{Common: Common{ID: "view-" + name}, View: name}))
		}
	}
	left := map[uint64]bool{} // sparrow.views.derived.main.left_out
	for _, t := range d.things {
		if t.lister != nil {
			v.Body = append(v.Body, El(d.collection(t, *t.lister, nil)))
			left[t.lister.m.ID] = true
			if t.maker != nil {
				left[t.maker.ID] = true
			}
			for _, m := range t.methods {
				if e := EffectOf(m); e == EffectDelete || e == EffectRun {
					left[m.ID] = true
				}
			}
		}
		if t.view != "" {
			left[t.getter.ID] = true
			for _, m := range t.methods {
				left[m.ID] = true
			}
			for _, c := range d.children(t) {
				left[c.m.ID] = true
			}
		}
	}
	for _, t := range d.things { // sparrow.views.derived.main.open_by_key
		if t.view != "" && !d.listed(t) {
			v.Body = append(v.Body, El(Form{Command: Command{Common: methodID(t.getter), Call: &Call{Method: t.getter.ID},
				Then: &ViewLink{View: t.view, Input: &ViewInput{Type: t.alias, Set: []Assign{{To: []uint64{}, From: fromItem(t.id)}}}}}, Present: PresentInline}))
		}
	}
	var sections []Section
	for _, s := range slices.SortedFunc(slices.Values(f.Services), func(a, b schema.Service) int { return cmpID(a.ID, b.ID) }) {
		g := Section{Common: Common{ID: inWordsID(s.Name)}, Title: Title(s.Annotations, s.Name), Body: []Element{}}
		for _, m := range slices.SortedFunc(slices.Values(s.Methods), func(a, b schema.Method) int { return cmpID(a.ID, b.ID) }) {
			if d.drawn(&m) && !left[m.ID] {
				if e, command := d.element(&m); command {
					g.Actions = append(g.Actions, e)
				} else {
					g.Body = append(g.Body, e)
				}
			}
		}
		if len(g.Body) > 0 || len(g.Actions) > 0 {
			sections = append(sections, g)
		}
	}
	if len(sections) == 1 { // sparrow.views.derived.main.one_service
		v.Body = append(v.Body, sections[0].Body...)
		v.Actions = sections[0].Actions
		loneLookup(v)
	} else {
		for _, g := range sections {
			v.Body = append(v.Body, El(g))
		}
	}
	return d.finish(v)
}

// loneLookup is sparrow.views.derived.main.lone_lookup: the first lookup's
// form, of a view that would show nothing else, as the form the view is for.
func loneLookup(v *View) {
	for _, e := range v.Body {
		switch e.Tag {
		case ElementShow, ElementCollection, ElementForm, ElementLink, ElementSection:
			return
		}
	}
	for i, e := range v.Actions {
		if e.Tag == ElementForm && e.Form.Present == PresentSheet {
			e.Form.Present = 0
			v.Actions = slices.Delete(v.Actions, i, i+1)
			if len(v.Actions) == 0 {
				v.Actions = nil
			}
			v.Body = slices.Insert(v.Body, 0, e)
			return
		}
	}
}

// finish puts the commands of effect delete in their menus
// (sparrow.views.derived.main.delete_in_menu) and makes the view's ids
// unique (sparrow.views.derived.derived_id).
func (d *deriver) finish(v *View) *View {
	effects := map[uint64]Effect{}
	for _, m := range d.methods {
		effects[m.ID] = EffectOf(m)
	}
	walk(v, func(x any) bool {
		if c, ok := x.(*Command); ok && c.Call != nil && effects[c.Call.Method] == EffectDelete {
			c.Menu = true
		}
		return true
	})
	uniqueIDs(v)
	return v
}

// uniqueIDs follows each id that an element before it has, in the order of
// the view's actions and then its body, each element before the elements
// it holds, by "-" and the least number from 2 up that none before it has.
func uniqueIDs(v *View) {
	seen := map[string]bool{}
	walk(v, func(x any) bool {
		c, ok := x.(*Common)
		if !ok || c.ID == "" {
			return true
		}
		id := c.ID
		for n := 2; seen[id]; n++ {
			id = c.ID + "-" + strconv.Itoa(n)
		}
		c.ID, seen[id] = id, true
		return true
	})
}

// inWordsID is a name in words, in lower case, its words joined by "-".
func inWordsID(name string) string {
	return strings.ReplaceAll(strings.ToLower(NameInWords(name)), " ", "-")
}

// methodID is the Common of an element made of m: its derived id.
func methodID(m *schema.Method) Common { return Common{ID: inWordsID(m.Name)} }

func fromItem(path ...uint64) Source {
	return Source{Tag: SourceItem, Item: append([]uint64{}, path...)}
}
func fromInput(path ...uint64) Source {
	return Source{Tag: SourceInput, Input: append([]uint64{}, path...)}
}

// ThingViews are the names of the views the hub derives for the things of a
// facet (sparrow.views.derived.thing.thing_view_names), in ascending order,
// for the methods the caller may call.
func ThingViews(f *schema.Facet, allowed func(*schema.Method) bool) []string {
	var names []string
	for _, t := range newDeriver(f, allowed).things {
		if t.view != "" {
			names = append(names, t.view)
		}
	}
	slices.Sort(names)
	return names
}

// DeriveThing is the view the hub derives for a thing of the facet, by its
// name (sparrow.views.derived.thing), or nil where there is none.
func DeriveThing(f *schema.Facet, name string, allowed func(*schema.Method) bool) *View {
	d := newDeriver(f, allowed)
	for _, t := range d.things {
		if t.view == "" || t.view != name {
			continue
		}
		rec := Record{Common: methodID(t.getter), Call: &Call{Method: t.getter.ID, Set: []Assign{{To: t.getterKey, From: fromInput()}}}}
		for _, m := range t.methods {
			rec.Actions = append(rec.Actions, d.command(t, m, fromInput()))
		}
		v := &View{Input: t.alias, Body: []Element{El(rec)}}
		for _, c := range d.children(t) {
			v.Body = append(v.Body, El(Section{Common: Common{ID: ThingViewName(c.thing.def.Name)}, Title: Title(c.m.Annotations, c.m.Name),
				Body: []Element{El(d.collection(c.thing, c.listing, []Assign{{To: c.part, From: fromInput()}}))}}))
		}
		return d.finish(v)
	}
	return nil
}

// A child is a thing whose lister takes the key of another, and so is listed
// in that thing's view, the key part of the lister's input at part.
type child struct {
	thing *thing
	listing
	part []uint64
}

// children are the things listed in the view of t, in ascending TypeId order.
func (d *deriver) children(t *thing) []child {
	var out []child
	for _, u := range d.things {
		if u != t {
			if l, part, ok := d.lister(u, func(m *schema.Method) ([]uint64, bool) { return d.keyedLister(m.Input, t.alias) }); ok {
				out = append(out, child{u, l, part})
			}
		}
	}
	return out
}

func cmpID(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// A thing (sparrow.views.descriptions.roles.thing) and what a derived view
// makes of it.
type thing struct {
	def    *schema.TypeDef
	roles  map[uint64]Role
	id     uint64         // the tag of its field of role id
	key    schema.TypeRef // the type of that field, through optionals
	alias  uint64         // the key type's TypeId where it's an alias of the facet, else 0
	lister *listing       // sparrow.views.derived.lister, for a collection of the main view
	getter *schema.Method
	maker  *schema.Method
	// getterKey is the part of the getter's input that is the key.
	getterKey []uint64
	// methods are its thing methods, in ascending MethodId order.
	methods []*schema.Method
	// view is the name of the thing's view of its own, or "".
	view string
}

// A listing is a method that lists things: where the list is, and for a
// stream of events where the key of a thing to drop is.
type listing struct {
	m            *schema.Method
	path, remove []uint64
}

type deriver struct {
	f       *schema.Facet
	types   map[uint64]*schema.TypeDef
	allowed func(*schema.Method) bool
	methods []*schema.Method // the drawn methods, in ascending MethodId order
	things  []*thing         // in ascending TypeId order
}

func newDeriver(f *schema.Facet, allowed func(*schema.Method) bool) *deriver {
	d := &deriver{f: f, types: f.TypeIndex(), allowed: allowed}
	for i := range f.Services {
		for j := range f.Services[i].Methods {
			if m := &f.Services[i].Methods[j]; d.drawn(m) {
				d.methods = append(d.methods, m)
			}
		}
	}
	slices.SortFunc(d.methods, func(a, b *schema.Method) int { return cmpID(a.ID, b.ID) })
	for i := range f.Types {
		if td := &f.Types[i]; td.Kind == schema.KindStruct {
			d.addThing(td)
		}
	}
	slices.SortFunc(d.things, func(a, b *thing) int { return cmpID(a.def.ID, b.def.ID) })
	views := map[string]bool{}
	for _, t := range d.things {
		t.getter, t.getterKey = d.getter(t)
		if name := ThingViewName(t.def.Name); t.getter != nil && ValidName(name) && !views[name] {
			t.view, views[name] = name, true
		}
	}
	for _, t := range d.things { // after the views, which the filter fields depend on
		t.lister = d.mainLister(t)
		t.maker = d.maker(t)
		t.methods = d.thingMethods(t)
	}
	return d
}

// addThing adds a struct that is a thing.
func (d *deriver) addThing(td *schema.TypeDef) {
	t := &thing{def: td, roles: Roles(d.types, td)}
	n := 0
	for tag, r := range t.roles {
		if r == RoleID {
			t.id, n = tag, n+1
		}
	}
	if n != 1 {
		return
	}
	t.key = td.Field(t.id).Type
	for t.key.Kind == schema.RefOptional {
		t.key = *t.key.Elem
	}
	if a := d.types[t.key.ID]; t.key.Kind == schema.RefNamed && a != nil && a.Kind == schema.KindAlias {
		t.alias = a.ID
	}
	d.things = append(d.things, t)
}

// ThingViewName is sparrow.views.derived.thing_view_name.
func ThingViewName(typeName string) string { return inWordsID(typeName) }

// drawn is sparrow.views.derived.drawn_method: a method the caller may call,
// whose input is no stream, reaches no dynamic and reaches [4] only as an
// upload's does, and whose output reaches [4] only as a download's does.
func (d *deriver) drawn(m *schema.Method) bool {
	_, up := Upload(d.types, m.Input)
	_, down := Download(d.types, m.Output)
	return d.allowed(m) && !m.Input.IsStream() && up && down && !reaches(d.types, m.Input, isDynamic, map[uint64]bool{})
}

func isBytes(r schema.TypeRef) bool   { return r.Kind == schema.RefByteStream }
func isDynamic(r schema.TypeRef) bool { return r.Kind == schema.RefNamed && r.ID == schema.TypeDynamic }

// IsDownload reports whether a method is a download
// (sparrow.views.derived.download).
func IsDownload(types map[uint64]*schema.TypeDef, m *schema.Method) bool {
	p, _ := Download(types, m.Output)
	return p != nil
}

// Upload reads an input as sparrow.views.derived.upload: the path of its byte
// stream, the empty path for an input that is one and nil for an input that
// reaches none, and whether it is either. Through aliases and optionals.
func Upload(types map[uint64]*schema.TypeDef, in schema.TypeRef) ([]uint64, bool) {
	return byteStream(types, in)
}

// Download reads an output as sparrow.views.derived.download, as Upload reads
// an input.
func Download(types map[uint64]*schema.TypeDef, out schema.TypeRef) ([]uint64, bool) {
	return byteStream(types, out)
}

// byteStream is the path of the byte stream of a value that is one, or a
// struct with exactly one top-level field that is one beside fields that
// reach none: empty for the value itself, nil for a value that reaches none;
// and whether it is either.
func byteStream(types map[uint64]*schema.TypeDef, in schema.TypeRef) ([]uint64, bool) {
	if isBytes(resolve(types, in)) {
		return []uint64{}, true
	}
	t := structOf(types, in)
	if t == nil {
		return nil, !reaches(types, in, isBytes, map[uint64]bool{})
	}
	var path []uint64
	for _, f := range t.Fields {
		switch r := f.Type; {
		case f.Removed() || !reaches(types, r, isBytes, map[uint64]bool{}):
		case path == nil && isBytes(resolve(types, plain(r))):
			path = []uint64{f.Tag}
		default:
			return nil, false
		}
	}
	return path, true
}

// plain is a reference without its optionals.
func plain(r schema.TypeRef) schema.TypeRef {
	for r.Kind == schema.RefOptional {
		r = *r.Elem
	}
	return r
}

// reaches reports whether a reference that is reaches r.
func reaches(types map[uint64]*schema.TypeDef, r schema.TypeRef, is func(schema.TypeRef) bool, seen map[uint64]bool) bool {
	if is(r) {
		return true
	}
	switch r.Kind {
	case schema.RefMap:
		return reaches(types, *r.Key, is, seen) || reaches(types, *r.Elem, is, seen)
	case schema.RefList, schema.RefOptional, schema.RefStream:
		return reaches(types, *r.Elem, is, seen)
	case schema.RefByteStream:
		return false
	}
	t := types[r.ID]
	if t == nil || seen[r.ID] {
		return false
	}
	seen[r.ID] = true
	switch t.Kind {
	case schema.KindStruct, schema.KindUnion:
		for i := range t.Fields {
			if !t.Fields[i].Removed() && reaches(types, t.Fields[i].Type, is, seen) {
				return true
			}
		}
	case schema.KindAlias:
		return reaches(types, t.Target, is, seen)
	}
	return false
}

// resolve follows aliases.
func resolve(types map[uint64]*schema.TypeDef, r schema.TypeRef) schema.TypeRef {
	for i := 0; i < 64 && r.Kind == schema.RefNamed; i++ {
		t := types[r.ID]
		if t == nil || t.Kind != schema.KindAlias {
			break
		}
		r = t.Target
	}
	return r
}

// structOf is the struct a reference is, after aliases, or nil.
func structOf(types map[uint64]*schema.TypeDef, r schema.TypeRef) *schema.TypeDef {
	if r = resolve(types, r); r.Kind == schema.RefNamed {
		if t := types[r.ID]; t != nil && t.Kind == schema.KindStruct {
			return t
		}
	}
	return nil
}

func isUnit(types map[uint64]*schema.TypeDef, r schema.TypeRef) bool {
	r = resolve(types, r)
	return r.Kind == schema.RefNamed && r.ID == schema.TypeUnit
}

// nothingToFill is sparrow.views.derived.nothing_to_fill: `unit`, or a struct
// whose fields are all optional, tombstones, lists or maps, after aliases.
func nothingToFill(types map[uint64]*schema.TypeDef, r schema.TypeRef) bool {
	if isUnit(types, r) {
		return true
	}
	t := structOf(types, r)
	return t != nil && fillsOnly(types, t, nil)
}

// fillsOnly reports whether every field of t but the one with the tag skip, if
// any, is optional, a tombstone, a list or a map, which the JSON form reads as
// empty when it's left unset.
func fillsOnly(types map[uint64]*schema.TypeDef, t *schema.TypeDef, skip []uint64) bool {
	for _, f := range t.Fields {
		if !f.Removed() && !f.Optional() && !isCollection(types, f.Type) && (len(skip) == 0 || f.Tag != skip[0]) {
			return false
		}
	}
	return true
}

// isCollection reports whether a value of r is a list or a map, after
// aliases.
func isCollection(types map[uint64]*schema.TypeDef, r schema.TypeRef) bool {
	k := resolve(types, r).Kind
	return k == schema.RefList || k == schema.RefMap
}

// keyedInput is sparrow.views.derived.keyed_input of the key type k: the
// path of its key part, and with only set whether it has nothing else to fill.
func (d *deriver) keyedInput(in schema.TypeRef, k uint64, only bool) ([]uint64, bool) {
	if k == 0 {
		return nil, false
	}
	if in.Kind == schema.RefNamed && in.ID == k {
		return []uint64{}, true
	}
	t := structOf(d.types, in)
	if t == nil {
		return nil, false
	}
	var part []uint64
	for _, f := range t.Fields {
		if !f.Removed() && !f.Optional() && f.Type.Kind == schema.RefNamed && f.Type.ID == k {
			if part != nil {
				return nil, false
			}
			part = []uint64{f.Tag}
		}
	}
	return part, part != nil && (!only || fillsOnly(d.types, t, part))
}

func isRead(m *schema.Method) bool {
	return m.Flags&schema.MethodIdempotent != 0 && EffectOf(m) == EffectRead
}

// listing reads what m lists of t: sparrow.views.derived.lister's outputs.
func (d *deriver) listing(t *thing, m *schema.Method) (listing, bool) {
	is := func(r schema.TypeRef) bool { return d.types[resolve(d.types, r).ID] == t.def }
	out := resolve(d.types, m.Output)
	switch {
	case !isRead(m) || reaches(d.types, m.Input, isBytes, map[uint64]bool{}):
	case out.Kind == schema.RefList && is(*out.Elem), out.Kind == schema.RefStream && is(*out.Elem):
		return listing{m: m}, true
	case out.Kind == schema.RefNamed && d.types[out.ID] != nil && d.types[out.ID].Kind == schema.KindStruct && !d.isThing(d.types[out.ID]):
		// a struct, that is no thing, with exactly one field that is a list of the thing
		var path []uint64
		for _, f := range d.types[out.ID].Fields {
			if r := resolve(d.types, f.Type); !f.Removed() && r.Kind == schema.RefList && is(*r.Elem) {
				if path != nil {
					return listing{}, false
				}
				path = []uint64{f.Tag}
			}
		}
		return listing{m: m, path: path}, path != nil
	case out.Kind == schema.RefStream && d.types[resolve(d.types, *out.Elem).ID] != nil && d.types[resolve(d.types, *out.Elem).ID].Kind == schema.KindUnion:
		// a stream of a union with exactly one variant of the thing and at most one other of its key type
		var thingTag, keyTag []uint64
		for _, f := range d.types[resolve(d.types, *out.Elem).ID].Fields {
			switch {
			case f.Removed():
			case is(f.Type):
				if thingTag != nil {
					return listing{}, false
				}
				thingTag = []uint64{f.Tag}
			case f.Type.Equal(t.key):
				if keyTag != nil {
					return listing{}, false
				}
				keyTag = []uint64{f.Tag}
			}
		}
		return listing{m: m, path: thingTag, remove: keyTag}, thingTag != nil
	}
	return listing{}, false
}

// listed reports whether a drawn method lists t, whatever its input.
func (d *deriver) listed(t *thing) bool {
	return slices.ContainsFunc(d.methods, func(m *schema.Method) bool { _, ok := d.listing(t, m); return ok })
}

func (d *deriver) isThing(td *schema.TypeDef) bool {
	return slices.ContainsFunc(d.things, func(t *thing) bool { return t.def == td })
}

// lister is a thing's lister in a view: its first method that lists it and
// whose input ok accepts, the key part of it for a call, of which the first
// with a stream as its output is preferred.
func (d *deriver) lister(t *thing, ok func(*schema.Method) ([]uint64, bool)) (listing, []uint64, bool) {
	var first *listing
	var firstPart []uint64
	for _, m := range d.methods {
		part, accepted := ok(m)
		if !accepted {
			continue
		}
		l, listed := d.listing(t, m)
		if !listed {
			continue
		}
		if m.Output.IsStream() {
			return l, part, true
		}
		if first == nil {
			first, firstPart = &l, part
		}
	}
	if first == nil {
		return listing{}, nil, false
	}
	return *first, firstPart, true
}

// keyedLister is keyed_input of the key type k with nothing else to fill but
// filter fields (sparrow.views.derived.thing.thing_view).
func (d *deriver) keyedLister(in schema.TypeRef, k uint64) ([]uint64, bool) {
	part, ok := d.keyedInput(in, k, false)
	return part, ok && d.fillsOnlyFilters(in, part)
}

// mainLister is the lister of a thing whose input has nothing to fill but
// filter fields, which gets a collection in the main view
// (sparrow.views.derived.main.derived_layout).
func (d *deriver) mainLister(t *thing) *listing {
	l, _, ok := d.lister(t, func(m *schema.Method) ([]uint64, bool) { return nil, d.fillsOnlyFilters(m.Input, nil) })
	if !ok {
		return nil
	}
	return &l
}

// getter is sparrow.views.derived.getter, with the path of the key part of its
// input.
func (d *deriver) getter(t *thing) (*schema.Method, []uint64) {
	for _, m := range d.methods {
		if part, ok := d.keyedInput(m.Input, t.alias, true); ok && isRead(m) && structOf(d.types, m.Output) == t.def {
			return m, part
		}
	}
	return nil, nil
}

// maker is sparrow.views.derived.maker.
func (d *deriver) maker(t *thing) *schema.Method {
	of := func(r schema.TypeRef) bool { return r.Equal(t.key) || d.types[resolve(d.types, r).ID] == t.def }
	for _, m := range d.methods {
		if EffectOf(m) != EffectCreate {
			continue
		}
		if of(m.Output) {
			return m
		}
		if td := structOf(d.types, m.Output); td != nil {
			n := 0
			for _, f := range td.Fields {
				if !f.Removed() && of(f.Type) {
					n++
				}
			}
			if n == 1 {
				return m
			}
		}
	}
	return nil
}

// thingMethods is sparrow.views.derived.thing_method: the drawn methods with a
// keyed input of the thing's key type but its lister, its getter, its maker
// and the listers that make a collection in its view.
func (d *deriver) thingMethods(t *thing) []*schema.Method {
	var out []*schema.Method
	for _, m := range d.methods {
		if _, ok := d.keyedInput(m.Input, t.alias, false); ok && m != t.getter && m != t.maker && (t.lister == nil || m != t.lister.m) && !d.lists(t, m) {
			out = append(out, m)
		}
	}
	return out
}

// lists reports whether m makes a collection of another thing in the view of t.
func (d *deriver) lists(t *thing, m *schema.Method) bool {
	if _, ok := d.keyedLister(m.Input, t.alias); !ok {
		return false
	}
	for _, u := range d.things {
		if _, ok := d.listing(u, m); ok && u != t {
			return true
		}
	}
	return false
}

// collection is sparrow.views.derived.main.thing_collection, for a call that
// sets what set says.
func (d *deriver) collection(t *thing, l listing, set []Assign) Collection {
	c := Collection{Common: methodID(l.m), Call: &Call{Method: l.m.ID, Set: set}, Path: l.path, Remove: l.remove}
	if t.view != "" {
		c.Open = &ViewLink{View: t.view, Input: &ViewInput{Type: t.alias, Set: []Assign{{To: []uint64{}, From: fromItem(t.id)}}}}
	}
	for _, m := range t.methods {
		if e := EffectOf(m); e == EffectDelete || e == EffectRun {
			c.Actions = append(c.Actions, d.command(t, m, fromItem(t.id)))
		}
	}
	if t.maker != nil {
		c.Add = &Form{Command: Command{Common: methodID(t.maker), Call: &Call{Method: t.maker.ID}}}
	}
	c.Layout = d.layout(t)
	c.Query = d.field(l.m.Input, true, "query", "search", "filter", "q")
	c.Search = c.Query == nil // sparrow.views.derived.main.thing_query
	c.Filters = d.filters(l.m.Input, set)
	if l.path != nil {
		c.Page = d.paging(l.m)
	}
	return c
}

// paging is sparrow.views.derived.paging_fields of m as a Paging, or nil.
func (d *deriver) paging(m *schema.Method) *Paging { return d.pagingIn(m, nil) }

// pagingIn is paging with the output's field in the struct the path at
// reaches from the output, its fields step by step, and nil where it reaches
// none (sparrow.views.serving.authored_served.authored_pages).
func (d *deriver) pagingIn(m *schema.Method, at []uint64) *Paging {
	out := m.Output
	for _, tag := range at {
		t := structOf(d.types, out)
		if t == nil || t.Field(tag) == nil {
			return nil
		}
		out = t.Field(tag).Type
	}
	in := func(next []uint64) []uint64 { return append(slices.Clone(at), next...) }
	if token := d.field(m.Input, true, "page token"); token != nil {
		if next := d.field(out, false, "next page token"); next != nil {
			return &Paging{Token: token, Next: in(next)}
		}
	}
	after, next := d.member(m.Input, "after"), d.member(out, "next")
	if after == nil || next == nil || !after.Optional() || !next.Optional() || !plain(after.Type).Equal(plain(next.Type)) {
		return nil
	}
	return &Paging{Token: []uint64{after.Tag}, Next: in([]uint64{next.Tag})}
}

// member is the field of a struct whose name in words is name, or nil.
func (d *deriver) member(r schema.TypeRef, name string) *schema.Field {
	if t := structOf(d.types, r); t != nil {
		for i := range t.Fields {
			if f := &t.Fields[i]; !f.Removed() && strings.ToLower(NameInWords(f.Name)) == name {
				return f
			}
		}
	}
	return nil
}

// fillsOnlyFilters is nothing_to_fill but for filter fields, and the field at
// the path skip, if any.
func (d *deriver) fillsOnlyFilters(in schema.TypeRef, skip []uint64) bool {
	if isUnit(d.types, in) {
		return true
	}
	t := structOf(d.types, in)
	if t == nil {
		// The whole input is the key part, or else a filter field itself.
		return skip != nil || len(d.filterFields(in)) == 1
	}
	filters := d.filterFields(in)
	for _, f := range t.Fields {
		if !f.Removed() && !f.Optional() && (len(skip) == 0 || f.Tag != skip[0]) && !slices.ContainsFunc(filters, func(p []uint64) bool { return p[0] == f.Tag }) {
			return false
		}
	}
	return true
}

// filterFields are the paths of the filter fields of a lister's input
// (sparrow.views.derived.filter_field), in ascending field ID order: the
// fields a person can type or choose, and the required ones whatever their
// type, but the search field, the paging fields and the key of a thing with
// a view.
func (d *deriver) filterFields(in schema.TypeRef) [][]uint64 {
	t := structOf(d.types, in)
	if t == nil {
		if !isUnit(d.types, in) && !d.keysViewed(in) {
			return [][]uint64{{}}
		}
		return nil
	}
	query, token := d.field(in, true, "query", "search", "filter", "q"), d.field(in, true, "page token")
	if after := d.member(in, "after"); after != nil && after.Optional() {
		token = append(token, after.Tag)
	}
	var out [][]uint64
	for _, f := range t.Fields {
		p := []uint64{f.Tag}
		if f.Removed() || slices.Equal(p, query) || slices.Contains(token, f.Tag) || d.keysViewed(f.Type) {
			continue
		}
		if d.typed(f.Type) || !f.Optional() {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b []uint64) int { return cmpID(a[0], b[0]) })
	return out
}

// keysViewed reports whether r is the key type of a thing that has a view of
// its own: a lister keyed by it is drawn in that view.
func (d *deriver) keysViewed(r schema.TypeRef) bool {
	return r.Kind == schema.RefNamed && slices.ContainsFunc(d.things, func(t *thing) bool { return t.view != "" && t.alias == r.ID })
}

// typed reports whether a value of r is one a person can type or choose, or
// a list of one: an optional filter field's type.
func (d *deriver) typed(r schema.TypeRef) bool {
	return kindOf(d.types, r) != "" || d.isBool(r)
}

// isBool reports whether r is a Bool, through optionals and aliases.
func (d *deriver) isBool(r schema.TypeRef) bool {
	for r.Kind == schema.RefOptional {
		r = *r.Elem
	}
	r = resolve(d.types, r)
	return r.Kind == schema.RefNamed && r.ID == schema.TypeBool
}

// filters is sparrow.views.derived.main.thing_filters: the filter fields of a
// lister's input that set doesn't fill.
func (d *deriver) filters(in schema.TypeRef, set []Assign) []FormField {
	var out []FormField
	for _, p := range d.filterFields(in) {
		if !slices.ContainsFunc(set, func(a Assign) bool { return len(a.To) == 0 || len(p) > 0 && a.To[0] == p[0] }) {
			out = append(out, FormField{Path: p})
		}
	}
	return out
}

// layout is sparrow.views.derived.main.thing_layout.
func (d *deriver) layout(t *thing) Layout {
	has := map[Role]bool{}
	for _, r := range t.roles {
		has[r] = true
	}
	switch {
	case has[RoleParent]:
		return LayoutTree
	case has[RoleBody] && (has[RoleCreated] || has[RoleTime]) && !has[RoleTitle]:
		return LayoutTimeline
	}
	return 0
}

// field is the path of the field of a struct of String whose name in words is
// one of names, and with optional set is optional; nil where there is none.
func (d *deriver) field(in schema.TypeRef, optional bool, names ...string) []uint64 {
	t := structOf(d.types, in)
	if t == nil {
		return nil
	}
	for _, f := range t.Fields {
		if !f.Removed() && (f.Optional() || !optional) && slices.Contains(names, strings.ToLower(NameInWords(f.Name))) && kindOf(d.types, f.Type) == "string" {
			return []uint64{f.Tag}
		}
	}
	return nil
}

// command is sparrow.views.derived.main.thing_commands: an action of a thing
// method that sets its key part from the source, or a form where something is
// left to fill, and for a form of effect update on the record of a thing's
// view what sparrow.views.derived.thing.record_commands says.
func (d *deriver) command(t *thing, m *schema.Method, from Source) Element {
	part, _ := d.keyedInput(m.Input, t.alias, false)
	c := Command{Common: methodID(m), Call: &Call{Method: m.ID, Set: []Assign{{To: part, From: from}}}}
	if d.bare(m.Input, part) {
		if from.Tag == SourceInput && EffectOf(m) == EffectDelete { // sparrow.views.derived.thing.delete_returns
			c.Then = &ViewLink{}
		}
		return El(Action{Command: c})
	}
	f := Form{Command: c}
	if in := structOf(d.types, m.Input); in != nil && from.Tag == SourceInput && EffectOf(m) == EffectUpdate {
		f.Load = &Call{Method: t.getter.ID, Set: []Assign{{To: t.getterKey, From: from}}}
	}
	return El(f)
}

// bare reports whether an input has nothing but its key part, at the path part
// (sparrow.views.derived.main.thing_commands): no field but a tombstone beside it.
func (d *deriver) bare(in schema.TypeRef, part []uint64) bool {
	t := structOf(d.types, in)
	if t == nil {
		return true
	}
	for _, f := range t.Fields {
		if !f.Removed() && (len(part) == 0 || f.Tag != part[0]) {
			return false
		}
	}
	return true
}

// element is the element of a drawn method, and whether it is a command
// (sparrow.views.derived.main.body_elements and commands): a show of an
// idempotent one of effect read, no download, with nothing to fill; a form
// presented as a sheet of a lookup; an action of another with a unit input;
// and a form of every other.
func (d *deriver) element(m *schema.Method) (Element, bool) {
	c := Command{Common: methodID(m), Call: &Call{Method: m.ID}}
	read := EffectOf(m) == EffectRead && !IsDownload(d.types, m)
	switch {
	case read && isRead(m) && nothingToFill(d.types, m.Input):
		return El(Show{Common: c.Common, Call: c.Call}), false
	case read: // sparrow.views.derived.lookup
		return El(Form{Command: c, Present: PresentSheet}), true
	case isUnit(d.types, m.Input):
		return El(Action{Command: c}), true
	}
	return El(Form{Command: c}), true
}
