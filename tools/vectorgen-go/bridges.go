package main

import (
	"math"

	"github.com/fxamacker/cbor/v2"
)

// bridges.json: the JSON form of values (sparrow.bridges.json), the HTTP
// mapping of methods (sparrow.bridges.http) and the JSON-RPC mapping
// (sparrow.bridges.jsonrpc), over two example facets: the `acme.parcels` of
// sparrow.bridges.cases, and `acme.shapes`, which has a value of every type
// and the routes and params that parcels doesn't.

// Annotation values are CBOR items; the maps below are those of the
// bridge_annotations format, with the members' camelCase names.
type m = map[string]any

const (
	pcAddress = 64 + iota
	pcState
	pcParcel
	pcGetRequest
	pcNotFound
	pcLabelRequest
	pcCreateLabel
	pcLabel
	pcWatchRequest
	pcEvent
	pcScan
	pcUploaded
	pcWaypoint
	pcLabelRef
	pcAck
)

const (
	pgInTransit = 64 + iota // State.in_transit
	pgDelivered             // State.delivered
	pgInvalidAddress
)

// parcelsFacet is the facet `acme.parcels` with the annotations its Heron
// bindings write; go/internal/parcels builds the same facet.
func parcelsFacet() []any {
	req := func(tag int, name string, t any) []any { return field(tag, name, t, 0, nil) }
	opt := func(tag int, name string, t any) []any { return field(tag, name, t, ffOptional, nil) }
	types := list(
		structDef(pcAddress, "Address", list(req(0, "street", tString), req(1, "city", tString)), 0, nil),
		enumDef(pcState, "State", list(pgInTransit, pgDelivered), nil),
		structDef(pcParcel, "Parcel", list(req(0, "id", tString), req(1, "state", pcState),
			field(2, "weight_grams", tUint, 0, ann{"sparrow.http": m{"name": "weightGrams"}}), opt(3, "address", pcAddress)), 0, nil),
		structDef(pcGetRequest, "GetParcelRequest", list(req(0, "id", tString), opt(1, "tenant", tString)), 0, nil),
		structDef(pcNotFound, "ParcelNotFound", list(req(0, "id", tString)), 0, ann{"sparrow.error": m{"status": 404, "id": "parcels.ParcelNotFound"}}),
		structDef(pcLabelRequest, "LabelRequest", list(req(0, "address", pcAddress)), 0, nil),
		structDef(pcCreateLabel, "CreateLabelInput", list(req(0, "request", pcLabelRequest)), 0, nil),
		structDef(pcLabel, "Label", list(req(0, "id", tString), req(1, "service", tString)), 0, nil),
		structDef(pcWatchRequest, "WatchRequest", list(req(0, "id", tString)), 0, nil),
		structDef(pcEvent, "ParcelEvent", list(req(0, "at", tTimestamp), req(1, "what", tString)), 0, nil),
		structDef(pcScan, "Scan", list(req(0, "code", tString)), 0, nil),
		structDef(pcUploaded, "UploadResult", list(req(0, "accepted", tUint)), 0, nil),
		structDef(pcWaypoint, "Waypoint", list(req(0, "lat", tInt), req(1, "lon", tInt)), 0, nil),
		structDef(pcLabelRef, "LabelRef", list(req(0, "id", tString)), 0, nil),
		structDef(pcAck, "Ack", list(req(0, "id", tString)), 0, nil),
	)
	methods := list(
		method(0, "getParcel", pcGetRequest, pcParcel, nil, fIdempotent, ann{
			"sparrow.http":    m{"method": 0, "path": "/parcels/:id", "in": m{"tenant": "header:Tenant"}},
			"sparrow.jsonrpc": m{"name": "parcels.get"},
			"sparrow.proto":   m{"idempotency": 0, "metadata": m{"tenant": "tenant"}},
		}),
		method(1, "createLabel", pcCreateLabel, pcLabel, list(pgInvalidAddress), 0, ann{"sparrow.http": m{"method": 1, "path": "/parcels", "status": 201}}),
		method(2, "watchParcel", pcWatchRequest, tStream(pcEvent), nil, fOutputEnd, ann{"sparrow.http": m{"method": 0, "path": "/parcels/:id/events"}}),
		method(3, "uploadScans", tStream(pcScan), pcUploaded, nil, fInputEnd, nil),
		method(4, "navigate", tStream(pcWaypoint), tStream(pcWaypoint), nil, fInputEnd|fOutputEnd, nil),
		method(5, "labelImage", pcLabelRef, tBytes, nil, 0, ann{"sparrow.http": m{"method": 0, "path": "/labels/:id/image", "produces": "image/png"}}),
		method(6, "acknowledge", pcAck, tUnit, nil, fNotification, nil),
	)
	sigils := list(
		sigil(pgInTransit, "State.in_transit", 0, nil), sigil(pgDelivered, "State.delivered", 0, nil),
		sigil(pgInvalidAddress, "InvalidAddress", 1, ann{
			"sparrow.error": m{"status": 422}, "sparrow.jsonrpc": m{"code": -32010}, "sparrow.proto": m{"code": "INVALID_ARGUMENT"},
		}),
	)
	return facetDoc(1, "acme.parcels", "1.0.0", types, list(service(0, "parcels", methods, nil)), sigils, nil, nil,
		ann{"sparrow.http": m{"basePath": "/v1"}})
}

