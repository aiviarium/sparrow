package rpc

// The elements of a named view beyond the core ones
// (sparrow.views.reactive.expansion). Each compiles to its typed variant of
// sparrow.views, offered as the one enhancement of a stack whose body is the
// variant's portable expansion into core elements: a renderer that supports
// the variant draws it, and any other the expansion, which keeps its
// information and its commands. The text of std/doc compiles to Markdown
// text, and an element the facet defines, `name(…): element`, to a stack with
// its capability and arguments around its fallback, which expands in turn
// (sparrow.views.reactive.custom_elements).
//
// A body is compiled once. The expansion holds it as compiled, ids and all;
// the enhancement holds a copy without the ids of the elements in it, so no
// id stands twice in a view, and the element's own id and condition are the
// stack's, which every renderer draws.

import (
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/project"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// enhance compiles an element other than a core one.
func (r *reactive) enhance(n *reactiveNode) []viewsiface.Element {
	switch n.Kind {
	case "section":
		return r.sectionEl(n)
	case "details":
		return r.detailsEl(n)
	case "note", "tip", "warning", "danger", "notice":
		return r.noticeEl(n)
	case "divider":
		return r.dividerEl(n)
	case "tabs":
		return r.tabsEl(n)
	case "collection":
		return r.collectionEl(n, 0)
	case "table":
		if n.has("of") {
			return r.collectionEl(n, viewsiface.LayoutTable)
		}
		return r.tableEl(n)
	case "record":
		return r.recordEl(n)
	case "metric":
		return r.metricEl(n)
	case "content":
		return r.contentEl(n)
	case "icon":
		return r.iconEl(n)
	case "grid":
		return r.gridEl(n)
	case "card":
		return r.cardEl(n)
	case "menu":
		return r.menuEl(n)
	case "split":
		return r.splitEl(n)
	case "embed":
		return r.embedEl(n)
	case "media", "image":
		return r.mediaEl(n)
	case "figure":
		return r.figureEl(n)
	case "p", "quote", "list", "code", "math":
		return r.blockEl(n)
	case "em", "strong", "strike", "kbd", "span", "abbr", "sub", "sup", "ref", "footnote":
		var m mdText
		r.inline(&m, []*reactiveNode{n})
		return []viewsiface.Element{m.el(viewsiface.Common{}, 0)}
	case "link":
		return []viewsiface.Element{viewsiface.El(r.linkEl(n))}
	}
	if where, ok := enhanceInside[n.Kind]; ok {
		r.errorAt(n.At, "<%s> stands inside %s", n.Kind, where)
		return nil
	}
	if def := r.elementDef(n.Kind); def != nil {
		return r.custom(n, def)
	}
	r.errorAt(n.At, "<%s> is no element of a view, and %s defines no element %s: define it as %s(…): element { capability = \"…\" fallback {{ … }} }", n.Kind, r.f.Name, n.Kind, n.Kind)
	return nil
}

// enhanceInside names where an element that belongs to another stands.
var enhanceInside = map[string]string{
	"tab": "<tabs>", "pane": "<split>", "item": "<collection> or <list>", "entry": "<collection> or <record>",
	"group": "<record>", "title": "<section>, <details>, <card> or a notice", "caption": "<figure>",
	"row": "<table>", "cell": "<table>", "fallback": "the definition of an element",
}

// --- the stack an enhancement stands in ---

// offer is a variant, which v points to, as the one enhancement of a stack
// whose body is its portable expansion. The variant's id and condition are
// the stack's.
func (r *reactive) offer(v any, portable []viewsiface.Element) []viewsiface.Element {
	cm := lift(v)
	el := viewsiface.El(bare(reflect.ValueOf(v).Elem(), false).Interface())
	if len(portable) == 0 {
		portable = []viewsiface.Element{viewsiface.El(viewsiface.Text{})}
	}
	return []viewsiface.Element{viewsiface.El(viewsiface.Stack{Common: cm, Body: portable,
		Enhancements: []viewsiface.Enhancement{{Requires: requires(el), Body: []viewsiface.Element{el}}}})}
}

// plainStack is elements in a stack that offers no enhancement, with the id
// and condition of the variant v points to.
func plainStack(v any, body []viewsiface.Element) []viewsiface.Element {
	if len(body) == 0 {
		body = []viewsiface.Element{viewsiface.El(viewsiface.Text{})}
	}
	return []viewsiface.Element{viewsiface.El(viewsiface.Stack{Common: lift(v), Body: body})}
}

// lift takes the id and condition of the variant v points to.
func lift(v any) viewsiface.Common {
	f := reflect.ValueOf(v).Elem().FieldByName("Common")
	if !f.IsValid() {
		return viewsiface.Common{}
	}
	cm := f.Interface().(viewsiface.Common)
	f.SetZero()
	return cm
}

var (
	elementType = reflect.TypeFor[viewsiface.Element]()
	commonType  = reflect.TypeFor[viewsiface.Common]()
	tabsType    = reflect.TypeFor[viewsiface.Tabs]()
)

// bare is a deep copy of v, without the ids of the elements it holds, once
// strip is set, and without the state of their tabs, whose sections then have
// no ids to show.
func bare(v reflect.Value, strip bool) reflect.Value {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		p := reflect.New(v.Type().Elem())
		p.Elem().Set(bare(v.Elem(), strip))
		return p
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		s := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := range v.Len() {
			s.Index(i).Set(bare(v.Index(i), strip))
		}
		return s
	case reflect.Struct:
		out := reflect.New(v.Type()).Elem()
		out.Set(v)
		inner := strip || v.Type() == elementType
		for i := range v.NumField() {
			if out.Field(i).CanSet() {
				out.Field(i).Set(bare(v.Field(i), inner))
			}
		}
		switch {
		case strip && v.Type() == commonType:
			out.FieldByName("ID").SetString("")
		case strip && v.Type() == tabsType:
			out.FieldByName("State").SetString("")
		}
		return out
	}
	return v
}

// variantNames are the names of the variants of Element by their tags.
var variantNames = sync.OnceValue(func() map[uint64]string {
	out := map[uint64]string{}
	for _, m := range membersOf(elementType) {
		out[m.tag] = m.name
	}
	return out
})

