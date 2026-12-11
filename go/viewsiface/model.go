package viewsiface

import "github.com/aiviarium/sparrow/go/value"

// The model of a view (sparrow.views.model) as plain Go types. Each
// converts to and from a Sparrow value of its type in the interface. A text
// that is empty, a nil pointer, a zero enum value and a false flag are left
// out of the value; a nil slice is a list or a path left out, and a slice that
// isn't nil but empty an empty one.

// The variant tags of Element, Source and Literal.
const (
	ElementText uint64 = iota
	ElementShow
	ElementForm
	ElementAction
	ElementLink
	ElementSection
	ElementCollection
	ElementRecord
	ElementContent
	ElementMetric
	ElementNotice
	ElementTabs
	ElementEmbed
)

const (
	SourceItem uint64 = iota
	SourceInput
	SourceValue
)

const (
	LiteralBool uint64 = iota
	LiteralInt
	LiteralText
)

// The values of the enums of the interface are its sigils, which start at 64:
// a zero value is none.
type (
	Intent  uint64
	Control uint64
	Layout  uint64
	Tone    uint64
)

const (
	IntentNormal Intent = 64 + iota
	IntentPrimary
	IntentDestructive
)

const (
	ControlText Control = 67 + iota
	ControlMultiline
	ControlMarkdown
	ControlCode
	ControlSecret
	ControlChoice
	ControlToggle
	ControlNumber
	ControlDate
	ControlTime
	ControlDateTime
	ControlFile
)

// ControlHex is the value Control gained in 2.2, after the sigils of the
// enums before it.
const ControlHex Control = 91

const (
	LayoutList Layout = 79 + iota
	LayoutTable
	LayoutGrid
	LayoutTree
	LayoutTimeline
	LayoutBoard
	LayoutLog
)

const (
	ToneNeutral Tone = 86 + iota
	ToneInfo
	TonePositive
	ToneCaution
	ToneCritical
)

// View is what a renderer draws for one facet (sparrow.views.model.view).
type View struct {
	Title   string // the facet's when empty
	Summary string
	Icon    string
	Input   uint64 // the TypeId of the view's input; none when 0
	Actions []Element
	Body    []Element
	// Rest is the title of the section the hub's views facet appends with what
	// a derived main view has for the methods the view names nowhere
	// (sparrow.views.serving.authored_served.rest_appended); none when empty.
	Rest string
}

// Element is one part of a view: Tag names the variant, and the field of the
// same name holds it.
type Element struct {
	Tag        uint64
	Text       string
	Show       Show
	Form       Form
	Action     Action
	Link       ViewLink
	Section    Section
	Collection Collection
	Record     Record
	Content    Content
	Metric     Metric
	Notice     Notice
	Tabs       []Section
	Embed      Embed
}

// Embed is a web asset of the facet, run where the element is drawn
// (sparrow.views.code): Web is its name in the manifest, Height the CSS
// pixels to start with, none when 0, and Fallback what to draw wherever it
// doesn't run.
type Embed struct {
	Web      string
	Height   uint64
	Fallback []Element
}

func (e Embed) value() value.Struct {
	s := value.Struct{0: e.Web, 2: elements(e.Fallback)}
	if e.Height != 0 {
		s[1] = e.Height
	}
	return s
}

func embedOf(s value.Struct) Embed {
	e := Embed{Web: str(s, 0), Fallback: listOf(s[2], elementOf)}
	e.Height, _ = s[1].(uint64)
	return e
}

// Call is a call of a method of the facet, with the parts of its input the
// view sets.
type Call struct {
	Method uint64
	Set    []Assign
}

// Assign sets the part of an input its To path reaches.
type Assign struct {
	To   []uint64
	From Source
}

// Source is a value at hand: Tag names the variant, Path holds the path of
// SourceItem and SourceInput, and Value the literal of SourceValue.
type Source struct {
	Tag   uint64
	Path  []uint64
	Value Literal
}

// Literal is a value a view writes: Tag names which of Bool, Int and Text.
type Literal struct {
	Tag  uint64
	Bool bool
	Int  int64
	Text string
}

// Show is a value to show.
type Show struct {
	Call    *Call // the item at hand when nil
	Display *Display
}

// Display is how a value is shown.
type Display struct {
	Path   []uint64
	Fields [][]uint64
	Latest bool
	Each   []Element
	Key    []uint64 // a stream's items are kept by the part it reaches; none when nil
	Remove []uint64 // the part of an item that holds the key to drop; none when nil
}

