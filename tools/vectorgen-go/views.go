package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
)

// Views (spec: spec/sparrow/views): the interface of the hub's sparrow.views
// facet, the main views derived from facets (views.derived.cases) and the
// description annotations. A view is tested as a value: a facet in, a view out.

// The types of sparrow.views 2, by their IDs (the order of the interface's
// types is the order of their IDs).
const (
	vView       = 64
	vElement    = 65
	vCall       = 66
	vAssign     = 67
	vPath       = 68
	vSource     = 69
	vLiteral    = 70
	vShow       = 71
	vDisplay    = 72
	vForm       = 73
	vViewLink   = 74
	vSection    = 75
	vViewInput  = 76
	vOpenView   = 77
	vAction     = 78
	vIntent     = 79
	vFormField  = 80
	vControl    = 81
	vTabs       = 82
	vLayout     = 83
	vCollection = 84
	vItem       = 85
	vPaging     = 86
	vRecord     = 87
	vFieldGroup = 88
	vContent    = 89
	vMetric     = 90
	vTone       = 91
	vNotice     = 92
	vEmbed      = 93
)

// viewsIface is the interface document the library generates from the
// spec's contract: 29 types and the sigils of its four enums.
func viewsIface() []any {
	opt := ffOptional
	types := list(
		structDef(vView, "View", list(
			field(0, "title", tString, opt, nil),
			field(1, "summary", tString, opt, nil),
			field(2, "icon", tString, opt, nil),
			field(3, "input", tUint, opt, nil),
			field(4, "actions", tList(vElement), opt, nil),
			field(5, "body", tList(vElement), 0, nil),
			field(6, "rest", tString, opt, nil),
		), 0, nil),
		unionDef(vElement, "Element", list(
			variant(0, "text", tString, 0, nil),
			variant(1, "show", vShow, 0, nil),
			variant(2, "form", vForm, 0, nil),
			variant(3, "action", vAction, 0, nil),
			variant(4, "link", vViewLink, 0, nil),
			variant(5, "section", vSection, 0, nil),
			variant(6, "collection", vCollection, 0, nil),
			variant(7, "record", vRecord, 0, nil),
			variant(8, "content", vContent, 0, nil),
			variant(9, "metric", vMetric, 0, nil),
			variant(10, "notice", vNotice, 0, nil),
			variant(11, "tabs", vTabs, 0, nil),
			variant(12, "embed", vEmbed, 0, nil),
		), nil),
		structDef(vCall, "Call", list(
			field(0, "method", tUint, 0, nil),
			field(1, "set", tList(vAssign), opt, nil),
		), 0, nil),
		structDef(vAssign, "Assign", list(
			field(0, "to", vPath, 0, nil),
			field(1, "from", vSource, 0, nil),
		), 0, nil),
		aliasDef(vPath, "Path", tList(tUint), nil),
		unionDef(vSource, "Source", list(
			variant(0, "item", vPath, 0, nil),
			variant(1, "input", vPath, 0, nil),
			variant(2, "value", vLiteral, 0, nil),
		), nil),
		unionDef(vLiteral, "Literal", list(
			variant(0, "bool", tBool, 0, nil),
			variant(1, "int", tInt, 0, nil),
			variant(2, "text", tString, 0, nil),
		), nil),
		structDef(vShow, "Show", list(
			field(0, "call", vCall, opt, nil),
			field(1, "display", vDisplay, opt, nil),
		), 0, nil),
		structDef(vDisplay, "Display", list(
			field(0, "path", vPath, opt, nil),
			field(1, "fields", tList(vPath), opt, nil),
			field(2, "latest", tBool, opt, nil),
			field(3, "each", tList(vElement), opt, nil),
			field(4, "key", vPath, opt, nil),
			field(5, "remove", vPath, opt, nil),
		), 0, nil),
		structDef(vForm, "Form", list(
			field(0, "call", vCall, 0, nil),
			field(1, "label", tString, opt, nil),
			field(2, "icon", tString, opt, nil),
			field(3, "intent", vIntent, opt, nil),
			field(4, "confirm", tString, opt, nil),
			field(5, "result", vDisplay, opt, nil),
			field(6, "then", vViewLink, opt, nil),
			field(7, "fields", tList(vFormField), opt, nil),
			field(8, "load", vCall, opt, nil),
			field(9, "initial", tList(vAssign), opt, nil),
		), 0, nil),
		structDef(vViewLink, "ViewLink", list(
			field(0, "view", tString, 0, nil),
			field(1, "label", tString, opt, nil),
			field(2, "icon", tString, opt, nil),
			field(3, "input", vViewInput, opt, nil),
			field(4, "facet", vSource, opt, nil),
		), 0, nil),
		structDef(vSection, "Section", list(
			field(0, "title", tString, opt, nil),
			field(1, "summary", tString, opt, nil),
			field(2, "icon", tString, opt, nil),
			field(3, "collapsed", tBool, opt, nil),
			field(4, "body", tList(vElement), 0, nil),
		), 0, nil),
		structDef(vViewInput, "ViewInput", list(
			field(0, "type", tUint, opt, nil),
			field(1, "set", tList(vAssign), 0, nil),
		), 0, nil),
		structDef(vOpenView, "OpenView", list(
			field(0, "facet", tString, opt, nil),
			field(1, "view", tString, opt, nil),
			field(2, "input", tDynamic, opt, nil),
		), 0, nil),
		structDef(vAction, "Action", list(
			field(0, "call", vCall, 0, nil),
			field(1, "label", tString, opt, nil),
			field(2, "icon", tString, opt, nil),
			field(3, "intent", vIntent, opt, nil),
			field(4, "confirm", tString, opt, nil),
			field(5, "result", vDisplay, opt, nil),
			field(6, "then", vViewLink, opt, nil),
		), 0, nil),
		enumDef(vIntent, "Intent", list(64, 65, 66), nil),
		structDef(vFormField, "FormField", list(
			field(0, "path", vPath, 0, nil),
			field(1, "label", tString, opt, nil),
			field(2, "help", tString, opt, nil),
			field(3, "control", vControl, opt, nil),
			field(4, "options", vCollection, opt, nil),
		), 0, nil),
		enumDef(vControl, "Control", list(67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 91), nil),
		structDef(vTabs, "Tabs", list(
			field(0, "tabs", tList(vSection), 0, nil),
		), 0, nil),
		enumDef(vLayout, "Layout", list(79, 80, 81, 82, 83, 84, 85), nil),
		structDef(vCollection, "Collection", list(
			field(0, "call", vCall, opt, nil),
			field(1, "path", vPath, opt, nil),
			field(2, "key", vPath, opt, nil),
			field(3, "remove", vPath, opt, nil),
			field(4, "item", vItem, opt, nil),
			field(5, "columns", tList(vPath), opt, nil),
			field(6, "layout", vLayout, opt, nil),
			field(7, "parent", vPath, opt, nil),
			field(8, "group", vPath, opt, nil),
			field(9, "open", vViewLink, opt, nil),
			field(10, "actions", tList(vElement), opt, nil),
			field(11, "add", vForm, opt, nil),
			field(12, "query", vPath, opt, nil),
			field(13, "filters", tList(vFormField), opt, nil),
			field(14, "page", vPaging, opt, nil),
			field(15, "empty", tString, opt, nil),
		), 0, nil),
		structDef(vItem, "Item", list(
			field(0, "title", vPath, opt, nil),
			field(1, "subtitle", vPath, opt, nil),
			field(2, "summary", vPath, opt, nil),
			field(3, "status", vPath, opt, nil),
			field(4, "time", vPath, opt, nil),
			field(5, "person", vPath, opt, nil),
			field(6, "image", vPath, opt, nil),
			field(7, "badges", tList(vPath), opt, nil),
		), 0, nil),
		structDef(vPaging, "Paging", list(
			field(0, "token", vPath, 0, nil),
			field(1, "next", vPath, 0, nil),
		), 0, nil),
		structDef(vRecord, "Record", list(
			field(0, "call", vCall, opt, nil),
			field(1, "path", vPath, opt, nil),
			field(2, "item", vItem, opt, nil),
			field(3, "groups", tList(vFieldGroup), opt, nil),
			field(4, "actions", tList(vElement), opt, nil),
		), 0, nil),
		structDef(vFieldGroup, "FieldGroup", list(
			field(0, "title", tString, opt, nil),
			field(1, "fields", tList(vPath), 0, nil),
		), 0, nil),
		structDef(vContent, "Content", list(
			field(0, "call", vCall, opt, nil),
			field(1, "path", vPath, opt, nil),
			field(2, "mediaType", tString, opt, nil),
			field(3, "actions", tList(vElement), opt, nil),
		), 0, nil),
		structDef(vMetric, "Metric", list(
			field(0, "call", vCall, opt, nil),
			field(1, "path", vPath, opt, nil),
			field(2, "label", tString, opt, nil),
			field(3, "of", vPath, opt, nil),
		), 0, nil),
		enumDef(vTone, "Tone", list(86, 87, 88, 89, 90), nil),
		structDef(vNotice, "Notice", list(
			field(0, "tone", vTone, 0, nil),
			field(1, "title", tString, opt, nil),
			field(2, "text", tString, 0, nil),
		), 0, nil),
		structDef(vEmbed, "Embed", list(
			field(0, "web", tString, 0, nil),
			field(1, "height", tUint, opt, nil),
			field(2, "fallback", tList(vElement), opt, nil),
		), 0, nil),
	)
	sigils := list(
		sigil(64, "Intent.normal", 0, nil),
		sigil(65, "Intent.primary", 0, nil),
		sigil(66, "Intent.destructive", 0, nil),
		sigil(67, "Control.text", 0, nil),
		sigil(68, "Control.multiline", 0, nil),
		sigil(69, "Control.markdown", 0, nil),
		sigil(70, "Control.code", 0, nil),
		sigil(71, "Control.secret", 0, nil),
		sigil(72, "Control.choice", 0, nil),
		sigil(73, "Control.toggle", 0, nil),
		sigil(74, "Control.number", 0, nil),
		sigil(75, "Control.date", 0, nil),
		sigil(76, "Control.time", 0, nil),
		sigil(77, "Control.dateTime", 0, nil),
		sigil(78, "Control.file", 0, nil),
		sigil(79, "Layout.list", 0, nil),
		sigil(80, "Layout.table", 0, nil),
		sigil(81, "Layout.grid", 0, nil),
		sigil(82, "Layout.tree", 0, nil),
		sigil(83, "Layout.timeline", 0, nil),
		sigil(84, "Layout.board", 0, nil),
		sigil(85, "Layout.log", 0, nil),
		sigil(86, "Tone.neutral", 0, nil),
		sigil(87, "Tone.info", 0, nil),
		sigil(88, "Tone.positive", 0, nil),
		sigil(89, "Tone.caution", 0, nil),
		sigil(90, "Tone.critical", 0, nil),
		sigil(91, "Control.hex", 0, nil),
	)
	open := method(0, "open", vOpenView, tStream(vView), nil, fOutputEnd, nil)
	return ifaceDoc("sparrow.views", "2.3.0", types, list(service(0, "Views", list(open), nil)), sigils)
}