const (
	shColor = 64 + iota
	shChoice
	shID
	shRecord
	shFilter
	shRemove
	shReplace
	shDescribe
	shDescribed
	shSearch
	shMatrix
	shPickRequest
	shPick
)

const (
	sgRedColor = 64 + iota // Color.red
	sgLightBlue
	sgReady
)

// shapesFacet is the facet `acme.shapes`: the struct Record with a field of
// every type of the JSON form, and the service `items`, whose routes place
// inputs and outputs in the path, the query, a header and the body.
func shapesFacet() []any {
	req := func(tag int, name string, t any) []any { return field(tag, name, t, 0, nil) }
	opt := func(tag int, name string, t any) []any { return field(tag, name, t, ffOptional, nil) }
	types := list(
		enumDef(shColor, "Color", list(sgRedColor, sgLightBlue), nil),
		unionDef(shChoice, "Choice", list(variant(0, "text", tString, 0, nil), variant(1, "count", tUint, 0, ann{"sparrow.http": m{"name": "n"}, "sparrow.jsonrpc": m{"name": "num"}})), nil),
		aliasDef(shID, "Id", tString, nil),
		structDef(shRecord, "Record", list(
			req(0, "id", shID), req(1, "color", shColor), req(2, "choice", shChoice),
			field(3, "total_count", tUint, 0, ann{"sparrow.http": m{"name": "totalCount"}, "sparrow.jsonrpc": m{"name": "total"}}),
			opt(4, "note", tString), req(5, "tags", tList(tString)), req(6, "scores", tMap(tString, tUint)),
			req(7, "grid", tMap(tUint, tString)), req(8, "blob", tBytes), req(9, "at", tTimestamp), req(10, "uid", tUUID),
			req(11, "ratio", tFloat64), req(12, "small", tFloat32), req(13, "tag", tSymbol), req(14, "extra", tDynamic),
			req(15, "flag", tBool), req(16, "maybe", tOpt(tUint)), req(17, "delta", tInt),
		), 0, nil),
		structDef(shFilter, "Filter", list(req(0, "owner", tString), opt(1, "tags", tList(tString)), opt(2, "limit", tUint), opt(3, "since", tTimestamp)), 0, nil),
		structDef(shRemove, "RemoveRequest", list(req(0, "id", tString), opt(1, "force", tBool)), 0, nil),
		structDef(shReplace, "ReplaceRequest", list(req(0, "id", tString), req(1, "name", tString), req(2, "count", tUint)), 0, nil),
		structDef(shDescribe, "DescribeRequest", list(req(0, "id", tString)), 0, nil),
		structDef(shDescribed, "Described", list(req(0, "etag", tString), req(1, "summary", tString), req(2, "count", tUint)), 0, nil),
		structDef(shSearch, "SearchRequest", list(opt(0, "filter", shFilter), opt(1, "page", tUint)), 0, nil),
		structDef(shMatrix, "Matrix", list(req(0, "rows", tList(tList(tUint)))), 0, nil),
		structDef(shPickRequest, "PickRequest", list(req(0, "pick", shPick)), 0, nil),
		unionDef(shPick, "Pick", list(variant(0, "one", tString, 0, nil), variant(1, "many", tList(tString), 0, nil)), nil),
	)
	// Placements of params: by position; the one field `filter` as the whole
	// of params; bad ones, which count as absent (a placement that isn't one,
	// a field the input lacks, a name JSON-RPC reserves); and a name only.
	methods := list(
		method(0, "find", shFilter, tList(shRecord), nil, fIdempotent, ann{"sparrow.http": m{"method": 0, "path": "/items"},
			"sparrow.jsonrpc": m{"name": "items.find", "params": "by_position"}}),
		method(1, "remove", shRemove, tUnit, nil, 0, ann{"sparrow.http": m{"method": 4, "path": "/items/:id"}, "sparrow.jsonrpc": m{"name": "rpc.remove"}}),
		method(2, "replace", shReplace, shRecord, nil, 0, ann{"sparrow.http": m{"method": 2, "path": "/items/:id"},
			"sparrow.jsonrpc": m{"name": "items.replace", "params": "by_nothing"}}),
		method(3, "store", tBytes, tString, nil, 0, ann{"sparrow.http": m{"method": 1, "path": "/items/raw", "accepts": list("application/octet-stream"), "status": 201},
			"sparrow.jsonrpc": m{"name": "items.store"}}),
		method(4, "describe", shDescribe, shDescribed, nil, fIdempotent, ann{"sparrow.http": m{"method": 0, "path": "/items/:id/description", "out": m{"etag": "header:ETag"}},
			"sparrow.jsonrpc": m{"name": "items.describe", "params": "field:nope"}}),
		method(5, "search", shSearch, tList(shRecord), nil, fIdempotent, ann{"sparrow.jsonrpc": m{"name": "items.search", "params": "field:filter"}}),
		// Two methods that gRPC can't write: a list of lists, and a list as a variant.
		method(6, "matrix", shMatrix, tUnit, nil, 0, nil),
		method(7, "pick", shPickRequest, tUnit, nil, 0, nil),
	)
	sigils := list(sigil(sgRedColor, "Color.red", 0, nil), sigil(sgLightBlue, "Color.light_blue", 0, nil), sigil(sgReady, "ready", 2, nil))
	return facetDoc(2, "acme.shapes", "1.0.0", types, list(service(0, "items", methods, nil)), sigils, nil, nil, nil)
}