// Action is a call a person or an agent makes from a view by pressing one
// button.
type Action struct {
	Call    Call
	Label   string
	Icon    string
	Intent  Intent
	Confirm string
	Result  *Display
	Then    *ViewLink
}

// Form is an Action whose input a person fills in.
type Form struct {
	Action
	Fields  []FormField
	Load    *Call
	Initial []Assign
}

// FormField is one entry of a form.
type FormField struct {
	Path    []uint64
	Label   string
	Help    string
	Control Control
	Options *Collection
}

// ViewLink is a way to another view, of the view's own facet or, where
// Facet gives one, of another.
type ViewLink struct {
	View  string // the facet's main view when empty
	Label string
	Icon  string
	Input *ViewInput
	Facet *Source // the view's own facet when nil
}

// ViewInput is the input a link opens a view with: Type is its TypeId, none
// when 0, as for another facet's view.
type ViewInput struct {
	Type uint64
	Set  []Assign
}

// Section is elements that belong together, under a title.
type Section struct {
	Title     string
	Summary   string
	Icon      string
	Collapsed bool
	Body      []Element
}

// Collection is things of one kind, from a call or the item at hand.
type Collection struct {
	Call    *Call
	Path    []uint64
	Key     []uint64
	Remove  []uint64
	Item    *Item
	Columns [][]uint64
	Layout  Layout
	Parent  []uint64
	Group   []uint64
	Open    *ViewLink
	Actions []Element
	Add     *Form
	Query   []uint64
	Filters []FormField
	Page    *Paging
	Empty   string
}

// Item is what plays which part in a thing's entry, each a path into the
// thing.
type Item struct {
	Title, Subtitle, Summary, Status, Time, Person, Image []uint64
	Badges                                                [][]uint64
}

// Paging is the parts of a call's input and result that turn its pages.
type Paging struct {
	Token, Next []uint64
}

// Record is one thing, from a call or the item at hand.
type Record struct {
	Call    *Call
	Path    []uint64
	Item    *Item
	Groups  []FieldGroup
	Actions []Element
}

// FieldGroup is fields of a record that belong together.
type FieldGroup struct {
	Title  string
	Fields [][]uint64
}

// Content is a body of text or bytes, drawn by its media type.
type Content struct {
	Call      *Call
	Path      []uint64
	MediaType string
	Actions   []Element
}

// Metric is one value drawn large.
type Metric struct {
	Call  *Call
	Path  []uint64
	Label string
	Of    []uint64
}

// Notice is something to tell a person.
type Notice struct {
	Tone  Tone
	Title string
	Text  string
}

// The conversions. set leaves a nil value out of a struct; a value() of each
// type is its Sparrow value, and its Of function reads one back.

func set(s value.Struct, tag uint64, v any) {
	if v != nil {
		s[tag] = v
	}
}

func list[T, R any](xs []T, f func(T) R) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

// optList is a list left out when nil.
func optList[T, R any](xs []T, f func(T) R) any {
	if xs == nil {
		return nil
	}
	return list(xs, f)
}

func listOf[T any](x any, f func(any) T) []T {
	xs, ok := x.([]any)
	if !ok {
		return nil
	}
	out := make([]T, len(xs))
	for i, e := range xs {
		out[i] = f(e)
	}
	return out
}