func viewsFacet(id int) []any {
	i := viewsIface()
	return facetDoc(id, "sparrow.views", "2.3.0", i[2].([]any), i[3].([]any), i[4].([]any), ifaceHash(i), nil, nil)
}

// The elements of a view, as the values they encode to. A struct is an array
// of its fields by tag, where an absent optional field is null and the ones
// after the last present one are left out.
func vText(s string) []any    { return []any{0, s} }
func vShowOf(m int) []any     { return []any{1, []any{[]any{m}}} }
func vFormOf(m int) []any     { return []any{2, []any{[]any{m}}} }
func vActionOf(m int) []any   { return []any{3, []any{[]any{m}}} }
func vLink(name string) []any { return []any{4, []any{name}} }
func vSectionOf(title string, els ...any) []any {
	return []any{5, []any{title, nil, nil, nil, list(els...)}}
}
func vViewOf(els ...any) []any { return []any{nil, nil, nil, nil, nil, list(els...)} }

// sv is a struct value from its fields by tag.
func sv(fields map[int]any) []any {
	n := 0
	for tag := range fields {
		n = max(n, tag+1)
	}
	out := make([]any, n)
	for tag, v := range fields {
		out[tag] = v
	}
	return out
}

// A call of method m, setting the input's parts by assigns.
func vCallOf(m int, set ...any) []any {
	if len(set) == 0 {
		return []any{m}
	}
	return []any{m, list(set...)}
}

// vAssignOf is "to" set from a part of the item at hand or of the view's input.
func vAssignOf(to []any, from []any) []any { return []any{to, from} }
func vFromItem(path ...int) []any          { return []any{0, vPathOf(path...)} }
func vFromInput(path ...int) []any         { return []any{1, vPathOf(path...)} }
func vPathOf(path ...int) []any {
	out := []any{}
	for _, p := range path {
		out = append(out, p)
	}
	return out
}

// viewJSON is the JSON form of a view, as the library writes it.
func viewJSON(view []any) any { return jsonForm(viewsFacet(22), vView, view) }

// jsonForm is the JSON form of a value of a type of a facet, as the library writes it.
func jsonForm(facet []any, typ uint64, x []any) any {
	f, err := schema.DecodeFacet(enc(facet))
	must(err)
	c, err := value.New(f)
	must(err)
	v, err := c.Decode(schema.Named(typ), enc(x))
	must(err)
	return value.ToJSON(f, schema.Named(typ), v)
}

// The types the cases of views.derived.cases share, by their IDs.
const (
	cSummary    = 64 + iota // struct { count: uint }
	cFilter                 // struct { limit?, query? }: every field optional
	cLookup                 // struct { id }: a required field
	cRetired                // struct { old: dynamic, removed; note? }: a tombstone and an optional field
	cNothing                // alias of unit
	cNarrow                 // alias of Filter
	cAnything               // alias of dynamic
	cBag                    // struct { data: map<string, Anything> }
	cNullable               // struct { note: optional string }: a required field that may be null
	cUpload                 // struct { name, data: [4] }: an upload
	cTwoStreams             // struct { a: [4], b: [4] }
	cKinds                  // struct { kinds: list<string> }: a required list
)

func caseType(id int) []any {
	opt := ffOptional
	switch id {
	case cSummary:
		return structDef(id, "Summary", list(field(0, "count", tUint, 0, nil)), 0, nil)
	case cFilter:
		return structDef(id, "Filter", list(field(0, "limit", tUint, opt, nil), field(1, "query", tString, opt, nil)), 0, nil)
	case cLookup:
		return structDef(id, "Lookup", list(field(0, "id", tString, 0, nil)), 0, nil)
	case cRetired:
		return structDef(id, "Retired", list(field(0, "old", tDynamic, opt|ffRemoved, nil), field(1, "note", tString, opt, nil)), 0, nil)
	case cNothing:
		return aliasDef(id, "Nothing", tUnit, nil)
	case cNarrow:
		return aliasDef(id, "Narrow", cFilter, nil)
	case cAnything:
		return aliasDef(id, "Anything", tDynamic, nil)
	case cBag:
		return structDef(id, "Bag", list(field(0, "data", tMap(tString, cAnything), 0, nil)), 0, nil)
	case cNullable:
		return structDef(id, "Nullable", list(field(0, "note", tOpt(tString), 0, nil)), 0, nil)
	case cUpload:
		return structDef(id, "Upload", list(field(0, "name", tString, 0, nil), field(1, "data", tByteStream(), 0, nil)), 0, nil)
	case cTwoStreams:
		return structDef(id, "TwoStreams", list(field(0, "a", tByteStream(), 0, nil), field(1, "b", tByteStream(), 0, nil)), 0, nil)
	case cKinds:
		return structDef(id, "Kinds", list(field(0, "kinds", tList(tString), 0, nil)), 0, nil)
	}
	panic("case type")
}

func facetNamed(name string, types []any, ann ann, services ...any) []any {
	return facetDoc(16, name, "1.0.0", types, services, nil, nil, nil, ann)
}

func facetOf(types []any, ann ann, services ...any) []any {
	return facetNamed("acme.cases", types, ann, services...)
}

// A case is one facet `acme.cases` with one service and one method, and the
// elements the method leads to in the main view of a caller with level.
type viewCase struct {
	name, spec, desc string
	method           string // the method's name, get when empty
	types            []int
	flags            int
	in, out          any
	ann              ann
	level            string
	want             []any
}

func (c viewCase) facet() []any {
	var types []any
	for _, id := range c.types {
		types = append(types, caseType(id))
	}
	name := c.method
	if name == "" {
		name = "get"
	}
	return facetOf(types, nil, service(0, "Cases", list(method(0, name, c.in, c.out, nil, c.flags, c.ann)), nil))
}