// requires is the capabilities an enhancement's element needs: the variants
// it holds that aren't core, but within the stacks in it, which a renderer
// resolves in turn.
func requires(el viewsiface.Element) []string {
	out := []string{}
	var visit func(v reflect.Value)
	visit = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer:
			if !v.IsNil() {
				visit(v.Elem())
			}
		case reflect.Slice:
			for i := range v.Len() {
				visit(v.Index(i))
			}
		case reflect.Struct:
			if v.Type() != elementType {
				for i := range v.NumField() {
					visit(v.Field(i))
				}
				return
			}
			tag := v.Field(0).Uint()
			if tag == viewsiface.ElementStack {
				return
			}
			if name := variantNames()[tag]; !viewsiface.Core(tag) && !slices.Contains(out, name) {
				out = append(out, name)
			}
			for _, m := range membersOf(elementType) {
				if m.tag == tag {
					visit(v.FieldByIndex(m.index))
				}
			}
		}
	}
	visit(reflect.ValueOf(el))
	return out
}

// --- what elements share ---

// own is the id of an element compiled without attributes of the model.
func (r *reactive) own(n *reactiveNode) viewsiface.Common {
	if n.ID == "" {
		return viewsiface.Common{}
	}
	site := n.IDAt
	if site == nil {
		site = n.At
	}
	r.elementID(site, n.ID)
	return viewsiface.Common{ID: n.ID}
}

// slots takes the children of the kinds named out of a body, and returns
// them by kind and the rest.
func slots(n *reactiveNode, kinds ...string) (map[string][]*reactiveNode, []*reactiveNode) {
	got := map[string][]*reactiveNode{}
	var rest []*reactiveNode
	for _, x := range n.Body {
		if slices.Contains(kinds, x.Kind) {
			got[x.Kind] = append(got[x.Kind], x)
		} else {
			rest = append(rest, x)
		}
	}
	return got, rest
}

// labelled reads the attributes names of n, each text, into the members of
// the struct dst points to by their names: as text, or as a value known when
// the view is built, as the parameter of an element given as text.
func (r *reactive) labelled(n *reactiveNode, dst any, names ...string) {
	rv := reflect.ValueOf(dst).Elem()
	for _, m := range membersOf(rv.Type()) {
		a := n.named(m.name)
		if a == nil || !slices.Contains(names, m.name) {
			continue
		}
		f := rv.FieldByIndex(m.index)
		if a.Value == nil {
			r.errorAt(a.At, "%s of <%s> is text", a.Name, n.Kind)
			continue
		}
		if s, ok := resolve.StringValue(a.Value.Syntax()); ok {
			f.SetString(s)
			continue
		}
		b, ok := r.eval(a.Value)
		switch {
		case !ok:
		case b.src.Tag == viewsiface.SourceValue && b.src.Value.Tag == viewsiface.LiteralText:
			f.SetString(b.src.Value.Text)
		default:
			r.errorf(a.Value, "%s of <%s> is text known when the view is built", a.Name, n.Kind)
		}
	}
}

// titled reads a <title> child into dst, which an attribute may have set.
func (r *reactive) titled(dst *string, titles []*reactiveNode, n *reactiveNode) {
	for _, t := range titles {
		r.only(t, 0)
		if *dst != "" {
			r.errorAt(t.At, "<%s> has a title already", n.Kind)
			continue
		}
		*dst = r.label(t.Body, t)
	}
}

// actionsOf compiles <actions> children: the commands an element offers.
func (r *reactive) actionsOf(as []*reactiveNode) []viewsiface.Element {
	var out []viewsiface.Element
	for _, a := range as {
		r.only(a, 0)
		out = append(out, r.contents(a.Body)...)
	}
	return out
}

// headed is the portable form of a titled container: its title, its
// summary, its body and its actions, in order.
func headed(title string, role viewsiface.TextRole, summary string, body, actions []viewsiface.Element) []viewsiface.Element {
	var out []viewsiface.Element
	if title != "" {
		out = append(out, viewsiface.El(viewsiface.Text{Text: title, Role: role}))
	}
	if summary != "" {
		out = append(out, viewsiface.El(viewsiface.Text{Text: summary}))
	}
	out = append(out, body...)
	return append(out, actions...)
}

// synthState declares a value of state that an expansion keeps itself, by a
// name the view has for nothing else.
func (r *reactive) synthState(base string, typ uint64, initial viewsiface.Literal) string {
	taken := func(name string) bool {
		_, ok := r.state[name]
		return ok || r.has(name)
	}
	name := base
	for i := 2; taken(name); i++ {
		name = base + "_" + strconv.Itoa(i)
	}
	r.state[name] = viewState{ref: builtinRef(typ)}
	src := viewsiface.Source{Tag: viewsiface.SourceValue, Value: initial}
	r.out.State = append(r.out.State, viewsiface.State{Name: name, Type: typ, Initial: &src})
	return name
}

// stateIs is the condition that a value of state is a literal.
func stateIs(name string, l viewsiface.Literal) viewsiface.Condition {
	return viewsiface.Condition{Tag: viewsiface.ConditionCompare, Compare: viewsiface.Comparison{
		Source: viewsiface.Source{Tag: viewsiface.SourceState, State: viewsiface.StateRef{Name: name}}, Value: l}}
}

func textLit(s string) viewsiface.Literal {
	return viewsiface.Literal{Tag: viewsiface.LiteralText, Text: s}
}

// --- containers ---

// sectionEl compiles <section>: elements under a title, with <actions>.
func (r *reactive) sectionEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Section
	r.attrs(n, &out, "title")
	r.labelled(n, &out, "title")
	got, rest := slots(n, "title", "actions")
	r.titled(&out.Title, got["title"], n)
	out.Body = r.contents(rest)
	out.Actions = r.actionsOf(got["actions"])
	return r.offer(&out, headed(out.Title, viewsiface.TextHeading, out.Summary, out.Body, out.Actions))
}

