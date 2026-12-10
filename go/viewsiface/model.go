package viewsiface

import "github.com/aiviarium/sparrow/go/value"

// The model of a view (sparrow.views.model) as plain Go types. Each
// converts to and from a Sparrow value of its type in the interface. A text
// that is empty, a nil pointer and a false flag are left out of the value; a
// nil slice is a list left out, and a slice that isn't nil but empty an empty
// list.

// The variant tags of Element, Source and Literal.
const (
	ElementText uint64 = iota
	ElementShow
	ElementForm
	ElementAction
	ElementLink
	ElementGroup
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

// View is what a renderer draws for one facet (sparrow.views.model.view).
type View struct {
	Title string // the facet's when empty
	Input uint64 // the TypeId of the view's input; none when 0
	Body  []Element
}

// Element is one part of a view: Tag names the variant, and the field of the
// same name holds it (Form for both ElementForm and ElementAction).
type Element struct {
	Tag   uint64
	Text  string
	Show  Show
	Form  Form
	Link  ViewLink
	Group Group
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

// Form is a call a person or an agent makes from a view: an ElementForm asks
// for the input, an ElementAction only has a button.
type Form struct {
	Call    Call
	Label   string
	Confirm string
	Result  *Display
	Then    *ViewLink
}

// ViewLink is a way to another view of the same facet.
type ViewLink struct {
	View  string // the facet's main view when empty
	Label string
	Input *ViewInput
}

// ViewInput is the input a link opens a view with.
type ViewInput struct {
	Type uint64
	Set  []Assign
}

// Group is elements that belong together, under a title.
type Group struct {
	Title string
	Body  []Element
}

func list[T, R any](xs []T, f func(T) R) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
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

func pathValue(p []uint64) []any {
	return list(p, func(t uint64) any { return t })
}

func pathOf(x any) []uint64 { return listOf(x, func(t any) uint64 { return t.(uint64) }) }

func (v *View) value() value.Struct {
	s := value.Struct{0: text(v.Title), 2: list(v.Body, Element.value)}
	if v.Input != 0 {
		s[1] = v.Input
	}
	return s
}

func viewOf(s value.Struct) *View {
	v := &View{Body: listOf(s[2], elementOf)}
	v.Title, _ = s[0].(string)
	v.Input, _ = s[1].(uint64)
	return v
}

func (e Element) value() value.Union {
	u := value.Union{Tag: e.Tag} // the codec refuses a tag the interface doesn't have
	switch e.Tag {
	case ElementText:
		u.Value = e.Text
	case ElementShow:
		u.Value = e.Show.value()
	case ElementForm, ElementAction:
		u.Value = e.Form.value()
	case ElementLink:
		u.Value = e.Link.value()
	case ElementGroup:
		u.Value = e.Group.value()
	}
	return u
}

func elementOf(x any) Element {
	u := x.(value.Union)
	e := Element{Tag: u.Tag}
	switch u.Tag {
	case ElementText:
		e.Text = u.Value.(string)
	case ElementShow:
		e.Show = showOf(u.Value.(value.Struct))
	case ElementForm, ElementAction:
		e.Form = formOf(u.Value.(value.Struct))
	case ElementLink:
		e.Link = linkOf(u.Value.(value.Struct))
	case ElementGroup:
		e.Group = groupOf(u.Value.(value.Struct))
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
	if s.Call != nil {
		r[0] = s.Call.value()
	}
	if s.Display != nil {
		r[1] = s.Display.value()
	}
	return r
}

func showOf(s value.Struct) Show {
	var r Show
	if x, ok := s[0]; ok {
		c := callOf(x)
		r.Call = &c
	}
	r.Display = displayOf(s[1])
	return r
}

func (d *Display) value() value.Struct {
	s := value.Struct{}
	if d.Path != nil {
		s[0] = pathValue(d.Path)
	}
	if d.Fields != nil {
		s[1] = list(d.Fields, pathValue)
	}
	if d.Latest {
		s[2] = true
	}
	if d.Each != nil {
		s[3] = list(d.Each, Element.value)
	}
	if d.Key != nil {
		s[4] = pathValue(d.Key)
	}
	if d.Remove != nil {
		s[5] = pathValue(d.Remove)
	}
	return s
}

func displayOf(x any) *Display {
	s, ok := x.(value.Struct)
	if !ok {
		return nil
	}
	d := &Display{Path: pathOf(s[0]), Fields: listOf(s[1], pathOf), Each: listOf(s[3], elementOf), Key: pathOf(s[4]), Remove: pathOf(s[5])}
	d.Latest, _ = s[2].(bool)
	return d
}

func (f Form) value() value.Struct {
	s := value.Struct{0: f.Call.value(), 1: text(f.Label), 2: text(f.Confirm)}
	if f.Result != nil {
		s[3] = f.Result.value()
	}
	if f.Then != nil {
		s[4] = f.Then.value()
	}
	return s
}

func formOf(s value.Struct) Form {
	f := Form{Call: callOf(s[0]), Result: displayOf(s[3])}
	f.Label, _ = s[1].(string)
	f.Confirm, _ = s[2].(string)
	f.Then = linkPtr(s[4])
	return f
}

func (l ViewLink) value() value.Struct {
	s := value.Struct{0: l.View, 1: text(l.Label)}
	if l.Input != nil {
		s[2] = value.Struct{0: l.Input.Type, 1: list(l.Input.Set, Assign.value)}
	}
	return s
}

func linkOf(s value.Struct) ViewLink {
	l := ViewLink{View: s[0].(string)}
	l.Label, _ = s[1].(string)
	if in, ok := s[2].(value.Struct); ok {
		l.Input = &ViewInput{Type: in[0].(uint64), Set: listOf(in[1], assignOf)}
	}
	return l
}

func linkPtr(x any) *ViewLink {
	s, ok := x.(value.Struct)
	if !ok {
		return nil
	}
	l := linkOf(s)
	return &l
}

func (g Group) value() value.Struct {
	return value.Struct{0: text(g.Title), 1: list(g.Body, Element.value)}
}

func groupOf(s value.Struct) Group {
	g := Group{Body: listOf(s[1], elementOf)}
	g.Title, _ = s[0].(string)
	return g
}