func derivedCases() []viewCase {
	const (
		shown   = "views.derived.main.shown_on_open"
		actions = "views.derived.main.derived_actions"
		forms   = "views.derived.main.derived_forms"
		layout  = "views.derived.drawn_method"
	)
	manage := ann{"sparrow.level": "manage"}
	show, form, action := []any{vShowOf(0)}, []any{vFormOf(0)}, []any{vActionOf(0)}
	return []viewCase{
		{name: "idempotent-unit-struct", spec: shown, desc: "An idempotent method with input unit and a struct as output is a show of the call.",
			types: []int{cSummary}, flags: fIdempotent, in: tUnit, out: cSummary, want: show},
		{name: "idempotent-optional-struct", spec: shown, desc: "An idempotent method whose input is a struct with only optional fields has nothing to fill, so it is a show.",
			types: []int{cFilter, cSummary}, flags: fIdempotent, in: cFilter, out: cSummary, want: show},
		{name: "idempotent-required-field", spec: forms, desc: "An idempotent method whose input is a struct with a required field has something to fill, so it is a form.",
			types: []int{cLookup, cSummary}, flags: fIdempotent, in: cLookup, out: cSummary, want: form},
		{name: "idempotent-required-nullable", spec: forms, desc: "A field that is required stays one when its type is optional (a value that may be null): the input has something to fill, so the method is a form.",
			types: []int{cNullable, cSummary}, flags: fIdempotent, in: cNullable, out: cSummary, want: form},
		{name: "idempotent-tombstone-and-optional", spec: shown, desc: "A removed field is a tombstone and counts as nothing to fill, whatever type it had, even dynamic; the struct's other field is optional, so the method is a show.",
			types: []int{cRetired, cSummary}, flags: fIdempotent, in: cRetired, out: cSummary, want: show},
		{name: "idempotent-through-aliases", spec: shown, desc: "Aliases are followed: an alias of a struct with only optional fields has nothing to fill.",
			types: []int{cFilter, cNarrow, cSummary}, flags: fIdempotent, in: cNarrow, out: cSummary, want: show},
		{name: "idempotent-alias-of-unit", spec: shown, desc: "An alias of unit is an input of nothing to fill.",
			types: []int{cNothing, cSummary}, flags: fIdempotent, in: cNothing, out: cSummary, want: show},
		{name: "idempotent-unit-stream", spec: shown, desc: "An idempotent method with input unit whose output is a server stream is a show of the call: a live list as soon as the view opens.",
			types: []int{cSummary}, flags: fIdempotent | fOutputEnd, in: tUnit, out: tStream(cSummary), want: show},
		{name: "idempotent-output-dynamic", spec: shown, desc: "Only an input reaching dynamic keeps a method from being drawn: a dynamic output is drawn.",
			flags: fIdempotent, in: tUnit, out: tDynamic, want: show},
		{name: "plain-unit", spec: actions, desc: "A method that is not idempotent, with input unit, is an action.",
			types: []int{cSummary}, in: tUnit, out: cSummary, want: action},
		{name: "plain-alias-of-unit", spec: actions, desc: "An alias of unit is unit: a method that is not idempotent with that input is an action.",
			types: []int{cNothing, cSummary}, in: cNothing, out: cSummary, want: action},
		{name: "plain-struct", spec: forms, desc: "A method that is not idempotent, with a struct as input, is a form, though every field of the struct is optional.",
			types: []int{cFilter, cSummary}, in: cFilter, out: cSummary, want: form},
		{name: "plain-unit-stream", spec: actions, desc: "A method that is not idempotent, with input unit and a server stream as output, is an action.",
			types: []int{cSummary}, flags: fOutputEnd, in: tUnit, out: tStream(cSummary), want: action},
		{name: "notification-unit", spec: actions, desc: "A notification with input unit is an action.",
			flags: fNotification, in: tUnit, out: tUnit, want: action},
		{name: "notification-struct", spec: forms, desc: "A notification with a struct as input is a form.",
			types: []int{cLookup}, flags: fNotification, in: cLookup, out: tUnit, want: form},
		{name: "input-stream", spec: layout, desc: "A method whose input is a stream is not drawn: the main view has no element for it.",
			types: []int{cSummary}, flags: fInputEnd, in: tStream(cSummary), out: tUnit, want: nil},
		{name: "input-byte-stream", spec: forms, desc: "A method whose input is a byte stream is an upload: a form, whose one entry is the file.",
			flags: fInputEnd, in: tByteStream(), out: tUnit, want: form},
		{name: "output-byte-stream", spec: actions, desc: "A method whose output is a byte stream is a download: with input unit, an action whose bytes the renderer offers to save.",
			flags: fOutputEnd, in: tUnit, out: tByteStream(), want: action},
		{name: "idempotent-download", spec: shown, desc: "An idempotent read whose output is a byte stream is a download, never shown when the view opens: with input unit, an action.",
			flags: fIdempotent | fOutputEnd, in: tUnit, out: tByteStream(), want: action},
		{name: "upload-field", spec: forms, desc: "A method whose input has one field that is a byte stream, beside fields a form fills, is an upload: a form.",
			types: []int{cUpload, cSummary}, flags: fInputEnd, in: cUpload, out: cSummary, want: form},
		{name: "two-byte-streams", spec: layout, desc: "A method whose input has two byte streams is not drawn.",
			types: []int{cTwoStreams}, flags: fInputEnd, in: cTwoStreams, out: tUnit, want: nil},
		{name: "download-field", spec: shown, desc: "An idempotent read whose output has one field that is a byte stream, beside fields that reach none, is a download, never shown when the view opens: with input unit, an action.",
			types: []int{cUpload}, flags: fIdempotent | fOutputEnd, in: tUnit, out: cUpload, want: action},
		{name: "two-byte-streams-out", spec: layout, desc: "A method whose output has two byte streams is not drawn.",
			types: []int{cTwoStreams}, flags: fOutputEnd, in: tUnit, out: cTwoStreams, want: nil},
		{name: "idempotent-update", spec: shown, desc: "An idempotent method of another effect than read is no show, so it is called only when a person asks: with input unit, an action.",
			types: []int{cSummary}, method: "updateAll", flags: fIdempotent, in: tUnit, out: cSummary, want: action},
		{name: "idempotent-required-list", spec: shown, desc: "A required list is nothing to fill, which the JSON form reads as empty when it is left unset: an idempotent read whose input has only one is a show.",
			types: []int{cKinds, cSummary}, flags: fIdempotent, in: cKinds, out: cSummary, want: show},
		{name: "input-dynamic", spec: layout, desc: "A method whose input is dynamic is not drawn.",
			flags: fIdempotent, in: tDynamic, out: tUnit, want: nil},
		{name: "input-reaching-dynamic", spec: layout, desc: "A method whose input reaches dynamic through a struct, a map and an alias is not drawn.",
			types: []int{cAnything, cBag}, in: cBag, out: tUnit, want: nil},
		{name: "manage-for-use", spec: layout, desc: "A method annotated \"sparrow.level\": \"manage\" is not allowed to a caller with use, so it is not drawn.",
			types: []int{cSummary}, flags: fIdempotent, in: tUnit, out: cSummary, ann: manage, level: "use", want: nil},
		{name: "manage-show-for-manage", spec: layout, desc: "The same method for a caller with manage is drawn as without the annotation: a show.",
			types: []int{cSummary}, flags: fIdempotent, in: tUnit, out: cSummary, ann: manage, level: "manage", want: show},
		{name: "manage-form-for-manage", spec: layout, desc: "A method annotated \"sparrow.level\": \"manage\" that is not idempotent and takes a struct is a form for a caller with manage.",
			types: []int{cLookup, cSummary}, in: cLookup, out: cSummary, ann: manage, level: "manage", want: form},
	}
}

// derivedVector is one case: facet in, view out. view_name is the name of the
// view, empty for the main view, and thing_views the names of the views the hub
// derives for the facet's things, for the caller, in ascending order.
func derivedVector(name, spec, desc string, facet []any, level, viewName string, things []string, view []any) O {
	if _, e := validateFacet(facet); e != nil {
		panic(e)
	}
	if level == "" {
		level = "use"
	}
	return o("name", "views/derived/"+name, "description", desc, "spec", spec, "type", "derived_view",
		"facet", tj(facet), "caller_level", level, "view_name", viewName, "thing_views", list(strs(things)...),
		"view", tj(view), "view_cbor", hx(enc(view)), "view_json", viewJSON(view))
}

// The facets of the other cases of the layout, and the example of
// views.derived.cases.