// detailsEl compiles <details>: a collapsed section. Its expansion is a
// toggle and the body, drawn only while the toggle is on, so a closed one
// makes no calls.
func (r *reactive) detailsEl(n *reactiveNode) []viewsiface.Element {
	out := viewsiface.Section{Collapsed: true}
	r.attrs(n, &out, "title")
	r.labelled(n, &out, "title")
	got, rest := slots(n, "title", "actions")
	r.titled(&out.Title, got["title"], n)
	out.Body = r.contents(rest)
	out.Actions = r.actionsOf(got["actions"])
	label := out.Title
	if label == "" {
		label = "Details"
	}
	open := r.synthState("details_open", schema.TypeBool, viewsiface.Literal{Tag: viewsiface.LiteralBool})
	shown := stateIs(open, viewsiface.Literal{Tag: viewsiface.LiteralBool, Bool: true})
	portable := []viewsiface.Element{
		viewsiface.El(viewsiface.Input{State: open, Label: label, Control: viewsiface.ControlToggle}),
		viewsiface.El(viewsiface.Stack{Common: viewsiface.Common{When: &shown}, Body: headed("", 0, out.Summary, out.Body, out.Actions)}),
	}
	return r.offer(&out, portable)
}

// noticeTones are the tones of the notices of std/doc.
var noticeTones = map[string]viewsiface.Tone{
	"note": viewsiface.ToneInfo, "tip": viewsiface.TonePositive, "warning": viewsiface.ToneCaution, "danger": viewsiface.ToneCritical,
}

// noticeEl compiles a notice: <note>, <tip>, <warning>, <danger>, or
// <notice tone="…">. Its text is Markdown, and the commands in it its
// actions. Its expansion is the text as a quote, its title first.
func (r *reactive) noticeEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Notice
	r.labelled(n, &out, "title")
	if n.Kind == "notice" {
		r.attrs(n, &out, "title")
		if out.Tone == 0 {
			out.Tone = viewsiface.ToneNeutral
		}
	} else {
		r.attrs(n, &out, "tone", "title")
		if n.has("tone") {
			r.errorAt(n.site("tone"), "<%s> has its tone: write <notice tone=…> for another", n.Kind)
		}
		out.Tone = noticeTones[n.Kind]
	}
	got, rest := slots(n, "title", "actions")
	r.titled(&out.Title, got["title"], n)
	var texts []*reactiveNode
	var commands, other []viewsiface.Element
	for _, x := range rest {
		switch x.Kind {
		case "":
			texts = append(texts, x)
		case "button", "open", "form", "menu":
			commands = append(commands, r.compile(x)...)
		default:
			other = append(other, r.compile(x)...)
		}
	}
	text, parts := r.parts(texts...)
	if out.Text == "" {
		out.Text = text
	}
	out.Actions = append(r.actionsOf(got["actions"]), commands...)
	var m mdText
	if out.Title != "" {
		m.lit("**" + out.Title + "** ")
	}
	m.add(out.Text, parts)
	portable := append([]viewsiface.Element{m.el(viewsiface.Common{}, viewsiface.TextQuote)}, other...)
	portable = append(portable, out.Actions...)
	if parts != nil || len(other) > 0 {
		// A notice holds Markdown alone: values and other elements are
		// drawn by its expansion.
		return plainStack(&out, portable)
	}
	return r.offer(&out, portable)
}

// dividerEl compiles <divider>: a line, with a label.
func (r *reactive) dividerEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Divider
	r.attrs(n, &out, "label")
	r.labelled(n, &out, "label")
	r.empty(n)
	fallback := viewsiface.Text{Text: "---"}
	if out.Label != "" {
		fallback = viewsiface.Text{Text: out.Label, Role: viewsiface.TextCaption}
	}
	return r.offer(&out, []viewsiface.Element{viewsiface.El(fallback)})
}

// tabsEl compiles <tabs> of <tab>s, sections one of which is shown, by
// state={name} where the view keeps which. Its expansion chooses the tab
// shown by a choice, and draws only that one's body, so the others make no
// calls.
func (r *reactive) tabsEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Tabs
	r.attrs(n, &out, "state")
	if e := n.attr("state"); e != nil {
		if name, ok := r.stateTarget(e, n, "state"); ok {
			out.State = name
			r.holds(e, name, at(builtinRef(schema.TypeString)), "the id of the tab shown")
		}
	}
	out.Tabs = []viewsiface.Section{}
	ids := true
	for _, x := range n.Body {
		if x.Kind != "tab" {
			r.errorAt(x.At, "<tabs> holds <tab>s")
			continue
		}
		var s viewsiface.Section
		r.attrs(x, &s, "title")
		r.labelled(x, &s, "title")
		got, rest := slots(x, "title", "actions")
		r.titled(&s.Title, got["title"], x)
		s.Body = r.contents(rest)
		s.Actions = r.actionsOf(got["actions"])
		ids = ids && s.ID != ""
		out.Tabs = append(out.Tabs, s)
	}
	if len(out.Tabs) == 0 {
		r.errorAt(n.At, "<tabs> holds a <tab> at least")
		return nil
	}
	if out.State != "" && !ids {
		r.errorAt(n.site("state"), "the state of <tabs> holds the id of the tab shown: give each <tab> an id")
	}
	values := make([]string, len(out.Tabs))
	for i, s := range out.Tabs {
		if values[i] = s.ID; !ids {
			values[i] = strconv.Itoa(i + 1)
		}
	}
	shown := out.State
	if shown == "" {
		shown = r.synthState("shown_tab", schema.TypeString, textLit(values[0]))
		if ids {
			out.State = shown
		}
	}
	choice := viewsiface.Input{State: shown, Control: viewsiface.ControlChoice}
	portable := []viewsiface.Element{{}}
	for i, s := range out.Tabs {
		label := s.Title
		if label == "" {
			label = values[i]
		}
		choice.Choices = append(choice.Choices, viewsiface.Choice{Value: textLit(values[i]), Label: label})
		when := stateIs(shown, textLit(values[i]))
		if i == 0 { // also while nothing is chosen
			unset := viewsiface.Condition{Tag: viewsiface.ConditionHolds, Holds: viewsiface.Source{Tag: viewsiface.SourceState, State: viewsiface.StateRef{Name: shown}}}
			when = viewsiface.Condition{Tag: viewsiface.ConditionAny, Any: []viewsiface.Condition{when, *not(unset)}}
		}
		portable = append(portable, viewsiface.El(viewsiface.Stack{Common: viewsiface.Common{When: &when},
			Body: headed("", 0, s.Summary, s.Body, s.Actions)}))
	}
	portable[0] = viewsiface.El(choice)
	return r.offer(&out, portable)
}