// text is a value of an optional text: nothing when empty.
func text(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// enum is a value of an optional enum: nothing when zero.
func enum[E ~uint64](e E) any {
	if e == 0 {
		return nil
	}
	return uint64(e)
}

func enumOf[E ~uint64](x any) E {
	n, _ := x.(uint64)
	return E(n)
}

// flag is a value of an optional flag: nothing when false.
func flag(b bool) any {
	if !b {
		return nil
	}
	return true
}

func pathValue(p []uint64) []any {
	return list(p, func(t uint64) any { return t })
}

// optPath is a path left out when nil.
func optPath(p []uint64) any {
	if p == nil {
		return nil
	}
	return pathValue(p)
}

func pathOf(x any) []uint64 { return listOf(x, func(t any) uint64 { return t.(uint64) }) }

func paths(ps [][]uint64) any { return optList(ps, pathValue) }

// opt is the value of an optional struct: nothing when nil.
func opt[T interface{ value() value.Struct }](p *T) any {
	if p == nil {
		return nil
	}
	return (*p).value()
}

func optOf[T any](x any, f func(value.Struct) T) *T {
	s, ok := x.(value.Struct)
	if !ok {
		return nil
	}
	v := f(s)
	return &v
}

func elements(es []Element) any { return optList(es, Element.value) }

func str(s value.Struct, tag uint64) string {
	v, _ := s[tag].(string)
	return v
}

func (v *View) value() value.Struct {
	s := value.Struct{0: text(v.Title), 1: text(v.Summary), 2: text(v.Icon), 4: elements(v.Actions), 5: list(v.Body, Element.value), 6: text(v.Rest)}
	if v.Input != 0 {
		s[3] = v.Input
	}
	return s
}

func viewOf(s value.Struct) *View {
	v := &View{Title: str(s, 0), Summary: str(s, 1), Icon: str(s, 2), Actions: listOf(s[4], elementOf), Body: listOf(s[5], elementOf), Rest: str(s, 6)}
	v.Input, _ = s[3].(uint64)
	return v
}

func (e Element) value() value.Union {
	u := value.Union{Tag: e.Tag} // the codec refuses a tag the interface doesn't have
	switch e.Tag {
	case ElementText:
		u.Value = e.Text
	case ElementShow:
		u.Value = e.Show.value()
	case ElementForm:
		u.Value = e.Form.value()
	case ElementAction:
		u.Value = e.Action.value()
	case ElementLink:
		u.Value = e.Link.value()
	case ElementSection:
		u.Value = e.Section.value()
	case ElementCollection:
		u.Value = e.Collection.value()
	case ElementRecord:
		u.Value = e.Record.value()
	case ElementContent:
		u.Value = e.Content.value()
	case ElementMetric:
		u.Value = e.Metric.value()
	case ElementNotice:
		u.Value = e.Notice.value()
	case ElementTabs:
		u.Value = value.Struct{0: list(e.Tabs, Section.value)}
	case ElementEmbed:
		u.Value = e.Embed.value()
	}
	return u
}

func elementOf(x any) Element {
	u := x.(value.Union)
	e := Element{Tag: u.Tag}
	if u.Tag == ElementText {
		e.Text = u.Value.(string)
		return e
	}
	s, ok := u.Value.(value.Struct) // a variant this version doesn't know is raw
	if !ok {
		return e
	}
	switch u.Tag {
	case ElementShow:
		e.Show = showOf(s)
	case ElementForm:
		e.Form = formOf(s)
	case ElementAction:
		e.Action = actionOf(s)
	case ElementLink:
		e.Link = linkOf(s)
	case ElementSection:
		e.Section = sectionOf(s)
	case ElementCollection:
		e.Collection = collectionOf(s)
	case ElementRecord:
		e.Record = recordOf(s)
	case ElementContent:
		e.Content = contentOf(s)
	case ElementMetric:
		e.Metric = metricOf(s)
	case ElementNotice:
		e.Notice = noticeOf(s)
	case ElementTabs:
		e.Tabs = listOf(s[0], func(x any) Section { return sectionOf(x.(value.Struct)) })
	case ElementEmbed:
		e.Embed = embedOf(s)
	}
	return e
}

func (c Call) value() value.Struct {
	s := value.Struct{0: c.Method}
	if c.Set != nil {
		s[1] = list(c.Set, Assign.value)
	}
	return s
}

func callOf(x any) Call {
	s := x.(value.Struct)
	return Call{Method: s[0].(uint64), Set: listOf(s[1], assignOf)}
}

func optCall(x any) *Call {
	if x == nil {
		return nil
	}
	c := callOf(x)
	return &c
}

func callPtr(c *Call) any {
	if c == nil {
		return nil
	}
	return c.value()
}

func (a Assign) value() value.Struct {
	return value.Struct{0: pathValue(a.To), 1: a.From.value()}
}

func assignOf(x any) Assign {
	s := x.(value.Struct)
	return Assign{To: pathOf(s[0]), From: sourceOf(s[1])}
}

func (s Source) value() value.Union {
	u := value.Union{Tag: s.Tag}
	switch s.Tag {
	case SourceItem, SourceInput:
		u.Value = pathValue(s.Path)
	case SourceValue:
		u.Value = s.Value.value()
	}
	return u
}

func sourceOf(x any) Source {
	u := x.(value.Union)
	s := Source{Tag: u.Tag}
	switch u.Tag {
	case SourceItem, SourceInput:
		s.Path = pathOf(u.Value)
	case SourceValue:
		s.Value = literalOf(u.Value)
	}
	return s
}

func (l Literal) value() value.Union {
	u := value.Union{Tag: l.Tag}
	switch l.Tag {
	case LiteralBool:
		u.Value = l.Bool
	case LiteralInt:
		u.Value = l.Int
	case LiteralText:
		u.Value = l.Text
	}
	return u
}

func literalOf(x any) Literal {
	u := x.(value.Union)
	l := Literal{Tag: u.Tag}
	switch u.Tag {
	case LiteralBool:
		l.Bool = u.Value.(bool)
	case LiteralInt:
		l.Int = u.Value.(int64)
	case LiteralText:
		l.Text = u.Value.(string)
	}
	return l
}

func (s Show) value() value.Struct {
	r := value.Struct{}
	set(r, 0, callPtr(s.Call))
	set(r, 1, opt(s.Display))
	return r
}

func showOf(s value.Struct) Show {
	return Show{Call: optCall(s[0]), Display: optOf(s[1], displayOf)}
}

func (d Display) value() value.Struct {
	s := value.Struct{0: optPath(d.Path), 1: paths(d.Fields), 2: flag(d.Latest), 3: elements(d.Each), 4: optPath(d.Key), 5: optPath(d.Remove)}
	return s
}

func displayOf(s value.Struct) Display {
	d := Display{Path: pathOf(s[0]), Fields: listOf(s[1], pathOf), Each: listOf(s[3], elementOf), Key: pathOf(s[4]), Remove: pathOf(s[5])}
	d.Latest, _ = s[2].(bool)
	return d
}

func (a Action) value() value.Struct {
	return value.Struct{0: a.Call.value(), 1: text(a.Label), 2: text(a.Icon), 3: enum(a.Intent), 4: text(a.Confirm), 5: opt(a.Result), 6: opt(a.Then)}
}

func actionOf(s value.Struct) Action {
	return Action{Call: callOf(s[0]), Label: str(s, 1), Icon: str(s, 2), Intent: enumOf[Intent](s[3]), Confirm: str(s, 4),
		Result: optOf(s[5], displayOf), Then: optOf(s[6], linkOf)}
}

func (f Form) value() value.Struct {
	s := f.Action.value()
	set(s, 7, optList(f.Fields, FormField.value))
	set(s, 8, callPtr(f.Load))
	set(s, 9, optList(f.Initial, Assign.value))
	return s
}

func formOf(s value.Struct) Form {
	return Form{Action: actionOf(s), Fields: listOf(s[7], func(x any) FormField { return formFieldOf(x.(value.Struct)) }),
		Load: optCall(s[8]), Initial: listOf(s[9], assignOf)}
}

func (f FormField) value() value.Struct {
	return value.Struct{0: pathValue(f.Path), 1: text(f.Label), 2: text(f.Help), 3: enum(f.Control), 4: opt(f.Options)}
}

func formFieldOf(s value.Struct) FormField {
	return FormField{Path: pathOf(s[0]), Label: str(s, 1), Help: str(s, 2), Control: enumOf[Control](s[3]), Options: optOf(s[4], collectionOf)}
}

func (l ViewLink) value() value.Struct {
	s := value.Struct{0: l.View, 1: text(l.Label), 2: text(l.Icon)}
	if l.Input != nil {
		in := value.Struct{1: list(l.Input.Set, Assign.value)}
		if l.Input.Type != 0 {
			in[0] = l.Input.Type
		}
		s[3] = in
	}
	if l.Facet != nil {
		s[4] = l.Facet.value()
	}
	return s
}

func linkOf(s value.Struct) ViewLink {
	l := ViewLink{View: s[0].(string), Label: str(s, 1), Icon: str(s, 2)}
	if in, ok := s[3].(value.Struct); ok {
		l.Input = &ViewInput{Set: listOf(in[1], assignOf)}
		l.Input.Type, _ = in[0].(uint64)
	}
	if s[4] != nil {
		f := sourceOf(s[4])
		l.Facet = &f
	}
	return l
}

func (g Section) value() value.Struct {
	return value.Struct{0: text(g.Title), 1: text(g.Summary), 2: text(g.Icon), 3: flag(g.Collapsed), 4: list(g.Body, Element.value)}
}

func sectionOf(s value.Struct) Section {
	g := Section{Title: str(s, 0), Summary: str(s, 1), Icon: str(s, 2), Body: listOf(s[4], elementOf)}
	g.Collapsed, _ = s[3].(bool)
	return g
}

func (c Collection) value() value.Struct {
	return value.Struct{0: callPtr(c.Call), 1: optPath(c.Path), 2: optPath(c.Key), 3: optPath(c.Remove), 4: opt(c.Item), 5: paths(c.Columns),
		6: enum(c.Layout), 7: optPath(c.Parent), 8: optPath(c.Group), 9: opt(c.Open), 10: elements(c.Actions), 11: opt(c.Add),
		12: optPath(c.Query), 13: optList(c.Filters, FormField.value), 14: opt(c.Page), 15: text(c.Empty)}
}

func collectionOf(s value.Struct) Collection {
	return Collection{Call: optCall(s[0]), Path: pathOf(s[1]), Key: pathOf(s[2]), Remove: pathOf(s[3]), Item: optOf(s[4], itemOf),
		Columns: listOf(s[5], pathOf), Layout: enumOf[Layout](s[6]), Parent: pathOf(s[7]), Group: pathOf(s[8]), Open: optOf(s[9], linkOf),
		Actions: listOf(s[10], elementOf), Add: optOf(s[11], formOf), Query: pathOf(s[12]),
		Filters: listOf(s[13], func(x any) FormField { return formFieldOf(x.(value.Struct)) }), Page: optOf(s[14], pagingOf), Empty: str(s, 15)}
}

func (i Item) value() value.Struct {
	return value.Struct{0: optPath(i.Title), 1: optPath(i.Subtitle), 2: optPath(i.Summary), 3: optPath(i.Status), 4: optPath(i.Time),
		5: optPath(i.Person), 6: optPath(i.Image), 7: paths(i.Badges)}
}

func itemOf(s value.Struct) Item {
	return Item{Title: pathOf(s[0]), Subtitle: pathOf(s[1]), Summary: pathOf(s[2]), Status: pathOf(s[3]), Time: pathOf(s[4]),
		Person: pathOf(s[5]), Image: pathOf(s[6]), Badges: listOf(s[7], pathOf)}
}

func (p Paging) value() value.Struct {
	return value.Struct{0: pathValue(p.Token), 1: pathValue(p.Next)}
}

func pagingOf(s value.Struct) Paging { return Paging{Token: pathOf(s[0]), Next: pathOf(s[1])} }

func (r Record) value() value.Struct {
	return value.Struct{0: callPtr(r.Call), 1: optPath(r.Path), 2: opt(r.Item), 3: optList(r.Groups, FieldGroup.value), 4: elements(r.Actions)}
}

func recordOf(s value.Struct) Record {
	return Record{Call: optCall(s[0]), Path: pathOf(s[1]), Item: optOf(s[2], itemOf),
		Groups: listOf(s[3], func(x any) FieldGroup { return fieldGroupOf(x.(value.Struct)) }), Actions: listOf(s[4], elementOf)}
}

func (g FieldGroup) value() value.Struct {
	return value.Struct{0: text(g.Title), 1: list(g.Fields, pathValue)}
}

func fieldGroupOf(s value.Struct) FieldGroup {
	return FieldGroup{Title: str(s, 0), Fields: listOf(s[1], pathOf)}
}

func (c Content) value() value.Struct {
	return value.Struct{0: callPtr(c.Call), 1: optPath(c.Path), 2: text(c.MediaType), 3: elements(c.Actions)}
}

func contentOf(s value.Struct) Content {
	return Content{Call: optCall(s[0]), Path: pathOf(s[1]), MediaType: str(s, 2), Actions: listOf(s[3], elementOf)}
}

func (m Metric) value() value.Struct {
	return value.Struct{0: callPtr(m.Call), 1: optPath(m.Path), 2: text(m.Label), 3: optPath(m.Of)}
}

func metricOf(s value.Struct) Metric {
	return Metric{Call: optCall(s[0]), Path: pathOf(s[1]), Label: str(s, 2), Of: pathOf(s[3])}
}

func (n Notice) value() value.Struct {
	return value.Struct{0: uint64(n.Tone), 1: text(n.Title), 2: n.Text}
}

func noticeOf(s value.Struct) Notice {
	return Notice{Tone: enumOf[Tone](s[0]), Title: str(s, 1), Text: str(s, 2)}
}