func layoutVectors() []any {
	const (
		layout = "views.derived.main.derived_layout"
		one    = "views.derived.main.one_service"
	)
	summary, lookup := caseType(cSummary), caseType(cLookup)
	peek := func(id int) []any { return method(id, "getSummary", tUnit, cSummary, nil, fIdempotent, nil) }
	setup := vViewOf(vText("Set up"))
	authored := func(names ...string) ann {
		m := map[string]any{}
		for _, n := range names {
			m[n] = setup
		}
		return ann{"sparrow.views": m}
	}
	desk := func(extra ann) []any {
		return facetOf(list(summary), extra, service(0, "Intake", list(peek(0)), nil),
			service(1, "Desk", list(method(1, "close", tUnit, tUnit, nil, 0, nil)), nil))
	}
	mixed := facetOf(list(summary), nil, service(0, "Cases", list(peek(0), method(1, "reset", tUnit, tUnit, nil, 0, ann{"sparrow.level": "manage"})), nil))

	parcels := facetNamed("acme.parcels", list(
		structDef(64, "Parcel", list(field(0, "id", tString, 0, nil), field(1, "weightGrams", tUint, 0, nil)), 0, nil),
		structDef(65, "GetParcel", list(field(0, "id", tString, 0, nil), field(1, "tenant", tString, ffOptional, nil)), 0, nil),
		structDef(66, "LabelRequest", list(field(0, "weightGrams", tUint, 0, nil)), 0, nil),
		structDef(67, "WatchParcel", list(field(0, "id", tString, 0, nil)), 0, nil),
		structDef(68, "ParcelEvent", list(field(0, "place", tString, 0, nil)), 0, nil),
		structDef(69, "Scan", list(field(0, "parcelId", tString, 0, nil)), 0, nil),
		structDef(70, "ScanSummary", list(field(0, "accepted", tUint, 0, nil)), 0, nil),
		structDef(71, "Step", list(field(0, "text", tString, 0, nil)), 0, nil),
		structDef(72, "Guidance", list(field(0, "text", tString, 0, nil)), 0, nil),
	), nil, service(0, "Parcels", list(
		method(0, "getParcel", 65, 64, nil, fIdempotent, nil),
		method(1, "createLabel", 66, 64, nil, fIdempotent, nil),
		method(2, "watchParcel", 67, tStream(68), nil, fOutputEnd, nil),
		method(3, "uploadScans", tStream(69), 70, nil, fInputEnd, nil),
		method(4, "navigate", tStream(71), tStream(72), nil, fInputEnd|fOutputEnd, nil),
	), nil))

	twoServices := facetOf(list(summary, lookup), nil,
		service(5, "ParcelDesk", list(method(3, "close", tUnit, tUnit, nil, 0, nil), peek(1)), nil),
		service(2, "label_printing", list(method(0, "print", cLookup, tUnit, nil, 0, nil)), ann{"sparrow.title": "Labels"}))
	return []any{
		derivedVector("two-services", layout, "Each service with a drawn method is a section, in ascending service ID order, titled with the service's sparrow.title or else its name in words, and holds its drawn methods in ascending method ID order, though the facet lists them in another order.",
			twoServices, "use", "", nil, vViewOf(vSectionOf("Labels", vFormOf(0)), vSectionOf("Parcel desk", vShowOf(1), vActionOf(3)))),
		derivedVector("one-service-flattened", one, "A facet with exactly one service that has a drawn method puts that method's element in the body itself, with no section; the service Intake has none.",
			facetOf(list(summary), nil, service(0, "Intake", list(method(0, "feed", tStream(cSummary), tUnit, nil, fInputEnd, nil)), nil),
				service(1, "Desk", list(peek(1)), nil)), "use", "", nil, vViewOf(vShowOf(1))),
		derivedVector("authored-links", layout, "A facet that authors the views setup and audit.log, and no main view, gets a link to each first, in ascending order of name and with nothing else set, and then its sections.",
			desk(authored("setup", "audit.log")), "use", "", nil, vViewOf(vLink("audit.log"), vLink("setup"), vSectionOf("Intake", vShowOf(0)), vSectionOf("Desk", vActionOf(1)))),
		derivedVector("authored-link-one-service", one, "The elements of the one service follow the links.",
			facetOf(list(summary), authored("setup"), service(0, "Cases", list(peek(0)), nil)), "use", "", nil, vViewOf(vLink("setup"), vShowOf(0))),
		derivedVector("mixed-levels-use", "views.derived.drawn_method", "A caller with use gets the elements of the methods it is allowed to call only.",
			mixed, "use", "", nil, vViewOf(vShowOf(0))),
		derivedVector("mixed-levels-manage", "views.derived.drawn_method", "A caller with manage gets the element of a method annotated \"sparrow.level\": \"manage\" as well.",
			mixed, "manage", "", nil, vViewOf(vShowOf(0), vActionOf(1))),
		derivedVector("parcels", "views.derived.cases", "The acme.parcels example: getParcel and createLabel take a required field, watchParcel is not idempotent and takes one, so each is a form; uploadScans and navigate take streams, so they are not drawn.",
			parcels, "use", "", nil, vViewOf(vFormOf(0), vFormOf(1), vFormOf(2))),
	}
}

// The things of views.derived, as facets: the canonical acme.notes, acme.docs
// with a thing under a thing, acme.events whose list is a stream of changes and
// acme.tickets whose list has a query and pages. Their IDs are the facets' own.

func thingsFacet(name string, types, methods []any, sigils ...any) []any {
	return facetDoc(16, name, "1.0.0", types, list(service(0, "Things", methods, nil)), sigils, nil, nil, nil)
}

// notesFacet is the facet of the canonical case (views.derived.cases).
func thingsNotes() []any {
	opt := ffOptional
	const (
		noteID = 64 + iota
		note
		state
		listNotes
		getNote
		createNote
		updateNote
		idOnly
	)
	return thingsFacet("acme.notes", list(
		aliasDef(noteID, "NoteId", tString, nil),
		structDef(note, "Note", list(field(0, "id", noteID, 0, nil), field(1, "title", tString, 0, nil), field(2, "body", tString, 0, nil),
			field(3, "state", state, 0, nil), field(4, "updatedAt", tTimestamp, 0, nil)), 0, nil),
		enumDef(state, "NoteState", list(64, 65), nil),
		structDef(listNotes, "ListNotes", list(field(0, "query", tString, opt, nil)), 0, nil),
		structDef(getNote, "GetNote", list(field(0, "id", noteID, 0, nil)), 0, nil),
		structDef(createNote, "CreateNote", list(field(0, "title", tString, 0, nil), field(1, "body", tString, 0, nil)), 0, nil),
		structDef(updateNote, "UpdateNote", list(field(0, "id", noteID, 0, nil), field(1, "title", tString, opt, nil), field(2, "body", tString, opt, nil)), 0, nil),
		structDef(idOnly, "NoteKey", list(field(0, "id", noteID, 0, nil)), 0, nil),
	), list(
		method(0, "listNotes", listNotes, tList(note), nil, fIdempotent, nil),
		method(1, "getNote", getNote, note, nil, fIdempotent, nil),
		method(2, "createNote", createNote, note, nil, 0, nil),
		method(3, "updateNote", updateNote, note, nil, 0, nil),
		method(4, "archiveNote", idOnly, tUnit, nil, 0, nil),
		method(5, "deleteNote", idOnly, tUnit, nil, 0, nil),
	), sigil(64, "NoteState.open", 0, nil), sigil(65, "NoteState.archived", 0, nil))
}

// notesMain and notesNote are the main view and the view note of acme.notes,
// as the spec gives them in JSON.
const notesMainJSON = `{"body": [
  {"collection": {"call": {"method": 0}, "query": [0],
    "open": {"view": "note", "input": {"type": 64, "set": [{"to": [], "from": {"item": [0]}}]}},
    "actions": [
      {"action": {"call": {"method": 4, "set": [{"to": [0], "from": {"item": [0]}}]}}},
      {"action": {"call": {"method": 5, "set": [{"to": [0], "from": {"item": [0]}}]}}}
    ],
    "add": {"call": {"method": 2}}}}
]}`

const notesNoteJSON = `{"input": 64, "body": [
  {"record": {"call": {"method": 1, "set": [{"to": [0], "from": {"input": []}}]},
    "actions": [
      {"form": {"call": {"method": 3, "set": [{"to": [0], "from": {"input": []}}]},
        "load": {"method": 1, "set": [{"to": [0], "from": {"input": []}}]},
        "initial": [{"to": [1], "from": {"item": [1]}}, {"to": [2], "from": {"item": [2]}}]}},
      {"action": {"call": {"method": 4, "set": [{"to": [0], "from": {"input": []}}]}}},
      {"action": {"call": {"method": 5, "set": [{"to": [0], "from": {"input": []}}]},
        "then": {"view": ""}}}
    ]}}
]}`

// onItem is a call that sets the key part, field 0, from the item's field 0.
func onItem(m int) []any { return vCallOf(m, vAssignOf(vPathOf(0), vFromItem(0))) }

// onInput is a call that sets the key part, field 0, from the view's input.
func onInput(m int) []any { return vCallOf(m, vAssignOf(vPathOf(0), vFromInput())) }

// opens is the link of a collection's entry to the view of its thing: the
// view's input, of the key type, is the item's field 0.
func opens(view string, key int) []any {
	return []any{view, nil, nil, []any{key, list(vAssignOf(vPathOf(), vFromItem(0)))}}
}

func vCollectionOf(fields map[int]any) []any { return []any{6, sv(fields)} }

func notesViews() (main, note []any) {
	main = vViewOf(vCollectionOf(map[int]any{0: vCallOf(0), 9: opens("note", 64),
		10: list(vActionOf2(onItem(4)), vActionOf2(onItem(5))), 11: []any{vCallOf(2)}, 12: vPathOf(0)}))
	loadNote := vCallOf(1, vAssignOf(vPathOf(0), vFromInput()))
	note = []any{nil, nil, nil, 64, nil, list([]any{7, sv(map[int]any{0: onInput(1), 4: list(
		[]any{2, sv(map[int]any{0: onInput(3), 8: loadNote, 9: list(vAssignOf(vPathOf(1), vFromItem(1)), vAssignOf(vPathOf(2), vFromItem(2)))})},
		vActionOf2(onInput(4)),
		[]any{3, sv(map[int]any{0: onInput(5), 6: []any{""}})},
	)})})}
	return
}

func vActionOf2(call []any) []any { return []any{3, []any{call}} }

func sameJSON(got any, want string) {
	var w any
	must(json.Unmarshal([]byte(want), &w))
	b, err := json.Marshal(got)
	must(err)
	var g any
	must(json.Unmarshal(b, &g))
	if !reflect.DeepEqual(g, w) {
		panic(fmt.Sprintf("the spec's JSON is\n%s\nbut the view is\n%s", want, b))
	}
}

func thingsDocs() []any {
	const (
		documentID = 64 + iota
		entryID
		document
		entry
		getDocument
		listEntries
		getEntry
	)
	return thingsFacet("acme.docs", list(
		aliasDef(documentID, "DocumentId", tString, nil),
		aliasDef(entryID, "EntryId", tString, nil),
		structDef(document, "Document", list(field(0, "id", documentID, 0, nil), field(1, "name", tString, 0, nil)), 0, nil),
		structDef(entry, "Entry", list(field(0, "id", entryID, 0, nil), field(1, "text", tString, 0, nil), field(2, "createdAt", tTimestamp, 0, nil)), 0, nil),
		structDef(getDocument, "GetDocument", list(field(0, "id", documentID, 0, nil)), 0, nil),
		structDef(listEntries, "ListEntries", list(field(0, "document", documentID, 0, nil)), 0, nil),
		structDef(getEntry, "GetEntry", list(field(0, "id", entryID, 0, nil)), 0, nil),
	), list(
		method(0, "listDocuments", tUnit, tList(document), nil, fIdempotent, nil),
		method(1, "getDocument", getDocument, document, nil, fIdempotent, nil),
		method(2, "listEntries", listEntries, tList(entry), nil, fIdempotent, nil),
		method(3, "getEntry", getEntry, entry, nil, fIdempotent, nil),
	))
}