// gridEl compiles <grid>: elements as tiles, which expand to a row that
// wraps.
func (r *reactive) gridEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Grid
	r.attrs(n, &out)
	out.Body = r.contents(n.Body)
	return r.offer(&out, []viewsiface.Element{viewsiface.El(viewsiface.Stack{
		Axis: viewsiface.AxisHorizontal, Wrap: true, Density: out.Density, Body: out.Body})})
}

// cardEl compiles <card>: elements framed as one thing, with a title and
// <actions>.
func (r *reactive) cardEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Card
	r.attrs(n, &out, "title")
	r.labelled(n, &out, "title")
	got, rest := slots(n, "title", "actions")
	r.titled(&out.Title, got["title"], n)
	out.Body = r.contents(rest)
	out.Actions = r.actionsOf(got["actions"])
	return r.offer(&out, headed(out.Title, viewsiface.TextSubheading, out.Summary, out.Body, out.Actions))
}

// menuEl compiles <menu label="…">: commands behind one button, which
// expand to a row of them.
func (r *reactive) menuEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Menu
	r.attrs(n, &out, "label")
	r.labelled(n, &out, "label")
	if out.Label == "" {
		r.errorAt(n.At, "<menu> has a label: <menu label=\"…\">")
	}
	out.Items = r.contents(n.Body)
	if len(out.Items) == 0 {
		r.errorAt(n.At, "<menu> holds the commands it offers")
		return nil
	}
	return r.offer(&out, []viewsiface.Element{viewsiface.El(viewsiface.Stack{
		Axis: viewsiface.AxisHorizontal, Wrap: true, Body: out.Items})})
}

// splitEl compiles <split> of <pane>s: panes side by side, which expand to
// one after another.
func (r *reactive) splitEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Split
	r.attrs(n, &out)
	var portable []viewsiface.Element
	for _, x := range n.Body {
		if x.Kind != "pane" {
			r.errorAt(x.At, "<split> holds <pane>s")
			continue
		}
		var p viewsiface.Pane
		r.attrs(x, &p, "title")
		r.labelled(x, &p, "title")
		got, rest := slots(x, "title")
		r.titled(&p.Title, got["title"], x)
		p.Body = r.contents(rest)
		out.Panes = append(out.Panes, p)
		portable = append(portable, viewsiface.El(viewsiface.Stack{Body: headed(p.Title, viewsiface.TextSubheading, "", p.Body, nil)}))
	}
	if len(out.Panes) == 0 {
		r.errorAt(n.At, "<split> holds a <pane> at least")
		return nil
	}
	return r.offer(&out, portable)
}

// embedEl compiles <embed web="…">: a web asset of the facet, whose body is
// what draws wherever it doesn't run, and which it needs.
func (r *reactive) embedEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Embed
	r.attrs(n, &out)
	if out.Web == "" {
		r.errorAt(n.At, "<embed> names the web asset it runs: <embed web=\"…\">")
	}
	out.Fallback = r.contents(n.Body)
	if len(out.Fallback) == 0 {
		r.errorAt(n.At, "<embed> holds what draws wherever its asset doesn't run")
		return nil
	}
	return r.offer(&out, out.Fallback)
}

// --- values ---

// mediaEl compiles <media url={…}/>, and <image src="…" alt="…"/> of
// std/doc: an image, a video or a sound, which expands to a link to it.
func (r *reactive) mediaEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Media
	if n.Kind == "image" {
		r.only(n, 0, "src", "alt")
		out.Common = r.own(n)
		out.Alt = r.str(n, "alt")
		if e := n.attr("src"); e != nil {
			if b, ok := r.eval(e); ok {
				out.URL = b.src
			}
		} else {
			r.errorAt(n.At, "<image> names its source: <image src=\"…\"/>")
		}
	} else {
		r.attrs(n, &out)
		if !n.has("url") {
			r.errorAt(n.At, "<media> names its URL: <media url=\"…\"/>")
		}
	}
	r.empty(n)
	label := out.Alt
	if label == "" {
		label = "Media"
	}
	url := out.URL
	return r.offer(&out, []viewsiface.Element{viewsiface.El(viewsiface.ViewLink{URL: &url, Label: label})})
}

// figureEl compiles <figure> of std/doc: its images, then its caption.
func (r *reactive) figureEl(n *reactiveNode) []viewsiface.Element {
	r.only(n, 0, "caption")
	out := viewsiface.Stack{Common: r.own(n)}
	got, rest := slots(n, "caption")
	out.Body = r.contents(rest)
	caption := r.str(n, "caption")
	for _, c := range got["caption"] {
		r.only(c, 0)
		var m mdText
		r.inline(&m, c.Body)
		if caption != "" {
			r.errorAt(c.At, "<figure> has a caption already")
		}
		out.Body = append(out.Body, m.el(viewsiface.Common{}, viewsiface.TextCaption))
	}
	if caption != "" {
		out.Body = append(out.Body, viewsiface.El(viewsiface.Text{Text: caption, Role: viewsiface.TextCaption}))
	}
	return []viewsiface.Element{viewsiface.El(out)}
}

// iconEl compiles <icon name="…"/>, which expands to its label.
func (r *reactive) iconEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Icon
	r.attrs(n, &out, "label")
	r.labelled(n, &out, "label")
	r.empty(n)
	if out.Name == "" {
		r.errorAt(n.At, "<icon> names its icon: <icon name=\"…\"/>")
	}
	return r.offer(&out, []viewsiface.Element{viewsiface.El(viewsiface.Text{Text: out.Label})})
}

// metricEl compiles <metric label="…" value={…}/>: one value drawn large,
// which expands to the value after its label.
func (r *reactive) metricEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Metric
	r.attrs(n, &out, "value", "label")
	r.labelled(n, &out, "label")
	r.empty(n)
	e := n.attr("value")
	if e == nil {
		r.errorAt(n.At, "<metric> names the value it draws: <metric value={…}/>")
		return nil
	}
	out.Call, out.From, _ = r.data(e)
	var portable []viewsiface.Element
	if out.From != nil {
		var m mdText
		if out.Label != "" {
			m.lit("**" + out.Label + ":** ")
		}
		m.src(*out.From)
		portable = []viewsiface.Element{m.el(viewsiface.Common{}, 0)}
	} else {
		if out.Label != "" {
			portable = append(portable, viewsiface.El(viewsiface.Text{Text: out.Label, Role: viewsiface.TextCaption}))
		}
		portable = append(portable, viewsiface.El(viewsiface.Show{Call: out.Call}))
	}
	return r.offer(&out, portable)
}

