package main

import (
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
)

// Views (spec: spec/sparrow/views): the interface of the hub's sparrow.views
// facet, the main views derived from facets (views.derived.cases) and the
// description annotations. A view is tested as a value: a facet in, a view out.

// The types of sparrow.views v1, by their IDs.
const (
	vView = 64 + iota
	vElement
	vCall
	vAssign
	vPath
	vSource
	vLiteral
	vShow
	vDisplay
	vForm
	vViewLink
	vGroup
	vViewInput
	vOpenView
)

func viewsIface() []any {
	opt := ffOptional
	types := list(
		structDef(vView, "View", list(field(0, "title", tString, opt, nil), field(1, "input", tUint, opt, nil), field(2, "body", tList(vElement), 0, nil)), 0, nil),
		unionDef(vElement, "Element", list(variant(0, "text", tString, 0, nil), variant(1, "show", vShow, 0, nil), variant(2, "form", vForm, 0, nil),
			variant(3, "action", vForm, 0, nil), variant(4, "link", vViewLink, 0, nil), variant(5, "group", vGroup, 0, nil)), nil),
		structDef(vCall, "Call", list(field(0, "method", tUint, 0, nil), field(1, "set", tList(vAssign), opt, nil)), 0, nil),
		structDef(vAssign, "Assign", list(field(0, "to", vPath, 0, nil), field(1, "from", vSource, 0, nil)), 0, nil),
		aliasDef(vPath, "Path", tList(tUint), nil),
		unionDef(vSource, "Source", list(variant(0, "item", vPath, 0, nil), variant(1, "input", vPath, 0, nil), variant(2, "value", vLiteral, 0, nil)), nil),
		unionDef(vLiteral, "Literal", list(variant(0, "bool", tBool, 0, nil), variant(1, "int", tInt, 0, nil), variant(2, "text", tString, 0, nil)), nil),
		structDef(vShow, "Show", list(field(0, "call", vCall, opt, nil), field(1, "display", vDisplay, opt, nil)), 0, nil),
		structDef(vDisplay, "Display", list(field(0, "path", vPath, opt, nil), field(1, "fields", tList(vPath), opt, nil),
			field(2, "latest", tBool, opt, nil), field(3, "each", tList(vElement), opt, nil), field(4, "key", vPath, opt, nil), field(5, "remove", vPath, opt, nil)), 0, nil),
		structDef(vForm, "Form", list(field(0, "call", vCall, 0, nil), field(1, "label", tString, opt, nil), field(2, "confirm", tString, opt, nil),
			field(3, "result", vDisplay, opt, nil), field(4, "then", vViewLink, opt, nil)), 0, nil),
		structDef(vViewLink, "ViewLink", list(field(0, "view", tString, 0, nil), field(1, "label", tString, opt, nil), field(2, "input", vViewInput, opt, nil)), 0, nil),
		structDef(vGroup, "Group", list(field(0, "title", tString, opt, nil), field(1, "body", tList(vElement), 0, nil)), 0, nil),
		structDef(vViewInput, "ViewInput", list(field(0, "type", tUint, 0, nil), field(1, "set", tList(vAssign), 0, nil)), 0, nil),
		structDef(vOpenView, "OpenView", list(field(0, "facet", tString, opt, nil), field(1, "view", tString, opt, nil), field(2, "input", tDynamic, opt, nil)), 0, nil),
	)
	open := method(0, "open", vOpenView, tStream(vView), nil, fOutputEnd, nil)
	return ifaceDoc("sparrow.views", "1.1.0", types, list(service(0, "Views", list(open), nil)), nil)
}

func viewsFacet(id int) []any {
	i := viewsIface()
	return facetDoc(id, "sparrow.views", "1.1.0", i[2].([]any), i[3].([]any), i[4].([]any), ifaceHash(i), nil, nil)
}

// The elements of a view, as the values they encode to.
func vText(s string) []any    { return []any{0, s} }
func vShowOf(m int) []any     { return []any{1, []any{[]any{m}}} }
func vFormOf(m int) []any     { return []any{2, []any{[]any{m}}} }
func vActionOf(m int) []any   { return []any{3, []any{[]any{m}}} }
func vLink(name string) []any { return []any{4, []any{name}} }
func vGroupOf(title string, els ...any) []any {
	return []any{5, []any{title, list(els...)}}
}
func vViewOf(els ...any) []any { return []any{nil, nil, list(els...)} }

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
	cSummary  = 64 + iota // struct { count: uint }
	cFilter               // struct { limit?, query? }: every field optional
	cLookup               // struct { id }: a required field
	cRetired              // struct { old: dynamic, removed; note? }: a tombstone and an optional field
	cNothing              // alias of unit
	cNarrow               // alias of Filter
	cAnything             // alias of dynamic
	cBag                  // struct { data: map<string, Anything> }
	cNullable             // struct { note: optional string }: a required field that may be null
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
	return facetOf(types, nil, service(0, "Cases", list(method(0, "run", c.in, c.out, nil, c.flags, c.ann)), nil))
}