func thingsEvents() []any {
	const (
		eventID = 64 + iota
		event
		change
	)
	return thingsFacet("acme.events", list(
		aliasDef(eventID, "EventId", tString, nil),
		structDef(event, "Event", list(field(0, "id", eventID, 0, nil), field(1, "name", tString, 0, nil)), 0, nil),
		unionDef(change, "EventChange", list(variant(0, "changed", event, 0, nil), variant(1, "removed", eventID, 0, nil), variant(2, "synced", tUnit, 0, nil)), nil),
	), list(
		method(0, "watchEvents", tUnit, tStream(change), nil, fIdempotent|fOutputEnd, nil),
	))
}

func thingsTickets() []any {
	opt := ffOptional
	const (
		ticketID = 64 + iota
		ticket
		listTickets
		ticketPage
		createTicket
		updateTicket
		ticketKey
	)
	return thingsFacet("acme.tickets", list(
		aliasDef(ticketID, "TicketId", tString, nil),
		structDef(ticket, "Ticket", list(field(0, "id", ticketID, 0, nil), field(1, "title", tString, 0, nil), field(2, "parent", tString, 0, nil)), 0, nil),
		structDef(listTickets, "ListTickets", list(field(0, "query", tString, opt, nil), field(1, "pageToken", tString, opt, nil)), 0, nil),
		structDef(ticketPage, "TicketPage", list(field(0, "tickets", tList(ticket), 0, nil), field(1, "nextPageToken", tString, opt, nil)), 0, nil),
		structDef(createTicket, "CreateTicket", list(field(0, "title", tString, 0, nil)), 0, nil),
		structDef(updateTicket, "UpdateTicket", list(field(0, "id", ticketID, 0, nil), field(1, "title", tString, 0, nil)), 0, nil),
		structDef(ticketKey, "TicketKey", list(field(0, "id", ticketID, 0, nil)), 0, nil),
	), list(
		method(0, "listTickets", listTickets, ticketPage, nil, fIdempotent, nil),
		method(1, "createTicket", createTicket, ticket, nil, 0, nil),
		method(2, "updateTicket", updateTicket, ticket, nil, 0, nil),
		method(3, "deleteTicket", ticketKey, tUnit, nil, 0, nil),
	))
}

// thingsPapers is a facet whose lister is scoped: of is required, state and
// query are optional, and query is the search.
func thingsPapers() []any {
	opt := ffOptional
	const (
		paperID = 64 + iota
		state
		paper
		listPapers
	)
	const (
		draft = 64 + iota // State.draft
		final             // State.final
	)
	return thingsFacet("acme.papers", list(
		aliasDef(paperID, "PaperId", tString, nil),
		enumDef(state, "State", list(draft, final), nil),
		structDef(paper, "Paper", list(field(0, "id", paperID, 0, nil), field(1, "title", tString, 0, nil)), 0, nil),
		structDef(listPapers, "ListPapers", list(field(0, "of", tString, 0, nil), field(1, "state", state, opt, nil), field(2, "query", tString, opt, nil)), 0, nil),
	), list(
		method(0, "listPapers", listPapers, tList(paper), nil, fIdempotent, nil),
	), sigil(draft, "State.draft", 0, nil), sigil(final, "State.final", 0, nil))
}

// thingsFiles is a facet whose inputs are values rather than structs: its
// lister's whole input is a filter, and the lister of a file's versions takes
// the file's key as its whole input.
func thingsFiles() []any {
	const (
		fileID = 64 + iota
		versionID
		uri
		file
		version
		moveFile
	)
	opt := ffOptional
	return thingsFacet("acme.files", list(
		aliasDef(fileID, "FileId", tString, nil),
		aliasDef(versionID, "VersionId", tString, nil),
		aliasDef(uri, "Uri", tString, nil),
		structDef(file, "File", list(field(0, "id", fileID, 0, nil), field(1, "name", tString, 0, nil)), 0, nil),
		structDef(version, "Version", list(field(0, "id", versionID, 0, nil), field(1, "name", tString, 0, nil)), 0, nil),
		structDef(moveFile, "MoveFile", list(field(0, "id", fileID, 0, nil), field(1, "after", fileID, opt, nil)), 0, nil),
	), list(
		method(0, "listFiles", uri, tList(file), nil, fIdempotent, nil),
		method(1, "getFile", fileID, file, nil, fIdempotent, nil),
		method(2, "listVersions", fileID, tList(version), nil, fIdempotent, nil),
		method(3, "moveFile", moveFile, tUnit, nil, 0, nil),
	))
}

// thingsShelves is a facet whose lister requires a struct, which is no filter.
func thingsShelves() []any {
	const (
		shelfID = 64 + iota
		shelf
		area
		listShelves
	)
	return thingsFacet("acme.shelves", list(
		aliasDef(shelfID, "ShelfId", tString, nil),
		structDef(shelf, "Shelf", list(field(0, "id", shelfID, 0, nil), field(1, "name", tString, 0, nil)), 0, nil),
		structDef(area, "Area", list(field(0, "room", tString, 0, nil)), 0, nil),
		structDef(listShelves, "ListShelves", list(field(0, "area", area, 0, nil)), 0, nil),
	), list(
		method(0, "listShelves", listShelves, tList(shelf), nil, fIdempotent, nil),
	))
}

// thingsBlobs is a facet with a thing it can get but not list, which it
// makes from a file and whose bytes it gives.
func thingsBlobs() []any {
	const (
		blobID = 64 + iota
		blobInfo
		getBlob
		createBlob
	)
	return thingsFacet("acme.blobs", list(
		aliasDef(blobID, "BlobId", tString, nil),
		structDef(blobInfo, "BlobInfo", list(field(0, "id", blobID, 0, nil), field(1, "name", tString, 0, nil), field(2, "size", tUint, 0, nil)), 0, nil),
		structDef(getBlob, "GetBlob", list(field(0, "id", blobID, 0, nil)), 0, nil),
		structDef(createBlob, "CreateBlob", list(field(0, "name", tString, 0, nil), field(1, "data", tByteStream(), 0, nil)), 0, nil),
	), list(
		method(0, "getBlob", getBlob, blobInfo, nil, fIdempotent, nil),
		method(1, "createBlob", createBlob, blobInfo, nil, fInputEnd, nil),
		method(2, "readBlob", getBlob, tByteStream(), nil, fIdempotent|fOutputEnd, nil),
		method(3, "deleteBlob", getBlob, tUnit, nil, 0, nil),
	))
}

// thingsJobs is a facet whose lister pages by a cursor of bytes and requires
// a list.
func thingsJobs() []any {
	opt := ffOptional
	const (
		jobID = 64 + iota
		cursor
		state
		job
		listJobs
		jobPage
	)
	const (
		running = 64 + iota // JobState.running
		done                // JobState.done
	)
	return thingsFacet("acme.jobs", list(
		aliasDef(jobID, "JobId", tString, nil),
		aliasDef(cursor, "Cursor", tBytes, nil),
		enumDef(state, "JobState", list(running, done), nil),
		structDef(job, "Job", list(field(0, "id", jobID, 0, nil), field(1, "name", tString, 0, nil), field(2, "state", state, 0, nil)), 0, nil),
		structDef(listJobs, "ListJobs", list(field(0, "after", cursor, opt, nil), field(1, "states", tList(state), 0, nil)), 0, nil),
		structDef(jobPage, "JobPage", list(field(0, "jobs", tList(job), 0, nil), field(1, "next", cursor, opt, nil)), 0, nil),
	), list(
		method(0, "listJobs", listJobs, jobPage, nil, fIdempotent, nil),
	), sigil(running, "JobState.running", 0, nil), sigil(done, "JobState.done", 0, nil))
}