// contentEl compiles <content of={…}/>: a body of text or bytes drawn by its
// media type, with <actions>, which expands to the value shown.
func (r *reactive) contentEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Content
	r.attrs(n, &out, "of")
	e := n.attr("of")
	if e == nil {
		r.errorAt(n.At, "<content> names what it draws: <content of={…}/>")
		return nil
	}
	out.Call, out.From, _ = r.data(e)
	got, rest := slots(n, "actions")
	for _, x := range rest {
		r.errorAt(x.At, "<content> holds <actions>")
	}
	out.Actions = r.actionsOf(got["actions"])
	portable := append([]viewsiface.Element{viewsiface.El(viewsiface.Show{Call: out.Call, From: out.From})}, out.Actions...)
	return r.offer(&out, portable)
}

// recordEl compiles <record of={…}/>: one thing, its fields in <group>s,
// its parts in <entry>, and the <actions> it offers, with the thing at hand
// as the name as="…" gives. It expands to the value shown, with its fields
// and its actions.
func (r *reactive) recordEl(n *reactiveNode) []viewsiface.Element {
	var out viewsiface.Record
	r.attrs(n, &out, "of", "as")
	e := n.attr("of")
	if e == nil {
		r.errorAt(n.At, "<record> names what it draws: <record of={…}/>")
		return nil
	}
	var thing atHand
	out.Call, out.From, thing = r.data(e)
	var fields [][]uint64
	r.within(n.site("as"), r.str(n, "as"), binding{src: itemSrc(), typ: thing}, "inside a record, its thing is at hand", func() {
		for _, x := range n.Body {
			switch x.Kind {
			case "group":
				var g viewsiface.FieldGroup
				r.attrs(x, &g, "fields")
				r.empty(x)
				if e := x.attr("fields"); e != nil {
					g.Fields = r.fieldList(e, thing)
				} else {
					r.errorAt(x.At, "<group> names its fields: fields={[\"name\", …]}")
				}
				out.Groups = append(out.Groups, g)
				fields = append(fields, g.Fields...)
			case "entry":
				if out.Item != nil {
					r.errorAt(x.At, "<record> has one <entry>")
				}
				out.Item = r.entryOf(x, thing)
			case "actions":
				out.Actions = append(out.Actions, r.actionsOf([]*reactiveNode{x})...)
			default:
				r.errorAt(x.At, "<record> holds <group>, <entry> and <actions>")
			}
		}
	})
	show := viewsiface.Show{Call: out.Call, From: out.From}
	if len(out.Actions) > 0 && len(fields) == 0 {
		fields = allFields(thing)
	}
	if len(fields) > 0 || len(out.Actions) > 0 {
		show.Display = &viewsiface.Display{Fields: fields, Each: out.Actions}
	}
	return r.offer(&out, []viewsiface.Element{viewsiface.El(show)})
}

// fieldList reads a list of fields, as fields={["name", "meta.note"]}, of a
// thing of type thing, by their names.
func (r *reactive) fieldList(e ast.Expr, thing atHand) [][]uint64 {
	out := [][]uint64{}
	for _, y := range r.list(e, "fields") {
		p, _ := r.names(y, thing, "the thing")
		out = append(out, p)
	}
	return out
}

// allFields are the fields of a struct, each whole.
func allFields(thing atHand) [][]uint64 {
	t := through(thing.ref)
	if !thing.known() || t == nil || t.Kind != schema.KindStruct {
		return nil
	}
	var out [][]uint64
	for _, f := range t.Fields {
		out = append(out, []uint64{f.Tag})
	}
	return out
}

// entryOf reads <entry title="name" …/>: what plays which part in a thing's
// entry, each a field by its name.
func (r *reactive) entryOf(x *reactiveNode, thing atHand) *viewsiface.Item {
	it := &viewsiface.Item{}
	roles := []struct {
		name string
		dst  *[]uint64
	}{{"title", &it.Title}, {"subtitle", &it.Subtitle}, {"summary", &it.Summary}, {"status", &it.Status},
		{"time", &it.Time}, {"person", &it.Person}, {"image", &it.Image}}
	r.only(x, 0, "title", "subtitle", "summary", "status", "time", "person", "image", "badges")
	r.empty(x)
	for _, role := range roles {
		if e := x.attr(role.name); e != nil {
			*role.dst, _ = r.names(e, thing, "the thing")
		}
	}
	if e := x.attr("badges"); e != nil {
		it.Badges = r.fieldList(e, thing)
	}
	return it
}

// keyPath is the key of a thing of type thing: its field of role id, nil for
// a type with none (sparrow.views.descriptions.roles.key_type).
func (r *reactive) keyPath(thing atHand) ([]uint64, atHand) {
	t := through(thing.ref)
	if !thing.known() || t == nil || t.Kind != schema.KindStruct || t.def == nil {
		return nil, atHand{}
	}
	for tag, role := range viewsiface.Roles(r.f.typeDefs(), t.def) {
		if role != viewsiface.RoleID {
			continue
		}
		for _, f := range t.Fields {
			if f.Tag == tag {
				return []uint64{tag}, at(f.Type)
			}
		}
	}
	return nil, atHand{}
}