// facetVector is the vector of a facet's canonical form and hash.
func facetVector(name, desc string, f []any) O {
	if _, e := validateFacet(f); e != nil {
		panic(e)
	}
	fc := canonicalFacet(f)
	fhb := enc(facetHashInput(f))
	return o("name", name, "description", desc, "spec", "bridges.cases, bridges.annotations", "type", "facet",
		"input", tj(f), "canonical", tj(fc), "canonical_cbor", hx(enc(fc)),
		"hash_input_diag", diag(fhb), "hash_input_cbor", hx(fhb), "facet_hash", hx(facetHash(f)))
}

// formVector is a value and its JSON text: cbor is the value's encoding by
// ref in the facet, json the text the JSON form writes for the protocol, and
// reads other texts that read as the same value.
func formVector(name, desc, spec, facet string, ref any, protocol string, value any, json string, reads ...string) O {
	kvs := []any{"name", "bridges/json/" + name, "description", desc, "spec", "bridges.json." + spec, "type", "json_form",
		"facet", "bridges/" + facet + "/facet", "ref", tj(ref), "protocol", protocol, "value", tj(value), "cbor", hx(enc(value)), "json", json}
	if len(reads) > 0 {
		kvs = append(kvs, "reads", reads)
	}
	return o(kvs...)
}

// refusedVector is a JSON text that the JSON form refuses, naming the path
// of the value that has the wrong form.
func refusedVector(name, desc, facet string, ref any, json, path string) O {
	return o("name", "bridges/json/refused/"+name, "description", desc, "spec", "bridges.json.json_reading", "type", "json_refused",
		"facet", "bridges/"+facet+"/facet", "ref", tj(ref), "protocol", "http", "json", json, "path", path)
}