// thingVectors are the cases of the things of views.derived: facet in, the
// views out. The expected values are written from the rules, by hand.
func thingVectors() []any {
	const (
		cases      = "views.derived.cases"
		collection = "views.derived.main.thing_collection"
		layout     = "views.derived.main.thing_layout"
		pages      = "views.derived.main.thing_pages"
		filters    = "views.derived.main.thing_filters"
		openByKey  = "views.derived.main.open_by_key"
		thing      = "views.derived.thing.thing_view"
		names      = "views.derived.thing.thing_view_names"

		derivedLayout = "views.derived.main.derived_layout"
	)
	notes := thingsNotes()
	notesMain, notesNote := notesViews()
	sameJSON(viewJSON(notesMain), notesMainJSON)
	sameJSON(viewJSON(notesNote), notesNoteJSON)

	// acme.docs: a document's view holds the record of the document and, in a
	// section, the entries that stand under it.
	docs := thingsDocs()
	docsMain := vViewOf(vCollectionOf(map[int]any{0: vCallOf(0), 9: opens("document", 64)}))
	docsDocument := []any{nil, nil, nil, 64, nil, list(
		[]any{7, sv(map[int]any{0: onInput(1)})},
		vSectionOf("List entries", vCollectionOf(map[int]any{0: onInput(2), 6: 83, 9: opens("entry", 65)})),
	)}
	docsEntry := []any{nil, nil, nil, 65, nil, list([]any{7, sv(map[int]any{0: onInput(3)})})}

	events := thingsEvents()
	eventsMain := vViewOf(vCollectionOf(map[int]any{0: vCallOf(0), 1: vPathOf(0), 3: vPathOf(1)}))

	tickets := thingsTickets()
	ticketsMain := vViewOf(
		vCollectionOf(map[int]any{0: vCallOf(0), 1: vPathOf(0), 6: 82, 10: list(vActionOf2(onItem(3))), 11: []any{vCallOf(1)}, 12: vPathOf(0),
			14: []any{vPathOf(1), vPathOf(1)}}),
		vFormOf(2))

	papersMain := vViewOf(vCollectionOf(map[int]any{0: vCallOf(0), 12: vPathOf(2), 13: list(
		sv(map[int]any{0: vPathOf(0)}), sv(map[int]any{0: vPathOf(1)}))}))
	shelvesMain := vViewOf(vCollectionOf(map[int]any{0: vCallOf(0), 13: list(sv(map[int]any{0: vPathOf(0)}))}))
	blobsMain := vViewOf([]any{2, sv(map[int]any{0: vCallOf(0), 6: opens("blob-info", 64)})}, vFormOf(1))
	blobsInfo := []any{nil, nil, nil, 64, nil, list([]any{7, sv(map[int]any{0: onInput(0), 4: list(
		vActionOf2(onInput(2)), []any{3, sv(map[int]any{0: onInput(3), 6: []any{""}})})})})}
	jobsMain := vViewOf(vCollectionOf(map[int]any{0: vCallOf(0), 1: vPathOf(0), 13: list(sv(map[int]any{0: vPathOf(1)})), 14: []any{vPathOf(0), vPathOf(1)}}))
	wholeInput := vCallOf(2, vAssignOf(vPathOf(), vFromInput()))
	filesMain := vViewOf(vCollectionOf(map[int]any{0: vCallOf(0), 9: opens("file", 64), 13: list(sv(map[int]any{0: vPathOf()}))}))
	filesFile := []any{nil, nil, nil, 64, nil, list(
		[]any{7, sv(map[int]any{0: vCallOf(1, vAssignOf(vPathOf(), vFromInput())), 4: list([]any{2, sv(map[int]any{0: onInput(3), 8: vCallOf(1, vAssignOf(vPathOf(), vFromInput()))})})})},
		vSectionOf("List versions", vCollectionOf(map[int]any{0: wholeInput})),
	)}

	return []any{
		derivedVector("notes-main", cases, "The main view of the canonical acme.notes: a collection of the Note, whose lister listNotes has the optional field query, so that is its query; an entry opens the view note with its id as the input; the actions of an entry are the methods of effect run and delete, with the id set from the item; and its add is the form of createNote. The getter, the maker and the other thing methods are left out of the body.",
			notes, "use", "", []string{"note"}, notesMain),
		derivedVector("notes-note", cases, "The view note of the canonical acme.notes: a record of getNote with the key set from the view's input, and the commands on the note: updateNote as a form that loads the note with getNote and starts with its title and body, archiveNote as an action, and deleteNote as an action that leaves the view for the main view.",
			notes, "use", "note", []string{"note"}, notesNote),
		derivedVector("docs-main", collection, "A thing with a lister that has nothing to fill but filter fields gets a collection in the main view and opens its view; a thing whose lister takes a key of a thing that has a view stands under that thing and has no collection here, nor has the method of the thing's view.",
			docs, "use", "", []string{"document", "entry"}, docsMain),
		derivedVector("docs-document", thing, "The view of a thing holds the record of its getter, and the collection of each thing whose lister takes this thing's key, in a section titled with the lister's title, its key set from the view's input; a thing with a field of role body, one of role created and none of role title is a timeline.",
			docs, "use", "document", []string{"document", "entry"}, docsDocument),
		derivedVector("docs-entry", thing, "A thing with a getter has a view of its own though no collection of it is in the main view; with no thing method and nothing under it, its record has only the call.",
			docs, "use", "entry", []string{"document", "entry"}, docsEntry),
		derivedVector("papers-main", filters, "A lister scoped by what a person names is still a collection: its filters are the fields of its input that are a String, a number, a Bool, a timestamp, a uuid or an enum, in ascending field ID order with only their path, the required one, of, among them; the search field query is the collection's query and no filter.",
			thingsPapers(), "use", "", nil, papersMain),
		derivedVector("files-main", filters, "A lister whose whole input is a value a person can type is a collection with one filter, of the empty path; the lister of a file's versions, whose whole input is the key of a thing with a view, stands under the file instead.",
			thingsFiles(), "use", "", []string{"file"}, filesMain),
		derivedVector("files-file", thing, "A lister whose whole input is this thing's key is a collection in the thing's view, its whole input set from the view's input; a method whose input holds the key once required and once optional names this thing by the required one, so it is a command of the record, a form of effect update that loads the thing.",
			thingsFiles(), "use", "file", []string{"file"}, filesFile),
		derivedVector("shelves-main", filters, "A required field of a lister's input is a filter field whatever its type, even a struct, asked at the head of the collection before its first call.",
			thingsShelves(), "use", "", nil, shelvesMain),
		derivedVector("blobs-main", openByKey, "A thing that has a view of its own and that no method lists is opened by its key: a form of its getter, whose then opens the thing's view with the result's id; the maker, which takes the bytes of a file and has no collection to stand by, is a form, an upload.",
			thingsBlobs(), "use", "", []string{"blob-info"}, blobsMain),
		derivedVector("blobs-blob-info", thing, "The thing's view: the record of its getter, a method whose output is a byte stream, a download, as an action on it, and the delete as an action that leaves for the main view.",
			thingsBlobs(), "use", "blob-info", []string{"blob-info"}, blobsInfo),
		derivedVector("jobs-main", pages, "A lister pages by an optional after in its input and an optional next in its output of one type, here an alias of bytes; a required list is a filter field, which a person may leave empty, and the cursor is none.",
			thingsJobs(), "use", "", nil, jobsMain),
		derivedVector("events-main", collection, "A lister that streams a union of the thing, its key and a marker is a collection whose path is the thing's variant and whose remove is the key's variant.",
			events, "use", "", nil, eventsMain),
		derivedVector("tickets-main", pages, "A lister with a query, page tokens and a list in a struct: path is the field of the list, query is the input's field, page has the tags of the two tokens; a thing with a field of role parent is a tree; the maker is the add, the delete method an action of every entry; the thing has no getter, so it has no view and its entries open none; the update method, which no entry holds, is drawn as any other method.",
			tickets, "use", "", nil, ticketsMain),
	}
}

// noDerivedVector is the names the hub derives no view for
// (views.serving.hub_facet.which_view): any name that is neither the main view
// nor a thing's, and the name of a thing without a getter.
func noDerivedVector() O {
	return o("name", "views/derived/none", "description", "A name the hub derives no view for is not found: one that is no thing's view name, one the facet has no thing of, and the name of a thing that has no getter (the facet acme.tickets has the thing Ticket).",
		"spec", "views.serving.hub_facet.which_view", "type", "no_derived_view", "caller_level", "use", "cases", []any{
			o("facet", tj(thingsNotes()), "view_names", list("notes", "Note", "note-key", "list-notes", "other")),
			o("facet", tj(thingsTickets()), "view_names", list("ticket", "create-ticket")),
		})
}

// authoredVector is the table of sparrow.views.serving.annotation: the names
// of the views a facet authors, by its annotation, which counts as absent
// unless it is a map from view names to values that decode as a View.
func authoredVector() O {
	setup := vViewOf(vText("Set up"))
	row := func(note string, annotation any, names ...string) O {
		return o("annotation_cbor", hx(enc(annotation)), "names", list(strs(names)...), "note", note)
	}
	return o("name", "views/serving/authored", "description", "The views a facet authors, read from its sparrow.views annotation: a map from view names to views, in ascending order of name. An annotation that is text (the name of a provider), or is not a map of names that follow the grammar of a facet's, or holds a value that is no View, counts as absent.",
		"spec", "views.serving.annotation.malformed_annotation", "type", "authored_views", "entries", []any{
			row("two views", map[string]any{"setup": setup, "audit.log": setup}, "audit.log", "setup"),
			row("the main view is named by the empty string", map[string]any{"": setup}, ""),
			row("a provider's name", "acme.docs.views"),
			row("not a map", 7),
			row("a name that breaks the grammar makes the whole annotation absent", map[string]any{"setup": setup, "Set Up": setup}),
			row("a value that is no View makes the whole annotation absent", map[string]any{"setup": setup, "audit": "text"}),
			row("a view whose body holds an element of the wrong shape", map[string]any{"setup": []any{nil, nil, []any{[]any{1, "show"}}}}),
		})
}