// collectionEl compiles <collection of={…}>, and <table of={…}> with the
// table's layout: things of one kind, kept by their key, chosen into
// select={name}, each drawn by its <item as="name">, its parts named by
// <entry>, opened by an <open> and offering <actions>, with the thing at hand
// as the name as="…" gives. It expands to a template over the things: each
// drawn by its item, or whole, with its link, its actions and a button that
// chooses it.
func (r *reactive) collectionEl(n *reactiveNode, layout viewsiface.Layout) []viewsiface.Element {
	var out viewsiface.Collection
	r.attrs(n, &out, "of", "key", "select", "searchable", "as", "columns", "group", "parent")
	if out.Layout == 0 {
		out.Layout = layout
	}
	if n.has("searchable") {
		out.Search = r.flag(n, "searchable")
	}
	e := n.attr("of")
	if e == nil {
		r.errorAt(n.At, "<%s> names the things it draws: <%s of={…}>", n.Kind, n.Kind)
		return nil
	}
	var typ atHand
	out.Call, out.From, typ = r.data(e)
	thing := r.itemOf(e.Syntax(), typ)
	var key atHand
	if k := n.attr("key"); k != nil {
		out.Key, key = r.names(k, thing, "each entry")
	} else {
		out.Key, key = r.keyPath(thing)
	}
	for _, p := range []struct {
		name string
		dst  *[]uint64
	}{{"group", &out.Group}, {"parent", &out.Parent}} {
		if x := n.attr(p.name); x != nil {
			*p.dst, _ = r.names(x, thing, "each entry")
		}
	}
	if x := n.attr("columns"); x != nil {
		out.Columns = r.fieldList(x, thing)
	}
	if x := n.attr("select"); x != nil {
		if name, ok := r.stateTarget(x, n, "select"); ok {
			sel := viewsiface.Selection{State: name, Many: r.state[name].many}
			r.selects(x, sel, key)
			out.Select = &sel
			if out.Key == nil {
				r.errorAt(n.site("select"), "a <%s> that chooses names the key of its things: key=\"…\"", n.Kind)
			}
		}
	}
	name := r.str(n, "as")
	r.within(n.site("as"), name, binding{src: itemSrc(), typ: thing}, "inside a collection, its thing is at hand", func() {
		for _, x := range n.Body {
			switch x.Kind {
			case "item":
				r.only(x, 0, "as")
				if out.Each != nil {
					r.errorAt(x.At, "<%s> has one <item>", n.Kind)
				}
				each := func() { out.Each = r.contents(x.Body) }
				if inner := r.str(x, "as"); inner != "" && inner != name {
					r.within(x.site("as"), inner, binding{src: itemSrc(), typ: thing}, "inside an item, its thing is at hand", each)
				} else {
					each()
				}
			case "entry":
				if out.Item != nil {
					r.errorAt(x.At, "<%s> has one <entry>", n.Kind)
				}
				out.Item = r.entryOf(x, thing)
			case "open":
				if out.Open != nil {
					r.errorAt(x.At, "<%s> opens one view", n.Kind)
				}
				l := r.openEl(x)
				out.Open = &l
			case "actions":
				out.Actions = append(out.Actions, r.actionsOf([]*reactiveNode{x})...)
			default:
				r.errorAt(x.At, "<%s> holds <item>, <entry>, <open> and <actions>", n.Kind)
			}
		}
	})
	return r.offer(&out, r.collectionExpansion(&out))
}

// collectionExpansion is the portable form of a collection.
func (r *reactive) collectionExpansion(c *viewsiface.Collection) []viewsiface.Element {
	show := viewsiface.Show{Call: c.Call, From: c.From}
	chooses := c.Select != nil && !c.Select.Many && c.Key != nil
	var row []viewsiface.Element
	if c.Each != nil {
		row = append(row, c.Each...)
	}
	if c.Open != nil {
		l := *c.Open
		if l.Label == "" && l.Parts == nil {
			l.Label = "Open"
		}
		row = append(row, viewsiface.El(l))
	}
	row = append(row, c.Actions...)
	if chooses {
		from := viewsiface.Source{Tag: viewsiface.SourceItem, Item: slices.Clone(c.Key)}
		row = append(row, viewsiface.El(viewsiface.Action{Command: viewsiface.Command{Label: "Select",
			Write: []viewsiface.Write{{State: c.Select.State, From: &from}}}}))
	}
	switch {
	case len(row) == 0:
		if c.Columns != nil {
			show.Display = &viewsiface.Display{Fields: c.Columns}
		}
	default:
		if c.Each == nil {
			row = append([]viewsiface.Element{viewsiface.El(viewsiface.Show{})}, row...)
		}
		if len(row) > 1 {
			row = []viewsiface.Element{viewsiface.El(viewsiface.Stack{Axis: viewsiface.AxisHorizontal, Wrap: true, Align: viewsiface.AlignCenter, Body: row})}
		}
		show.Display = &viewsiface.Display{Template: true, Key: c.Key, Each: row}
	}
	out := []viewsiface.Element{viewsiface.El(show)}
	if c.Empty != "" && c.From != nil {
		none := viewsiface.Condition{Tag: viewsiface.ConditionCompare, Compare: viewsiface.Comparison{
			Source: viewsiface.Source{Tag: viewsiface.SourceCompute, Compute: &viewsiface.Expression{Op: "size", Args: []viewsiface.Source{*c.From}}},
			Value:  viewsiface.Literal{Tag: viewsiface.LiteralInt}}}
		out = append(out, viewsiface.El(viewsiface.Text{Common: viewsiface.Common{When: &none}, Text: c.Empty}))
	}
	return out
}

// --- the text of std/doc ---

// mdText is Markdown being written, with the values in it as parts.
type mdText struct {
	b     strings.Builder
	parts []viewsiface.Source
	data  bool
}

func (m *mdText) lit(s string) {
	if s == "" {
		return
	}
	m.b.WriteString(s)
	m.parts = append(m.parts, viewsiface.Source{Tag: viewsiface.SourceValue, Value: textLit(s)})
}

func (m *mdText) src(s viewsiface.Source) {
	m.b.WriteString("…")
	m.parts = append(m.parts, s)
	m.data = true
}

// add writes text, and the parts it stands for where it has any.
func (m *mdText) add(text string, parts []viewsiface.Source) {
	if parts == nil {
		m.lit(text)
		return
	}
	m.b.WriteString(text)
	m.parts = append(m.parts, parts...)
	m.data = true
}

// el is the text written, with its parts where it holds values.
func (m *mdText) el(cm viewsiface.Common, role viewsiface.TextRole) viewsiface.Element {
	t := viewsiface.Text{Common: cm, Text: m.b.String(), Role: role}
	if m.data {
		t.Parts = m.parts
	}
	return viewsiface.El(t)
}

// inlineMarks are the inline kinds of std/doc written as Markdown around
// their text.
var inlineMarks = map[string]string{"em": "*", "strong": "**", "strike": "~~", "code": "`", "kbd": "`", "math": "`"}