func jsonFormVectors() []any {
	uuid := cbor.Tag{Number: 37, Content: []byte{0x12, 0x3e, 0x45, 0x67, 0xe8, 0x9b, 0x12, 0xd3, 0xa4, 0x56, 0x42, 0x66, 0x14, 0x17, 0x40, 0x00}}
	at := cbor.Tag{Number: 1, Content: int64(1764576000)}
	record := list("p1", sgRedColor, list(1, 7), 3, nil, list("a", "b"), m{"x": 1}, map[any]any{uint64(1): "one"},
		[]byte{0, 1, 2, 0xff}, at, uuid, 1.5, float32(0.25), sgReady, list(tUint, 5), true, nil, -4)
	const recordJSON = `{"id": "p1", "color": "red", "choice": {"n": 7}, "totalCount": 3, "tags": ["a", "b"], "scores": {"x": 1}, "grid": [[1, "one"]], ` +
		`"blob": "AAEC/w==", "at": "2025-12-01T08:00:00Z", "uid": "123e4567-e89b-12d3-a456-426614174000", "ratio": 1.5, "small": 0.25, ` +
		`"tag": "ready", "extra": {"type": 3, "value": 5}, "flag": true, "maybe": null, "delta": -4}`
	// The record again with its list and its maps empty: the JSON leaves them out.
	const collections = `"tags": ["a", "b"], "scores": {"x": 1}, "grid": [[1, "one"]]`
	emptied := append(list(), record...)
	emptied[5], emptied[6], emptied[7] = list(), m{}, map[any]any{}
	f := func(name, desc, spec string, ref any, v any, json string, reads ...string) O {
		return formVector(name, desc, spec, "shapes", ref, "http", v, json, reads...)
	}
	return list(
		f("unit", "unit is null.", "json_form", tUnit, nil, `null`),
		f("bool", "A bool is a boolean.", "json_form", tBool, true, `true`),
		f("string", "A string is a string, with the escapes JSON needs.", "json_form", tString, "héllo \"quoted\"\n", `"héllo \"quoted\"\n"`),
		f("int", "An int is a number, whatever its size, and is also read from a string of decimal digits.", "json_form", tInt, int64(-9223372036854775808),
			`-9223372036854775808`, `"-9223372036854775808"`),
		f("uint", "A uint is a number, whatever its size, and is also read from a string of decimal digits.", "json_form", tUint, uint64(18446744073709551615),
			`18446744073709551615`, `"18446744073709551615"`),
		f("float64", "A float64 is a number, also read from a string of a decimal number.", "json_form", tFloat64, 1.5, `1.5`, `"1.5"`),
		f("float64-nan", "NaN is written as the string \"NaN\".", "json_form", tFloat64, math.NaN(), `"NaN"`),
		f("float64-infinity", "Infinity is written as the string \"Infinity\", and -Infinity as \"-Infinity\".", "json_form", tFloat64, math.Inf(1), `"Infinity"`),
		f("float32", "A float32 is a number.", "json_form", tFloat32, float32(0.25), `0.25`, `"0.25"`),
		f("bytes", "bytes are base64 with padding, and also read from base64url, padded or not.", "json_form", tBytes, []byte{0, 1, 2, 0xff},
			`"AAEC/w=="`, `"AAEC_w=="`, `"AAEC_w"`),
		f("timestamp", "A timestamp is an RFC 3339 time in UTC with Z, and is also read from any RFC 3339 time or a number of seconds.", "json_form", tTimestamp, at,
			`"2025-12-01T08:00:00Z"`, `"2025-12-01T09:00:00+01:00"`, `1764576000`),
		f("timestamp-fraction", "Fractional seconds are written as far as they aren't zero.", "json_form", tTimestamp, cbor.Tag{Number: 1, Content: 1764576000.5},
			`"2025-12-01T08:00:00.5Z"`),
		f("uuid", "A uuid is its 36 characters in lower case, also read in upper case.", "json_form", tUUID, uuid,
			`"123e4567-e89b-12d3-a456-426614174000"`, `"123E4567-E89B-12D3-A456-426614174000"`),
		f("symbol-sigil", "A symbol that is a sigil is written as the sigil's name, and read from it.", "json_form", tSymbol, sgReady, `"ready"`),
		f("symbol-text", "A symbol that is text is written as that text.", "json_form", tSymbol, "other", `"other"`),
		f("dynamic", "A dynamic value is an object with the type's ID and the value's form by that type.", "json_form", tDynamic, list(tUint, 5), `{"type": 3, "value": 5}`),
		f("enum", "An enum value is its name, and is also read from its whole sigil name.", "json_form", shColor, sgLightBlue, `"light_blue"`, `"Color.light_blue"`),
		f("alias", "An alias has its target's form.", "json_form", shID, "p1", `"p1"`),
		f("list", "A list is an array.", "json_form", tList(tString), list("a", "b"), `["a", "b"]`),
		f("map-string", "A map keyed by strings is an object.", "json_form", tMap(tString, tUint), m{"x": 1, "y": 2}, `{"x": 1, "y": 2}`),
		f("map-other", "Any other map is an array of [key, value] arrays.", "json_form", tMap(tUint, tString), map[any]any{uint64(1): "one", uint64(2): "two"},
			`[[1, "one"], [2, "two"]]`),
		f("optional-null", "An absent optional value is null.", "json_form", tOpt(tUint), nil, `null`),
		f("optional-value", "A present optional value has the form of its type.", "json_form", tOpt(tUint), 7, `7`),
		formVector("union-http", "A union is an object with one member, the variant's JSON name for the protocol: `n` over HTTP.", "json_form", "shapes", shChoice, "http", list(1, 7), `{"n": 7}`),
		formVector("union-sparrow", "A union is an object with one member, the variant's Sparrow name where no protocol names it.", "json_form", "shapes", shChoice, "", list(1, 7), `{"count": 7}`),
		f("struct", "A struct is an object of its fields by JSON name, an absent optional field left out.", "json_form", shRecord, record, recordJSON),
		formVector("struct-sparrow", "Without a protocol, fields are written by their Sparrow names.", "json_form", "shapes", shRecord, "", record,
			`{"id": "p1", "color": "red", "choice": {"count": 7}, "total_count": 3, "tags": ["a", "b"], "scores": {"x": 1}, "grid": [[1, "one"]], `+
				`"blob": "AAEC/w==", "at": "2025-12-01T08:00:00Z", "uid": "123e4567-e89b-12d3-a456-426614174000", "ratio": 1.5, "small": 0.25, `+
				`"tag": "ready", "extra": {"type": 3, "value": 5}, "flag": true, "maybe": null, "delta": -4}`),
		formVector("union-jsonrpc", "Over JSON-RPC a variant is named by its sparrow.jsonrpc name: `num`, not HTTP's `n`.", "json_name", "shapes", shChoice, "jsonrpc", list(1, 7), `{"num": 7}`),
		formVector("struct-jsonrpc", "Over JSON-RPC a field is named by its sparrow.jsonrpc name: `total`, not HTTP's `totalCount`.", "json_name", "shapes", shRecord, "jsonrpc", record,
			`{"id": "p1", "color": "red", "choice": {"num": 7}, "total": 3, "tags": ["a", "b"], "scores": {"x": 1}, "grid": [[1, "one"]], `+
				`"blob": "AAEC/w==", "at": "2025-12-01T08:00:00Z", "uid": "123e4567-e89b-12d3-a456-426614174000", "ratio": 1.5, "small": 0.25, `+
				`"tag": "ready", "extra": {"type": 3, "value": 5}, "flag": true, "maybe": null, "delta": -4}`),
		formVector("struct-absent-collections", "A list or a map that is empty is written, and an absent one is read as empty.", "json_absent_collection", "shapes", shRecord, "http", emptied,
			withMember(recordJSON, collections, `"tags": [], "scores": {}, "grid": []`), withMember(recordJSON, collections+", ", "")),
		refusedVector("unknown-member", "A member the struct doesn't have is refused.", "shapes", shFilter, `{"owner": "a", "extra": 1}`, "$"),
		refusedVector("missing-field", "A required field that is absent is refused.", "shapes", shFilter, `{"tags": ["a"]}`, "$"),
		refusedVector("wrong-form", "A value of another form is refused, with the path to it.", "shapes", shRecord, withMember(recordJSON, `"totalCount": 3`, `"totalCount": "x"`), "$.totalCount"),
		refusedVector("union-two-members", "A union object with two members is refused.", "shapes", shRecord, withMember(recordJSON, `"choice": {"n": 7}`, `"choice": {"n": 7, "text": "a"}`), "$.choice"),
		refusedVector("union-no-member", "A union object with no member is refused.", "shapes", shRecord, withMember(recordJSON, `"choice": {"n": 7}`, `"choice": {}`), "$.choice"),
		refusedVector("sparrow-name-over-http", "A field is read by its JSON name for the protocol, not its Sparrow name.", "shapes", shRecord, withMember(recordJSON, `"totalCount": 3`, `"total_count": 3`), "$"),
		refusedVector("bad-uint", "A number with a fraction is not a uint.", "shapes", tUint, `1.5`, "$"),
	)
}