// descriptionVectors are the tables of views.descriptions, written by hand
// from the spec's rules.
func descriptionVectors() []any {
	pair := func(a, b string) O { return o("name", a, "words", b) }
	words := o("name", "views/descriptions/name-in-words", "description", "A name in words: split at _, - and ., before an upper-case letter after a lower-case letter or a digit, and before an upper-case letter that a lower-case one follows and an upper-case one precedes; lower case, the first letter of the first word upper-cased, joined by spaces.",
		"spec", "views.descriptions.name_in_words_cases", "type", "name_in_words", "entries", []any{
			pair("getParcel", "Get parcel"), pair("weight_grams", "Weight grams"), pair("IN_TRANSIT", "In transit"), pair("HTTPServer", "Http server"),
			pair("parcels.get", "Parcels get"), pair("acme-labels", "Acme labels"), pair("ParcelDesk", "Parcel desk"), pair("getV2Value", "Get v2 value"),
			pair("scan2go", "Scan2go"), pair("a__b", "A b"), pair("ID", "Id"), pair("MyXMLParser", "My xml parser"), pair("ABc", "A bc"), pair("parcel", "Parcel"),
		})

	title := func(name string, annotation any, want, note string) O {
		var a any
		if annotation != nil {
			a = hx(enc(annotation))
		}
		return o("name", name, "annotation_cbor", a, "title", want, "note", note)
	}
	titles := o("name", "views/descriptions/title", "description", "The title of a definition is its sparrow.title, or else its name in words; a sparrow.title that is not text is ignored.",
		"spec", "views.descriptions.title", "type", "title_table", "entries", []any{
			title("ParcelDesk", nil, "Parcel desk", "no annotation"),
			title("ParcelDesk", "Desk", "Desk", "the annotation"),
			title("label_printing", 5, "Label printing", "not text"),
			title("label_printing", []any{"Labels"}, "Label printing", "not text"),
		})

	cons := func(note string, annotation any, want any) O {
		return o("annotation_cbor", hx(enc(annotation)), "constraints", want, "note", note)
	}
	constraints := o("name", "views/descriptions/constraints", "description", "The constraints of a field or an alias. A bound is an integer or decimal text and is read as text; a count is an unsigned integer; format is one of email, uri, date, time, password, multiline, host and hex. An annotation that doesn't have this shape is ignored, as the null of these entries.",
		"spec", "views.descriptions.malformed_descriptions", "type", "constraints_table", "entries", []any{
			cons("integer bounds", map[string]any{"min": 0, "max": 100}, o("min", "0", "max", "100")),
			cons("decimal text bounds", map[string]any{"min": "-0.5", "max": "2.5"}, o("min", "-0.5", "max", "2.5")),
			cons("a string's", map[string]any{"minLength": 3, "maxLength": 40, "pattern": "^[a-z]+$", "format": "email"},
				o("minLength", 3, "maxLength", 40, "pattern", "^[a-z]+$", "format", "email")),
			cons("a list's", map[string]any{"minItems": 1, "maxItems": 8}, o("minItems", 1, "maxItems", 8)),
			cons("none", map[string]any{}, o()),
			cons("a format that is multiline", map[string]any{"format": "multiline"}, o("format", "multiline")),
			cons("a format that is host", map[string]any{"format": "host"}, o("format", "host")),
			cons("a format that is hex", map[string]any{"format": "hex"}, o("format", "hex")),
			cons("a format that is none of these", map[string]any{"format": "iban"}, nil),
			cons("a count that is negative", map[string]any{"minLength": -1}, nil),
			cons("a count that is text", map[string]any{"maxItems": "3"}, nil),
			cons("a bound that is not a number", map[string]any{"min": "abc"}, nil),
			cons("a bound that is a float", map[string]any{"min": 1.5}, nil),
			cons("a pattern that is no text", map[string]any{"pattern": 5}, nil),
			cons("not a map", []any{"min", 1}, nil),
		})

	ex := func(note string, annotation any, want any) O {
		return o("annotation_cbor", hx(enc(annotation)), "examples", want, "note", note)
	}
	examples := o("name", "views/descriptions/examples", "description", "The examples of a method: a list of maps whose name, input, output and error are text. An annotation that doesn't have this shape is ignored, as the null of these entries.",
		"spec", "views.descriptions.malformed_descriptions", "type", "examples_table", "entries", []any{
			ex("two", []any{
				map[string]any{"name": "labelled", "input": `{"id": "p_1042"}`, "output": `{"id": "p_1042"}`},
				map[string]any{"name": "unknown", "input": `{"id": "p_0000"}`, "error": "not_found"},
			}, []any{
				o("name", "labelled", "input", `{"id": "p_1042"}`, "output", `{"id": "p_1042"}`),
				o("name", "unknown", "input", `{"id": "p_0000"}`, "error", "not_found"),
			}),
			ex("none", []any{}, []any{}),
			ex("an input that is no text", []any{map[string]any{"input": 7}}, nil),
			ex("an entry that is no map", []any{"labelled"}, nil),
			ex("not a list", map[string]any{"name": "labelled"}, nil),
		})
	ref := func(note string, annotation any, want ...any) O {
		var w any
		if want != nil {
			w = want
		}
		return o("annotation_cbor", hx(enc(annotation)), "refs", w, "note", note)
	}
	job := map[string]any{"facet": "acme.jobs", "view": "job"}
	user := map[string]any{"facet": "acme.users", "view": "user", "prefix": "user:"}
	group := map[string]any{"facet": "acme.groups", "view": "group", "prefix": "group:"}
	refs := o("name", "views/descriptions/refs", "description", "The sparrow.ref of a field, a variant or an alias, as a list of refs: a map whose facet is a facet's name as its node publishes it, whose view is a view's name, the empty one the main view's, and whose prefix, where it has one, is text; or a list of such maps, each but the last with a prefix. An annotation that doesn't have this shape is ignored, as the null of these entries.",
		"spec", "views.descriptions.references.ref_types", "type", "ref_table", "entries", []any{
			ref("a job's view", job, o("facet", "acme.jobs", "view", "job")),
			ref("the main view", map[string]any{"facet": "acme.jobs", "view": ""}, o("facet", "acme.jobs", "view", "")),
			ref("a prefix", user, o("facet", "acme.users", "view", "user", "prefix", "user:")),
			ref("several, each with a prefix", []any{user, group}, o("facet", "acme.users", "view", "user", "prefix", "user:"), o("facet", "acme.groups", "view", "group", "prefix", "group:")),
			ref("several, the last with none", []any{user, job}, o("facet", "acme.users", "view", "user", "prefix", "user:"), o("facet", "acme.jobs", "view", "job")),
			ref("several, one but the last with none", []any{job, user}),
			ref("an empty list", []any{}),
			ref("a prefix that is no text", map[string]any{"facet": "acme.users", "view": "user", "prefix": 7}),
			ref("no view", map[string]any{"facet": "acme.jobs"}),
			ref("no facet", map[string]any{"view": "job"}),
			ref("a listed name, with its link", map[string]any{"facet": "office/acme.jobs", "view": "job"}),
			ref("a facet's name outside the grammar", map[string]any{"facet": "Acme.Jobs", "view": "job"}),
			ref("a view's name outside the grammar", map[string]any{"facet": "acme.jobs", "view": "Job"}),
			ref("a view that is no text", map[string]any{"facet": "acme.jobs", "view": 7}),
			ref("not a map", "acme.jobs"),
		})
	return []any{words, titles, constraints, examples, refs, roleVectors(), effectVectors(), meaningVectors()}
}

// roleVectors is the table of views.descriptions.roles: the role each field of
// a struct takes. A field is its name, its type (string, uint, timestamp,
// bool or tags, a list of strings) and its sparrow.role, if it has one.
func roleVectors() O {
	type f struct {
		name, typ, role string
	}
	row := func(note string, fields []f, roles ...any) O {
		var fs []any
		for _, x := range fields {
			var r any
			if x.role != "" {
				r = x.role
			}
			fs = append(fs, o("name", x.name, "type", x.typ, "annotation", r))
		}
		return o("note", note, "fields", list(fs...), "roles", list(roles...))
	}
	one := func(name, typ string, role any) O {
		return row("a field named "+name, []f{{name, typ, ""}}, role)
	}
	return o("name", "views/descriptions/roles", "description", "The role of each field of a struct, listed by tag order: its sparrow.role, else the role the table gives its name in words, compared without case, where no other field of the struct has that role already by a sparrow.role or an earlier field; and none where its type can't play the role. A role is null where the field has none.",
		"spec", "views.descriptions.roles.role_by_name", "type", "role_table", "entries", []any{
			one("id", "string", "id"), one("name", "string", "title"), one("title", "string", "title"), one("displayName", "string", "title"), one("label", "string", "title"),
			one("summary", "string", "summary"), one("description", "string", "summary"), one("preview", "string", "summary"),
			one("body", "string", "body"), one("content", "string", "body"), one("text", "string", "body"),
			one("mediaType", "string", "media_type"), one("content_type", "string", "media_type"), one("MIME_TYPE", "string", "media_type"),
			one("status", "string", "status"), one("state", "string", "status"), one("phase", "string", "status"),
			one("progress", "uint", "progress"),
			one("created", "timestamp", "created"), one("createdAt", "timestamp", "created"),
			one("updated", "timestamp", "updated"), one("updatedAt", "timestamp", "updated"), one("modified_at", "timestamp", "updated"), one("lastSeenAt", "timestamp", "updated"),
			one("author", "string", "person"), one("owner", "string", "person"), one("createdBy", "string", "person"), one("by", "string", "person"),
			one("image", "string", "image"), one("avatar", "string", "image"), one("picture", "string", "image"), one("thumbnail", "string", "image"),
			one("url", "string", "url"), one("href", "string", "url"), one("link", "string", "url"), one("webUrl", "string", "url"),
			one("tags", "tags", "tag"), one("labels", "tags", "tag"),
			one("parent", "string", "parent"), one("parentId", "string", "parent"), one("facet", "string", "facet"),
			one("identifier", "string", nil), one("time", "timestamp", nil), one("subtitle", "string", nil),
			one("id", "bool", nil), one("name", "uint", nil), one("created", "string", nil), one("progress", "string", nil), one("tags", "uint", nil), one("url", "uint", nil), one("facet", "uint", nil),
			row("a sparrow.role beats the name, and takes the role from a field named for it", []f{{"id", "string", ""}, {"heading", "string", "title"}, {"name", "string", ""}},
				"id", "title", nil),
			row("of several fields named for one role, the first in tag order takes it", []f{{"id", "string", ""}, {"name", "string", ""}, {"title", "string", ""}, {"label", "string", ""}},
				"id", "title", nil, nil),
			row("a field of a type that can't play the role leaves it to a later one", []f{{"name", "uint", ""}, {"title", "string", ""}}, nil, "title"),
			row("a role a field gets from its sparrow.role whatever its name", []f{{"when", "timestamp", "time"}, {"what", "string", "status"}, {"state", "string", ""}},
				"time", "status", nil),
			row("a sparrow.role the type can't play is ignored, and the name decides", []f{{"name", "string", "progress"}}, "title"),
		})
}