// inline writes text and the inline elements of std/doc in it as Markdown,
// one after another.
func (r *reactive) inline(m *mdText, ns []*reactiveNode) {
	for i, x := range ns {
		if i > 0 {
			m.lit(" ")
		}
		if mark, ok := inlineMarks[x.Kind]; ok {
			r.only(x, 0, "lang", "title")
			m.lit(mark)
			r.inline(m, x.Body)
			m.lit(mark)
			continue
		}
		switch x.Kind {
		case "":
			for _, p := range x.Text {
				if p.Insert == nil {
					m.lit(p.Markdown)
				} else if b, ok := r.insert(*p.Insert); ok {
					m.src(b.src)
				}
			}
		case "span", "abbr", "sub", "sup", "ref":
			r.only(x, 0, "name", "title", "to", "code")
			r.inline(m, x.Body)
		case "footnote":
			r.only(x, 0)
			m.lit("(")
			r.inline(m, x.Body)
			m.lit(")")
		case "link":
			r.only(x, 0, "uri")
			m.lit("[")
			r.inline(m, x.Body)
			m.lit("](" + r.str(x, "uri") + ")")
		default:
			r.errorAt(x.At, "<%s> doesn't stand in text: write text, its inserts and the inline elements of std/doc", x.Kind)
		}
	}
}

// linkEl compiles <link uri="…">text</link> of std/doc: a link to a URL.
func (r *reactive) linkEl(n *reactiveNode) viewsiface.ViewLink {
	r.only(n, 0, "uri")
	out := viewsiface.ViewLink{Common: r.own(n)}
	if e := n.attr("uri"); e != nil {
		if b, ok := r.eval(e); ok {
			src := b.src
			out.URL = &src
		}
	} else {
		r.errorAt(n.At, "<link> names its URL: <link uri=\"…\">")
	}
	var m mdText
	r.inline(&m, n.Body)
	out.Label = m.b.String()
	if m.data {
		out.Parts = m.parts
	}
	return out
}

// blockEl compiles a block of std/doc: a paragraph, a quote, a list, code or
// math, as Markdown text.
func (r *reactive) blockEl(n *reactiveNode) []viewsiface.Element {
	var m mdText
	var role viewsiface.TextRole
	switch n.Kind {
	case "p":
		r.only(n, 0)
		r.inline(&m, n.Body)
	case "quote":
		r.only(n, 0, "cite")
		role = viewsiface.TextQuote
		r.inline(&m, n.Body)
		if c := r.str(n, "cite"); c != "" {
			m.lit(" — " + c)
		}
	case "list":
		r.only(n, 0, "ordered")
		ordered := r.flag(n, "ordered")
		for i, x := range n.Body {
			if x.Kind != "item" {
				r.errorAt(x.At, "<list> holds <item>s")
				continue
			}
			r.only(x, 0, "done")
			if i > 0 {
				m.lit("\n")
			}
			if ordered {
				m.lit(strconv.Itoa(i+1) + ". ")
			} else {
				m.lit("- ")
			}
			if x.has("done") {
				if r.flag(x, "done") {
					m.lit("[x] ")
				} else {
					m.lit("[ ] ")
				}
			}
			r.inline(&m, x.Body)
		}
	case "code", "math":
		r.only(n, 0, "lang", "title")
		lang := r.str(n, "lang")
		if n.Kind == "math" {
			lang = "math"
		}
		var raw []string
		for _, x := range n.Body {
			if x.Kind != "" {
				r.errorAt(x.At, "<%s> holds its text verbatim", n.Kind)
				continue
			}
			for _, p := range x.Text {
				if p.Insert != nil {
					r.errorAt(p.Insert.N, "<%s> holds its text verbatim, without inserts", n.Kind)
					continue
				}
				raw = append(raw, p.Markdown)
			}
		}
		if t := r.str(n, "title"); t != "" {
			m.lit("**" + t + "**\n\n")
		}
		m.lit("```" + lang + "\n" + strings.Join(raw, "") + "\n```")
	}
	return []viewsiface.Element{m.el(r.own(n), role)}
}

// tableEl compiles a <table> of std/doc, of <row>s of <cell>s, the first its
// head, as a Markdown table.
func (r *reactive) tableEl(n *reactiveNode) []viewsiface.Element {
	r.only(n, 0)
	var m mdText
	for i, row := range n.Body {
		if row.Kind != "row" {
			r.errorAt(row.At, "<table> holds <row>s, or draws things of={…}")
			continue
		}
		r.only(row, 0)
		cells := 0
		for _, c := range row.Body {
			if c.Kind != "cell" {
				r.errorAt(c.At, "<row> holds <cell>s")
				continue
			}
			r.only(c, 0)
			m.lit("| ")
			r.inline(&m, c.Body)
			m.lit(" ")
			cells++
		}
		m.lit("|\n")
		if i == 0 {
			m.lit(strings.Repeat("| --- ", cells) + "|\n")
		}
	}
	return []viewsiface.Element{m.el(r.own(n), 0)}
}

// --- elements the facet defines ---

// capabilityGrammar is the grammar of the capability of an element a facet
// defines: a name, never code or an asset.
var capabilityGrammar = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

// elementDef finds the element a facet, or a node around it, defines by a
// name: `name(…): element { … }`.
func (r *reactive) elementDef(name string) *resolve.Node {
	if r.f.node == nil {
		return nil
	}
	for p := r.f.node; p != nil; p = p.Parent {
		for _, ch := range p.Children {
			if ch.Name != name || ch.Decl.N == nil || ch.Decl.N.Kind != syntax.Declare {
				continue
			}
			t, ok := (ast.Declare{N: ch.Decl.N}).Type().(ast.NamedType)
			if !ok || last(resolve.PathSegs(t.Path().N)) != "element" {
				continue
			}
			if k := project.KindPath(r.m.r.c, ch); k != "" && k != "views.element" {
				continue
			}
			return ch
		}
	}
	return nil
}

// elementParam is a parameter of an element a facet defines.
type elementParam struct {
	name     string
	typ      *syntax.Node
	optional bool
	def      ast.Expr
}