func withMember(json, from, to string) string {
	if i := indexOf(json, from); i >= 0 {
		return json[:i] + to + json[i+len(from):]
	}
	panic("withMember: " + from)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// route is a method's row of an http_routes vector. The default route is
// `POST /sparrow/call/<facet>/<method>`; the route of its annotation is
// under the facet's root `/sparrow/http/<facet>`.
func route(method, shape, def, own string, status int) O {
	var d, r any
	if def != "" {
		d = def
	}
	if own != "" {
		r = own
	}
	return o("method", method, "shape", shape, "default", d, "route", r, "status", status)
}

func httpRoutesVectors() []any {
	return list(
		o("name", "bridges/http/parcels/routes", "description", "Which methods of acme.parcels HTTP carries, their routes, and the status of a success. A bidi stream is not carried; a client stream only on the default route.",
			"spec", "bridges.http.host, bridges.annotations.carried_method", "type", "http_routes", "facet", "bridges/parcels/facet", "methods", list(
				route("getParcel", "unary", "POST /sparrow/call/acme.parcels/getParcel", "GET /sparrow/http/acme.parcels/v1/parcels/:id", 200),
				route("createLabel", "unary", "POST /sparrow/call/acme.parcels/createLabel", "POST /sparrow/http/acme.parcels/v1/parcels", 201),
				route("watchParcel", "server_stream", "POST /sparrow/call/acme.parcels/watchParcel", "GET /sparrow/http/acme.parcels/v1/parcels/:id/events", 200),
				route("uploadScans", "client_stream", "POST /sparrow/call/acme.parcels/uploadScans", "", 200),
				route("navigate", "bidi_stream", "", "", 0),
				route("labelImage", "unary", "POST /sparrow/call/acme.parcels/labelImage", "GET /sparrow/http/acme.parcels/v1/labels/:id/image", 200),
				route("acknowledge", "notification", "POST /sparrow/call/acme.parcels/acknowledge", "", 202),
			)),
		o("name", "bridges/http/shapes/routes", "description", "The routes of acme.shapes, which has no base path: a method with a unit output answers 204.",
			"spec", "bridges.http.host, bridges.http.host.route_status", "type", "http_routes", "facet", "bridges/shapes/facet", "methods", list(
				route("find", "unary", "POST /sparrow/call/acme.shapes/find", "GET /sparrow/http/acme.shapes/items", 200),
				route("remove", "unary", "POST /sparrow/call/acme.shapes/remove", "DELETE /sparrow/http/acme.shapes/items/:id", 204),
				route("replace", "unary", "POST /sparrow/call/acme.shapes/replace", "PUT /sparrow/http/acme.shapes/items/:id", 200),
				route("store", "unary", "POST /sparrow/call/acme.shapes/store", "POST /sparrow/http/acme.shapes/items/raw", 201),
				route("describe", "unary", "POST /sparrow/call/acme.shapes/describe", "GET /sparrow/http/acme.shapes/items/:id/description", 200),
				route("search", "unary", "POST /sparrow/call/acme.shapes/search", "", 200),
				route("matrix", "unary", "POST /sparrow/call/acme.shapes/matrix", "", 204),
				route("pick", "unary", "POST /sparrow/call/acme.shapes/pick", "", 204),
			)),
	)
}

// request is an HTTP request: the path is under the facet's root and may
// not name a query, which is given in parts.
func request(verb, path string, query m, headers m, body string) O {
	var b any
	if body != "" {
		b = body
	}
	return o("verb", verb, "path", path, "query", query, "headers", headers, "body", b)
}

func httpInputVectors() []any {
	in := func(method string, req O, input any) O { return o("method", method, "request", req, "input", input) }
	return list(
		o("name", "bridges/http/parcels/input", "description", "How a request's parts become the input of a call of acme.parcels.",
			"spec", "bridges.http.host.input_placement, bridges.http.host.whole_input", "type", "http_input", "facet", "bridges/parcels/facet", "cases", list(
				in("getParcel", request("GET", "/v1/parcels/p_1042", m{}, m{"Tenant": "acme"}, ""), m{"id": "p_1042", "tenant": "acme"}),
				in("getParcel", request("GET", "/v1/parcels/p_1042", m{}, m{}, ""), m{"id": "p_1042"}),
				in("createLabel", request("POST", "/v1/parcels", m{}, m{}, `{"address": {"street": "1 Main St", "city": "Springfield"}}`),
					m{"request": m{"address": m{"street": "1 Main St", "city": "Springfield"}}}),
				in("watchParcel", request("GET", "/v1/parcels/p_1042/events", m{}, m{}, ""), m{"id": "p_1042"}),
				in("labelImage", request("GET", "/v1/labels/l_1/image", m{}, m{}, ""), m{"id": "l_1"}),
			)),
		o("name", "bridges/http/shapes/input", "description", "Inputs placed in the path, the query, the body and as raw bytes: a query parameter is repeated for a list, the body is one object of the fields left, and a bytes input is the raw body.",
			"spec", "bridges.http.host.input_placement, bridges.http.host.text_values, bridges.http.host.raw_bodies", "type", "http_input", "facet", "bridges/shapes/facet", "cases", list(
				in("find", request("GET", "/items", m{"owner": list("ada"), "tags": list("a", "b"), "limit": list("10"), "since": list("2025-12-01T08:00:00Z")}, m{}, ""),
					m{"owner": "ada", "tags": list("a", "b"), "limit": 10, "since": "2025-12-01T08:00:00Z"}),
				in("find", request("GET", "/items", m{"owner": list("ada")}, m{}, ""), m{"owner": "ada"}),
				in("remove", request("DELETE", "/items/i_1", m{"force": list("true")}, m{}, ""), m{"id": "i_1", "force": true}),
				in("replace", request("PUT", "/items/i_1", m{}, m{}, `{"name": "lamp", "count": 3}`), m{"id": "i_1", "name": "lamp", "count": 3}),
				in("describe", request("GET", "/items/i_1/description", m{}, m{}, ""), m{"id": "i_1"}),
				in("store", o("verb", "POST", "path", "/items/raw", "query", m{}, "headers", m{"Content-Type": "application/octet-stream"}, "body_hex", "000102ff"), "AAEC/w=="),
			)),
	)
}

func httpOutputVectors() []any {
	out := func(method string, output any, status int, headers m, body any) O {
		return o("method", method, "output", output, "status", status, "headers", headers, "body", body)
	}
	return list(
		o("name", "bridges/http/parcels/output", "description", "How the output of a call of acme.parcels is answered: the output is the body, and the status is the route's, 202 for a notification and 200 otherwise.",
			"spec", "bridges.http.host.output_placement, bridges.http.host.route_status", "type", "http_output", "facet", "bridges/parcels/facet", "cases", list(
				out("getParcel", m{"id": "p_1042", "state": "in_transit", "weightGrams": 1250}, 200, m{}, m{"id": "p_1042", "state": "in_transit", "weightGrams": 1250}),
				out("createLabel", m{"id": "l_7", "service": "standard"}, 201, m{}, m{"id": "l_7", "service": "standard"}),
				out("acknowledge", nil, 202, m{}, nil),
			)),
		o("name", "bridges/http/shapes/output", "description", "A route's `out` places output fields in headers, and the fields left are one object; a unit output has no body.",
			"spec", "bridges.http.host.output_placement, bridges.http.host.route_status", "type", "http_output", "facet", "bridges/shapes/facet", "cases", list(
				out("describe", m{"etag": "v7", "summary": "A lamp", "count": 3}, 200, m{"ETag": "v7"}, m{"summary": "A lamp", "count": 3}),
				out("remove", nil, 204, m{}, nil),
				out("store", "i_9", 201, m{}, "i_9"),
			)),
	)
}

// coreStatuses is the table of sparrow.bridges.errors: the HTTP status of
// each core code.
var coreStatuses = []struct {
	code   string
	status int
}{
	{"cancelled", 499}, {"unknown", 500}, {"internal", 500}, {"data_loss", 500}, {"invalid_argument", 400}, {"out_of_range", 400},
	{"failed_precondition", 400}, {"deadline_exceeded", 504}, {"not_found", 404}, {"already_exists", 409}, {"aborted", 409},
	{"permission_denied", 403}, {"resource_exhausted", 429}, {"unimplemented", 501}, {"unavailable", 503}, {"unauthenticated", 401},
	{"protocol_error", 400}, {"schema_mismatch", 400}, {"unsupported_version", 400}, {"not_ready", 503}, {"going_away", 503},
	{"message_too_large", 413},
}

func httpErrorVectors() []any {
	core := []any{}
	for _, c := range coreStatuses {
		core = append(core, o("code", c.code, "status", c.status))
	}
	cs := func(code, details string, status int, name string) O {
		var d any
		if details != "" {
			d = details
		}
		return o("code", code, "details", d, "status", status, "name", name)
	}
	return list(
		o("name", "bridges/errors/core", "description", "The HTTP status of each core code, Connect's for gRPC's codes.",
			"spec", "bridges.errors", "type", "http_status_core", "codes", core),
		o("name", "bridges/errors/parcels", "description", "The status of an error of acme.parcels: the sparrow.error of its sigil, or, for a core code, of the struct of its details, and otherwise the table's; its name is the core code's, or the sigil's.",
			"spec", "bridges.errors.error_status, bridges.errors.status_name", "type", "http_status", "facet", "bridges/parcels/facet", "cases", list(
				cs("not_found", "ParcelNotFound", 404, "not_found"),
				cs("invalid_argument", "ParcelNotFound", 404, "invalid_argument"),
				cs("not_found", "", 404, "not_found"),
				cs("unavailable", "", 503, "unavailable"),
				cs("InvalidAddress", "", 422, "InvalidAddress"),
			)),
	)
}

// The JSON-RPC mapping (sparrow.bridges.jsonrpc).

// rpcMethod is a method's row of a jsonrpc_methods vector: the name it has
// over JSON-RPC, null where JSON-RPC doesn't carry it, and how its params
// are placed.
func rpcMethod(method, shape, name, params string) O {
	var n any
	if name != "" {
		n = name
	}
	return o("method", method, "shape", shape, "name", n, "params", params)
}

func jsonrpcMethodsVectors() []any {
	return list(
		o("name", "bridges/jsonrpc/parcels/methods", "description", "The methods of acme.parcels that JSON-RPC carries, and their names: the `sparrow.jsonrpc` name, or the method's own. Streams aren't carried.",
			"spec", "bridges.jsonrpc.host, bridges.annotations.carried_method", "type", "jsonrpc_methods", "facet", "bridges/parcels/facet", "methods", list(
				rpcMethod("getParcel", "unary", "parcels.get", "by_name"),
				rpcMethod("createLabel", "unary", "createLabel", "by_name"),
				rpcMethod("watchParcel", "server_stream", "", "by_name"),
				rpcMethod("uploadScans", "client_stream", "", "by_name"),
				rpcMethod("navigate", "bidi_stream", "", "by_name"),
				rpcMethod("labelImage", "unary", "labelImage", "by_name"),
				rpcMethod("acknowledge", "notification", "acknowledge", "by_name"),
			)),
		o("name", "bridges/jsonrpc/shapes/methods", "description", "The names and params of acme.shapes: `find` by position, `search` with its field filter as the whole of params. A bad annotation counts as absent: a placement that isn't one (`replace`), a field the input lacks (`describe`), a name of JSON-RPC's own (`remove`).",
			"spec", "bridges.jsonrpc.host.params_placement, bridges.annotations.malformed_annotations", "type", "jsonrpc_methods", "facet", "bridges/shapes/facet", "methods", list(
				rpcMethod("find", "unary", "items.find", "by_position"),
				rpcMethod("remove", "unary", "remove", "by_name"),
				rpcMethod("replace", "unary", "replace", "by_name"),
				rpcMethod("store", "unary", "items.store", "by_name"),
				rpcMethod("describe", "unary", "describe", "by_name"),
				rpcMethod("search", "unary", "items.search", "field:filter"),
				rpcMethod("matrix", "unary", "matrix", "by_name"),
				rpcMethod("pick", "unary", "pick", "by_name"),
			)),
	)
}

// rpcParams is a case of a jsonrpc_params vector: the JSON text of a
// request's params, absent for null, and the JSON of the input it makes.
func rpcParams(method string, params any, input any) O {
	return o("method", method, "params", params, "input", input)
}

func jsonrpcParamsVectors() []any {
	return list(
		o("name", "bridges/jsonrpc/parcels/params", "description", "Params by name are an object of the input's fields.",
			"spec", "bridges.jsonrpc.host.params_placement", "type", "jsonrpc_params", "facet", "bridges/parcels/facet", "cases", list(
				rpcParams("getParcel", `{"id": "p_1042", "tenant": "acme"}`, m{"id": "p_1042", "tenant": "acme"}),
				rpcParams("acknowledge", `{"id": "p_1042"}`, m{"id": "p_1042"}),
			)),
		o("name", "bridges/jsonrpc/shapes/params", "description", "Params by position are an array of the fields in tag order, trailing optional ones left out; `field:filter` makes params the value of that one field; an input that isn't a struct is the params itself or the one item of an array.",
			"spec", "bridges.jsonrpc.host.params_placement", "type", "jsonrpc_params", "facet", "bridges/shapes/facet", "cases", list(
				rpcParams("find", `["ada", ["a", "b"], 10]`, m{"owner": "ada", "tags": list("a", "b"), "limit": 10}),
				rpcParams("find", `["ada"]`, m{"owner": "ada"}),
				rpcParams("search", `{"owner": "ada"}`, m{"filter": m{"owner": "ada"}}),
				rpcParams("search", nil, m{}),
				rpcParams("store", `"AAEC/w=="`, "AAEC/w=="),
				rpcParams("store", `["AAEC/w=="]`, "AAEC/w=="),
				rpcParams("describe", `{"id": "i_1"}`, m{"id": "i_1"}),
			)),
		o("name", "bridges/jsonrpc/params-refused", "description", "Params of another structure than the placement reads are refused as invalid params.",
			"spec", "bridges.jsonrpc.host.jsonrpc_not_carried", "type", "jsonrpc_params_refused", "facet", "bridges/shapes/facet", "cases", list(
				o("method", "find", "params", `{"owner": "ada"}`),
				o("method", "find", "params", `["ada", [], 1, "2025-12-01T08:00:00Z", "extra"]`),
				o("method", "describe", "params", `["i_1"]`),
				o("method", "describe", "params", `"i_1"`),
			)),
	)
}

// derivedRPC is the code a status derives, written out apart from the
// implementation (sparrow.language.apis.jsonrpc.error_objects).
func derivedRPC(status int) int {
	switch {
	case status >= 400 && status <= 499:
		return -32000 - (status - 400)
	case status == 501:
		return -32601
	}
	return -32603
}

func jsonrpcErrorVectors() []any {
	core := []any{}
	for _, c := range coreStatuses {
		code := derivedRPC(c.status)
		if c.code == "unimplemented" {
			code = -32601
		}
		core = append(core, o("code", c.code, "rpc_code", code))
	}
	ec := func(code, details, message string, detailsJSON, data any, rpc int) O {
		var d any
		if details != "" {
			d = details
		}
		return o("code", code, "details", d, "message", message, "details_json", detailsJSON, "error", m{"code": rpc, "message": message, "data": data})
	}
	return list(
		o("name", "bridges/jsonrpc/errors/core", "description", "The JSON-RPC code of each core code: its HTTP status derives it, -32000 less the part over 400 for a 4xx, -32601 for 501 and -32603 for any other; unimplemented is -32601.",
			"spec", "bridges.errors.hosted_jsonrpc_code", "type", "jsonrpc_code_core", "codes", core),
		o("name", "bridges/jsonrpc/errors/parcels", "description", "The error object of an error of acme.parcels: the code of its sigil's sparrow.jsonrpc, or of its details' struct, or else the derived one; as data the error's id, or else its status name, and its details' value.",
			"spec", "bridges.errors.hosted_jsonrpc_code, bridges.jsonrpc.host.jsonrpc_error_objects", "type", "jsonrpc_error", "facet", "bridges/parcels/facet", "cases", list(
				ec("not_found", "ParcelNotFound", "No parcel has the id p_0000.", `{"id": "p_0000"}`,
					m{"id": "parcels.ParcelNotFound", "details": m{"id": "p_0000"}}, -32004),
				ec("not_found", "", "Gone.", nil, m{"id": "not_found"}, -32004),
				ec("invalid_argument", "ParcelNotFound", "Odd.", `{"id": "p_0000"}`, m{"id": "parcels.ParcelNotFound", "details": m{"id": "p_0000"}}, -32004),
				ec("InvalidAddress", "", "That address can't be delivered to.", nil, m{"id": "InvalidAddress"}, -32010),
				ec("cancelled", "", "Cancelled.", nil, m{"id": "cancelled"}, -32099),
				ec("unavailable", "", "Try later.", nil, m{"id": "unavailable"}, -32603),
				ec("unimplemented", "", "Not here.", nil, m{"id": "unimplemented"}, -32601),
			)),
	)
}

func bridgesVectors() O {
	vs := list(
		facetVector("bridges/parcels/facet", "The facet acme.parcels of sparrow.bridges.cases with the annotations its Heron bindings write: the base path /v1; getParcel at GET /parcels/:id with tenant in the header Tenant, named parcels.get over JSON-RPC and no_side_effects over gRPC; ParcelNotFound with the status 404; InvalidAddress, a sigil, with the status 422, the JSON-RPC code -32010 and the gRPC code INVALID_ARGUMENT.", parcelsFacet()),
		facetVector("bridges/shapes/facet", "The facet acme.shapes: a struct with a field of every type of the JSON form, and routes that place the input in the path, the query, a header and the body.", shapesFacet()),
	)
	for _, g := range [][]any{jsonFormVectors(), httpRoutesVectors(), httpInputVectors(), httpOutputVectors(), httpErrorVectors(), jsonrpcMethodsVectors(), jsonrpcParamsVectors(), jsonrpcErrorVectors(), protoVectors(), grpcErrorVectors()} {
		vs = append(vs, g...)
	}
	return o("area", "bridges", "vectors", vs)
}