// effectVectors is the table of views.descriptions.effects.effect: the effect
// of a method by its sparrow.effect, else by the first word of its name.
func effectVectors() O {
	row := func(name string, annotation any, effect string) O {
		var a any
		if annotation != nil {
			a = hx(enc(annotation))
		}
		return o("name", name, "annotation_cbor", a, "effect", effect)
	}
	var entries []any
	for _, g := range []struct {
		effect string
		words  []string
	}{
		{"read", []string{"get", "list", "watch", "read", "search", "find", "show"}},
		{"create", []string{"create", "add", "new", "make", "post", "invite"}},
		{"update", []string{"update", "set", "edit", "rename", "move", "change", "describe"}},
		{"delete", []string{"delete", "remove", "destroy", "revoke", "purge", "drop"}},
	} {
		for _, w := range g.words {
			entries = append(entries, row(w+"Thing", nil, g.effect))
		}
	}
	entries = append(entries,
		row("list_notes", nil, "read"), row("GetNote", nil, "read"), row("SEARCH", nil, "read"), row("delete-note", nil, "delete"), row("HTTPGet", nil, "run"),
		row("archiveNote", nil, "run"), row("run", nil, "run"), row("getawayNow", nil, "run"), row("listen", nil, "run"),
		row("archiveNote", "delete", "delete"), row("getReport", "run", "run"), row("deleteAll", "read", "read"),
		row("getReport", "explode", "read"), row("archiveNote", 7, "run"))
	return o("name", "views/descriptions/effects", "description", "The effect of a method: its sparrow.effect, else read for a name whose first word in words, without case, is get, list, watch, read, search, find or show; create for create, add, new, make, post or invite; update for update, set, edit, rename, move, change or describe; delete for delete, remove, destroy, revoke, purge or drop; and run for any other. A sparrow.effect that is no effect's name or no text is ignored.",
		"spec", "views.descriptions.effects.effect", "type", "effect_table", "entries", entries)
}

// meaningVectors is the table of the meanings a renderer reads of an
// annotation: sparrow.tone, sparrow.unit and sparrow.media_type are text, and
// a tone that is no tone's name counts as none.
func meaningVectors() O {
	row := func(key string, annotation any, want any, note string) O {
		return o("key", key, "annotation_cbor", hx(enc(annotation)), "value", want, "note", note)
	}
	var entries []any
	for _, t := range []string{"neutral", "info", "positive", "caution", "critical"} {
		entries = append(entries, row("sparrow.tone", t, t, "tone "+t))
	}
	entries = append(entries,
		row("sparrow.tone", "loud", nil, "a tone that is none"),
		row("sparrow.tone", "Critical", nil, "a tone's name is in lower case"),
		row("sparrow.tone", 4, nil, "a tone that is no text"),
		row("sparrow.unit", "By", "By", "a unit"),
		row("sparrow.unit", "{request}", "{request}", "a counted unit"),
		row("sparrow.unit", 1, nil, "a unit that is no text"),
		row("sparrow.media_type", "text/markdown", "text/markdown", "a media type"),
		row("sparrow.media_type", []any{"text/markdown"}, nil, "a media type that is no text"),
	)
	return o("name", "views/descriptions/meanings", "description", "The tone, unit and media type an annotation gives, as text; null where the annotation is no text, or a tone that is none of the five.",
		"spec", "views.descriptions.malformed_descriptions", "type", "meaning_table", "entries", entries)
}

// watchedVectors are the canonical cases of views.rendering.watched: the
// facet acme.things, whose method 0 watches its Event, replayed through a
// Display. The entries are written by hand from the rules: each as the key
// and the index of the item it draws, in the order the keys came.
func watchedVectors() []any {
	facet := facetNamed("acme.things", list(
		structDef(64, "Thing", list(field(0, "id", tString, 0, nil), field(1, "name", tString, 0, nil), field(2, "state", tString, 0, nil)), 0, nil),
		unionDef(65, "Event", list(variant(0, "changed", 64, 0, nil), variant(1, "removed", tString, 0, nil), variant(2, "synced", tUnit, 0, nil)), nil),
	), nil, service(0, "Things", list(method(0, "watch", tUnit, tStream(65), nil, fIdempotent|fOutputEnd, nil)), nil))
	if _, e := validateFacet(facet); e != nil {
		panic(e)
	}
	changed := func(id, name, state string) []any { return []any{0, list(id, name, state)} }
	removed := func(id string) []any { return []any{1, id} }
	synced := []any{2, nil}
	// A Display's fields are path, fields, latest, each, key and remove.
	vector := func(name, desc string, display []any, items []any, entries ...any) O {
		itemsJSON := []any{}
		for _, x := range items {
			itemsJSON = append(itemsJSON, jsonForm(facet, 65, x.([]any)))
		}
		return o("name", "views/watched/"+name, "description", desc, "spec", "views.rendering.watched", "type", "keyed_stream",
			"facet", tj(facet), "method", 0, "display", tj(display), "display_cbor", hx(enc(display)), "display_json", jsonForm(viewsFacet(22), vDisplay, display),
			"items", itemsJSON, "entries", entries)
	}
	entry := func(key string, item int) []any { return list(key, item) }
	return []any{
		vector("things", "The things a watch answers: a change of a thing replaces its entry where it stands, a removal drops the entry of its key, the removal of a key with none changes nothing, and the marker draws no entry. After each item, the entries are the keys with the item each draws.",
			[]any{nil, list(list(0, 1), list(0, 2)), nil, nil, list(0, 0), list(1)},
			list(changed("t1", "Lamp", "on"), changed("t2", "Desk", "on"), synced, changed("t1", "Lamp", "off"), removed("t2"), removed("t9"), changed("t3", "Fan", "on")),
			list(entry("t1", 0)), list(entry("t1", 0), entry("t2", 1)), list(entry("t1", 0), entry("t2", 1)), list(entry("t1", 3), entry("t2", 1)),
			list(entry("t1", 3)), list(entry("t1", 3)), list(entry("t1", 3), entry("t3", 6))),
		vector("latest", "With latest the display keeps only the latest entry: an item that draws one replaces it, a removal of its key leaves none, and a removal of another key changes nothing.",
			[]any{nil, nil, true, nil, list(0, 0), list(1)},
			list(changed("t1", "Lamp", "on"), changed("t2", "Desk", "on"), removed("t1"), removed("t2"), changed("t3", "Fan", "on"), removed("t9")),
			list(entry("t1", 0)), list(entry("t2", 1)), list(entry("t2", 1)), list(), list(entry("t3", 4)), list(entry("t3", 4))),
	}
}

func viewsVectors() O {
	vs := hubfacetVectors("views", viewsIface(), viewsFacet(22),
		"The canonical interface document of sparrow.views 2.3, which the library generates from the spec's contract: the types View (64) to Embed (93), the sigils 64 to 91 of the enums Intent, Control, Layout and Tone, Control's last value, hex, being 91, and service 0 Views with one method, 0 open, which takes an OpenView and returns a stream of View ([3, 64]); its flags are 0x10 (output end) and no other. The document is named sparrow.views, version \"2.3.0\", carries no annotations, and its method lists no errors, since every error it uses is a core code.",
		"A hub's sparrow.views facet under facet ID 22 (the hub's choice): name sparrow.views, version 2.3.0, the interface's types, service and sigils, and implements the interface hash. It implements views/interface.",
		"views.contract, schema.interfaces, schema.canonical_form", "views.serving.hub_facet.views_facet, schema.interfaces")
	for _, c := range derivedCases() {
		vs = append(vs, derivedVector(c.name, c.spec, c.desc, c.facet(), c.level, "", nil, vViewOf(c.want...)))
	}
	vs = append(vs, layoutVectors()...)
	vs = append(vs, thingVectors()...)
	vs = append(vs, noDerivedVector())
	vs = append(vs, authoredVector())
	vs = append(vs, watchedVectors()...)
	vs = append(vs, descriptionVectors()...)
	return o("area", "views", "vectors", vs)
}