// custom compiles a use of an element a facet defines: a stack with its
// capability and its arguments, each a typed source, around its fallback,
// which is compiled with its parameters, and nothing else of the view, in
// scope. A fallback that uses the element it expands, however deep, is
// reported (sparrow.views.reactive.expansion).
func (r *reactive) custom(n *reactiveNode, def *resolve.Node) []viewsiface.Element {
	if chain := r.expanding; slices.Contains(chain, n.Kind) {
		r.errorAt(n.At, "<%s> expands into itself: %s", n.Kind, strings.Join(append(chain, n.Kind), " → "))
		return nil
	}
	dn := r.nodeOf(def.Decl.N)
	if dn == nil {
		return nil
	}
	r.only(dn, 0, "capability")
	capability := r.str(dn, "capability")
	if !capabilityGrammar.MatchString(capability) {
		r.errorAt(dn.site("capability"), "the element %s names its capability: capability = \"name\", a-z first, then a-z, 0-9, _ and -", n.Kind)
	}
	var fallback *reactiveNode
	for _, x := range dn.Body {
		if x.Kind != "fallback" || fallback != nil {
			r.errorAt(x.At, "an element holds its capability and one fallback {{ … }}")
			continue
		}
		fallback = x
	}
	if fallback == nil {
		r.errorAt(def.Decl.N, "the element %s has a fallback {{ … }}, which every renderer draws", n.Kind)
		return nil
	}
	var params []elementParam
	if ps := (ast.Declare{N: def.Decl.N}).Params(); ps.N != nil {
		for _, p := range ps.Params() {
			if p.Ident() == nil {
				continue
			}
			x := elementParam{name: p.Ident().Text, optional: p.Question() != nil, def: p.Default()}
			if t := p.Type(); t != nil {
				x.typ = t.Syntax()
			}
			params = append(params, x)
		}
	}

	cm := r.own(n)
	if len(n.Body) > 0 {
		r.errorAt(n.Body[0].At, "<%s> holds nothing: its fallback is its definition's", n.Kind)
	}
	args := map[string]binding{}
	given := map[string]bool{}
	give := func(site *syntax.Node, i int, a reactiveAttr) {
		p := params[i]
		if given[p.name] {
			r.errorAt(site, "<%s> has %s twice", n.Kind, p.name)
			return
		}
		given[p.name] = true
		var b binding
		switch {
		case a.Flag:
			b = binding{src: viewsiface.Source{Tag: viewsiface.SourceValue, Value: viewsiface.Literal{Tag: viewsiface.LiteralBool, Bool: true}}, typ: at(builtinRef(schema.TypeBool))}
		case a.Value == nil:
			r.errorAt(site, "%s of <%s> is written as a value", p.name, n.Kind)
			return
		default:
			var ok bool
			if b, ok = r.eval(a.Value); !ok {
				return
			}
		}
		r.paramHolds(site, p, b, n.Kind)
		args[p.name] = b
	}
	for _, a := range n.Attrs {
		i := slices.IndexFunc(params, func(p elementParam) bool { return p.name == a.Name })
		if i < 0 {
			names := make([]string, len(params))
			for j, p := range params {
				names[j] = p.name
			}
			r.errorAt(a.At, "<%s> has no attribute %s: it has %s", n.Kind, a.Name, strings.Join(names, ", "))
			continue
		}
		give(a.At, i, a)
	}
	for i, a := range n.Pos {
		if i >= len(params) {
			r.errorAt(a.At, "<%s> takes %d arguments", n.Kind, len(params))
			continue
		}
		give(a.At, i, a)
	}

	// The fallback sees its parameters alone.
	vars, hidden, items, broken := r.vars, r.hidden, r.items, r.broken
	why := "inside the element " + n.Kind + ", only its parameters are at hand"
	r.vars, r.hidden, r.items, r.broken = map[string]binding{}, maps.Clone(hidden), nil, map[string]bool{}
	for _, names := range []map[string]bool{keysOf(vars), keysOf(r.decls), broken} {
		for name := range names {
			r.hidden[name] = why
		}
	}
	out := viewsiface.Stack{Common: cm, Capability: capability}
	for _, p := range params {
		b, ok := args[p.name]
		switch {
		case ok:
		case given[p.name]: // reported already
		case p.def != nil:
			if b, ok = r.eval(p.def); ok {
				r.paramHolds(p.def.Syntax(), p, b, n.Kind)
			}
		case p.optional:
			b, ok = binding{src: viewsiface.Source{Tag: viewsiface.SourceCompute, Compute: &viewsiface.Expression{Op: "null", Args: []viewsiface.Source{}}}}, true
		default:
			r.errorAt(n.At, "<%s> has %s: %s={…}", n.Kind, p.name, p.name)
		}
		delete(r.hidden, p.name)
		if !ok {
			r.broken[p.name] = true
			continue
		}
		r.vars[p.name] = b
		if b.src.Tag == viewsiface.SourceItem {
			r.items = append(r.items, p.name) // no longer at hand inside a repeated body
		}
		out.Arguments = append(out.Arguments, viewsiface.Argument{Name: p.name, Source: b.src})
	}
	r.expanding = append(r.expanding, n.Kind)
	out.Body = r.contents(fallback.Body)
	r.expanding = r.expanding[:len(r.expanding)-1]
	r.vars, r.hidden, r.items, r.broken = vars, hidden, items, broken
	if len(out.Body) == 0 {
		r.errorAt(fallback.At, "the fallback of the element %s draws something", n.Kind)
		out.Body = []viewsiface.Element{}
	}
	return []viewsiface.Element{viewsiface.El(out)}
}

// paramHolds checks that an argument is of its parameter's type.
func (r *reactive) paramHolds(site *syntax.Node, p elementParam, b binding, elem string) {
	if p.typ == nil || !b.typ.known() || isNull(b.src) {
		return
	}
	ty, ok := r.typeOf(reactiveAttr{At: p.typ})
	if !ok {
		return
	}
	want := ty.ref
	if ty.many {
		want = wrapRef(schema.RefList, want)
	}
	if !same(want, b.typ.ref) {
		r.errorAt(site, "%s of <%s> is a %s, and this is a %s", p.name, elem, want, b.typ.ref)
	}
}

func keysOf[V any](m map[string]V) map[string]bool {
	out := make(map[string]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}