func derivedCases() []viewCase {
	const (
		shown   = "views.derived.shown_on_open"
		actions = "views.derived.derived_actions"
		forms   = "views.derived.derived_forms"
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
		{name: "input-byte-stream", spec: layout, desc: "A method whose input is a byte stream is not drawn.",
			flags: fInputEnd, in: tByteStream(), out: tUnit, want: nil},
		{name: "output-byte-stream", spec: layout, desc: "A method whose output is a byte stream is not drawn.",
			flags: fOutputEnd, in: tUnit, out: tByteStream(), want: nil},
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

// derivedVector is one case: facet in, view out.
func derivedVector(name, spec, desc string, facet []any, level string, view []any) O {
	if _, e := validateFacet(facet); e != nil {
		panic(e)
	}
	if level == "" {
		level = "use"
	}
	return o("name", "views/derived/"+name, "description", desc, "spec", spec, "type", "derived_view",
		"facet", tj(facet), "caller_level", level, "view", tj(view), "view_cbor", hx(enc(view)), "view_json", viewJSON(view))
}

// The facets of the other cases of the layout, and the example of
// views.derived.cases.

func layoutVectors() []any {
	const (
		layout = "views.derived.derived_layout"
		one    = "views.derived.one_service"
	)
	summary, lookup := caseType(cSummary), caseType(cLookup)
	peek := func(id int) []any { return method(id, "peek", tUnit, cSummary, nil, fIdempotent, nil) }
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
		derivedVector("two-services", layout, "Each service with a drawn method is a group, in ascending service ID order, titled with the service's sparrow.title or else its name in words, and holds its drawn methods in ascending method ID order, though the facet lists them in another order.",
			twoServices, "use", vViewOf(vGroupOf("Labels", vFormOf(0)), vGroupOf("Parcel desk", vShowOf(1), vActionOf(3)))),
		derivedVector("one-service-flattened", one, "A facet with exactly one service that has a drawn method puts that method's element in the body itself, with no group; the service Intake has none.",
			facetOf(list(summary), nil, service(0, "Intake", list(method(0, "feed", tStream(cSummary), tUnit, nil, fInputEnd, nil)), nil),
				service(1, "Desk", list(peek(1)), nil)), "use", vViewOf(vShowOf(1))),
		derivedVector("authored-links", layout, "A facet that authors the views setup and audit.log, and no main view, gets a link to each first, in ascending order of name and with nothing else set, and then its groups.",
			desk(authored("setup", "audit.log")), "use", vViewOf(vLink("audit.log"), vLink("setup"), vGroupOf("Intake", vShowOf(0)), vGroupOf("Desk", vActionOf(1)))),
		derivedVector("authored-link-one-service", one, "The elements of the one service follow the links.",
			facetOf(list(summary), authored("setup"), service(0, "Cases", list(peek(0)), nil)), "use", vViewOf(vLink("setup"), vShowOf(0))),
		derivedVector("mixed-levels-use", "views.derived.drawn_method", "A caller with use gets the elements of the methods it is allowed to call only.",
			mixed, "use", vViewOf(vShowOf(0))),
		derivedVector("mixed-levels-manage", "views.derived.drawn_method", "A caller with manage gets the element of a method annotated \"sparrow.level\": \"manage\" as well.",
			mixed, "manage", vViewOf(vShowOf(0), vActionOf(1))),
		derivedVector("parcels", "views.derived.cases", "The acme.parcels example: getParcel and createLabel take a required field, watchParcel is not idempotent and takes one, so each is a form; uploadScans and navigate take streams, so they are not drawn.",
			parcels, "use", vViewOf(vFormOf(0), vFormOf(1), vFormOf(2))),
	}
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
	constraints := o("name", "views/descriptions/constraints", "description", "The constraints of a field or an alias. A bound is an integer or decimal text and is read as text; a count is an unsigned integer; format is one of email, uri, date, time and password. An annotation that doesn't have this shape is ignored, as the null of these entries.",
		"spec", "views.descriptions.malformed_descriptions", "type", "constraints_table", "entries", []any{
			cons("integer bounds", map[string]any{"min": 0, "max": 100}, o("min", "0", "max", "100")),
			cons("decimal text bounds", map[string]any{"min": "-0.5", "max": "2.5"}, o("min", "-0.5", "max", "2.5")),
			cons("a string's", map[string]any{"minLength": 3, "maxLength": 40, "pattern": "^[a-z]+$", "format": "email"},
				o("minLength", 3, "maxLength", 40, "pattern", "^[a-z]+$", "format", "email")),
			cons("a list's", map[string]any{"minItems": 1, "maxItems": 8}, o("minItems", 1, "maxItems", 8)),
			cons("none", map[string]any{}, o()),
			cons("a format that is none of the five", map[string]any{"format": "iban"}, nil),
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
	return []any{words, titles, constraints, examples}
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
		"The canonical interface document of sparrow.views v1, which the library generates from the spec's contract: the types View (64) to OpenView (77), no sigils, and service 0 Views with one method, 0 open, which takes an OpenView and returns a stream of View ([3, 64]); its flags are 0x10 (output end) and no other. The document is named sparrow.views, version \"1.1.0\", carries no annotations, and its method lists no errors, since every error it uses is a core code.",
		"A hub's sparrow.views facet under facet ID 22 (the hub's choice): name sparrow.views, version 1.1.0, the interface's types and service, and implements the interface hash. It implements views/interface.",
		"views.contract, schema.interfaces, schema.canonical_form", "views.serving.hub_facet.views_facet, schema.interfaces")
	for _, c := range derivedCases() {
		vs = append(vs, derivedVector(c.name, c.spec, c.desc, c.facet(), c.level, vViewOf(c.want...)))
	}
	vs = append(vs, layoutVectors()...)
	vs = append(vs, authoredVector())
	vs = append(vs, watchedVectors()...)
	vs = append(vs, descriptionVectors()...)
	return o("area", "views", "vectors", vs)
}
