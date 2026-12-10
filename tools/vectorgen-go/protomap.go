package main

// The protobuf mapping (sparrow.bridges.grpc) and the errors gRPC answers
// (sparrow.bridges.errors), written out from the spec apart from the
// implementation: the facet `acme.depot`, whose `sparrow.proto` annotations
// every kind of the mapping uses, and the messages and services the three
// example facets make.

const (
	dpLevel = 64 + iota
	dpStock
	dpPlacement
	dpHoldInput
	dpSummary
	dpGrid
	dpSparse
)

const (
	dgLow  = 64 + iota // Level.low
	dgHigh             // Level.high
	dgOutOfStock
	dgBackordered
	dgOverloaded
	dgBroken
	dgDelayed
)

// depotFacet is the facet `acme.depot`: numbers, scalar types and reserved
// numbers the annotations choose, a method named and wrapped by its
// annotation, two services named in two ways, and methods gRPC can't carry.
func depotFacet() []any {
	req := func(tag int, name string, t any) []any { return field(tag, name, t, 0, nil) }
	sp := func(a m) ann { return ann{"sparrow.proto": a} }
	errs := func(status int) ann { return ann{"sparrow.error": m{"status": status}} }
	types := list(
		enumDef(dpLevel, "Level", list(dgLow, dgHigh), sp(m{"reserved": list(3, 4)})),
		structDef(dpStock, "Stock", list(
			field(0, "sku", tString, 0, sp(m{"number": 10})),
			field(1, "qty", tInt, 0, sp(m{"type": "sint64"})),
			field(2, "code", tUint, 0, sp(m{"type": "fixed32"})),
			req(3, "level", dpLevel),
			req(4, "labels", tMap(tString, tString)),
			req(5, "counts", tMap(tBool, tUint)),
			field(6, "seen", tTimestamp, ffOptional, nil),
		), 0, sp(m{"reserved": list(20)})),
		unionDef(dpPlacement, "Placement", list(variant(0, "bin", tString, 0, nil), variant(1, "row", tUint, 0, sp(m{"number": 7}))), nil),
		structDef(dpHoldInput, "HoldInput", list(req(0, "sku", tString), req(1, "count", tUint)), 0, nil),
		structDef(dpSummary, "SummaryResponse", list(req(0, "total", tUint)), 0, nil),
		structDef(dpGrid, "Grid", list(req(0, "cells", tList(tList(tString)))), 0, nil),
		structDef(dpSparse, "Sparse", list(req(0, "slots", tList(tOpt(tUint)))), 0, nil),
	)
	warehouse := list(
		method(0, "receive", dpStock, dpStock, list(dgOutOfStock, dgBackordered, dgOverloaded, dgBroken), 0, nil),
		method(1, "holdItem", dpHoldInput, dpLevel, list(dgBackordered, dgDelayed), 0,
			sp(m{"name": "Hold", "request": "item", "timeoutMs": 2500, "idempotency": 1})),
		method(2, "place", dpPlacement, tUnit, nil, 0, nil),
		method(3, "count", tUnit, tUint, nil, fIdempotent, sp(m{"idempotency": 0})),
		method(4, "levels", tUnit, tStream(dpLevel), nil, fOutputEnd, nil),
		method(5, "grid", dpGrid, tUnit, nil, 0, nil),
		method(6, "sparse", dpSparse, tUnit, nil, 0, nil),
	)
	sigils := list(
		sigil(dgLow, "Level.low", 0, sp(m{"number": 5})), sigil(dgHigh, "Level.high", 0, nil),
		sigil(dgOutOfStock, "OutOfStock", 1, errs(409)), sigil(dgBackordered, "Backordered", 1, errs(422)),
		sigil(dgOverloaded, "Overloaded", 1, errs(503)), sigil(dgBroken, "Broken", 1, nil), sigil(dgDelayed, "Delayed", 1, errs(422)),
	)
	return facetDoc(3, "acme.depot", "1.4.0", types, list(
		service(0, "warehouse", warehouse, sp(m{"name": "Depot"})),
		service(1, "report_service", list(method(7, "summary", tUnit, dpSummary, nil, 0, nil)), nil),
	), sigils, nil, nil, nil)
}

// pkgCase is a case of a proto_package vector.
func pkgCase(listed, version, pkg string) O {
	return o("listed", listed, "version", version, "package", pkg)
}

// pmethod is a method's row of a proto_methods vector: its path, where gRPC
// carries it, and the messages. extra are the keys `connect_get` and
// `metadata`.
func pmethod(method, path, req, resp string, extra ...any) O {
	var p, rq, rp any
	if path != "" {
		p, rq, rp = path, req, resp
	}
	return append(o("method", method, "path", p, "request", rq, "response", rp), o(extra...)...)
}

// pfield is a field of a message: its name, number and type, as `string`,
// `repeated string`, `optional uint64`, `map<string, uint64>` or the full
// name of a message or an enum; oneof names the oneof it is a variant of.
func pfield(name string, num int, typ string, oneof ...string) O {
	if len(oneof) > 0 {
		return o("name", name, "number", num, "type", typ, "oneof", oneof[0])
	}
	return o("name", name, "number", num, "type", typ)
}

func pmessage(name string, reserved []any, fields ...any) O {
	if len(reserved) > 0 {
		return o("name", name, "fields", list(fields...), "reserved", reserved)
	}
	return o("name", name, "fields", list(fields...))
}

func penum(name string, reserved []any, values ...any) O {
	return o("name", name, "values", list(values...), "reserved", list(reserved...))
}

func pvalue(name string, num int) O { return o("name", name, "number", num) }

func protoVectors() []any {
	const (
		pc = "acme.parcels.v1."
		sh = "acme.shapes.v1."
		dp = "acme.depot.v1."
	)
	const (
		ts    = "google.protobuf.Timestamp"
		empty = "google.protobuf.Empty"
	)
	return list(
		o("name", "bridges/grpc/package", "description", "The package of a facet that names none: its name as the hub lists it, with `/` written `.`, `-` written `_` and `_` put before a segment that starts with a digit, then `.v` and the major version.",
			"spec", "bridges.grpc.derived_package", "type", "proto_package", "cases", list(
				pkgCase("acme.parcels", "1.0.0", "acme.parcels.v1"),
				pkgCase("acme.parcels", "0.4.2", "acme.parcels.v0"),
				pkgCase("acme.parcels", "12.0.1", "acme.parcels.v12"),
				pkgCase("edge-1/acme.parcels", "1.0.0", "edge_1.acme.parcels.v1"),
				pkgCase("7-lakes/acme.3d", "2.1.0", "_7_lakes.acme._3d.v2"),
			)),
		o("name", "bridges/grpc/parcels/methods", "description", "The gRPC methods of acme.parcels: each service is its name and `Service`, each method its name in upper camel case; a notification is not carried; getParcel is served by GET over Connect and takes `tenant` from metadata, so its request has no such field; a method whose input is a struct has its fields as the request, and the output is the one field of the response, named after its type.",
			"spec", "bridges.grpc.messages.package_and_service, bridges.grpc.messages.request_message, bridges.grpc.messages.response_message, bridges.grpc.host.connect_get, bridges.annotations.carried_method",
			"type", "proto_methods", "facet", "bridges/parcels/facet", "package", "acme.parcels.v1", "methods", list(
				pmethod("getParcel", "/"+pc+"ParcelsService/GetParcel", pc+"GetParcelRequest", pc+"GetParcelResponse", "connect_get", true, "metadata", m{"tenant": "tenant"}),
				pmethod("createLabel", "/"+pc+"ParcelsService/CreateLabel", pc+"CreateLabelRequest", pc+"CreateLabelResponse", "connect_get", false, "metadata", m{}),
				pmethod("watchParcel", "/"+pc+"ParcelsService/WatchParcel", pc+"WatchParcelRequest", pc+"WatchParcelResponse", "connect_get", false, "metadata", m{}),
				pmethod("uploadScans", "/"+pc+"ParcelsService/UploadScans", pc+"UploadScansRequest", pc+"UploadScansResponse", "connect_get", false, "metadata", m{}),
				pmethod("navigate", "/"+pc+"ParcelsService/Navigate", pc+"NavigateRequest", pc+"NavigateResponse", "connect_get", false, "metadata", m{}),
				pmethod("labelImage", "/"+pc+"ParcelsService/LabelImage", pc+"LabelImageRequest", pc+"LabelImageResponse", "connect_get", false, "metadata", m{}),
				pmethod("acknowledge", "", "", ""),
			)),
		o("name", "bridges/grpc/parcels/messages", "description", "The messages and enums of acme.parcels: a struct is a message of its name with fields numbered by tag plus one, an enum has `STATE_UNSPECIFIED` = 0 and values numbered from 1, a timestamp is `google.protobuf.Timestamp`, and a stream's item is the message's one field. The struct of an error's details is a message too.",
			"spec", "bridges.grpc.messages.type_messages, bridges.grpc.messages.scalars, bridges.grpc.messages.response_message",
			"type", "proto_messages", "facet", "bridges/parcels/facet", "messages", list(
				pmessage(pc+"GetParcelRequest", nil, pfield("id", 1, "string")),
				pmessage(pc+"GetParcelResponse", nil, pfield("parcel", 1, pc+"Parcel")),
				pmessage(pc+"CreateLabelRequest", nil, pfield("request", 1, pc+"LabelRequest")),
				pmessage(pc+"CreateLabelResponse", nil, pfield("label", 1, pc+"Label")),
				pmessage(pc+"WatchParcelRequest", nil, pfield("id", 1, "string")),
				pmessage(pc+"WatchParcelResponse", nil, pfield("parcel_event", 1, pc+"ParcelEvent")),
				pmessage(pc+"UploadScansRequest", nil, pfield("code", 1, "string")),
				pmessage(pc+"UploadScansResponse", nil, pfield("upload_result", 1, pc+"UploadResult")),
				pmessage(pc+"NavigateRequest", nil, pfield("lat", 1, "int64"), pfield("lon", 2, "int64")),
				pmessage(pc+"NavigateResponse", nil, pfield("waypoint", 1, pc+"Waypoint")),
				pmessage(pc+"LabelImageRequest", nil, pfield("id", 1, "string")),
				pmessage(pc+"LabelImageResponse", nil, pfield("value", 1, "bytes")),
				pmessage(pc+"Address", nil, pfield("street", 1, "string"), pfield("city", 2, "string")),
				pmessage(pc+"Parcel", nil, pfield("id", 1, "string"), pfield("state", 2, pc+"State"), pfield("weight_grams", 3, "uint64"), pfield("address", 4, pc+"Address")),
				pmessage(pc+"ParcelNotFound", nil, pfield("id", 1, "string")),
				pmessage(pc+"LabelRequest", nil, pfield("address", 1, pc+"Address")),
				pmessage(pc+"Label", nil, pfield("id", 1, "string"), pfield("service", 2, "string")),
				pmessage(pc+"ParcelEvent", nil, pfield("at", 1, ts), pfield("what", 2, "string")),
				pmessage(pc+"UploadResult", nil, pfield("accepted", 1, "uint64")),
				pmessage(pc+"Waypoint", nil, pfield("lat", 1, "int64"), pfield("lon", 2, "int64")),
			), "enums", list(
				penum(pc+"State", nil, pvalue("STATE_UNSPECIFIED", 0), pvalue("STATE_IN_TRANSIT", 1), pvalue("STATE_DELIVERED", 2)),
			)),
		o("name", "bridges/grpc/shapes/methods", "description", "The gRPC methods of acme.shapes: a unit output is `google.protobuf.Empty`; an input that isn't a struct is the one field `value` of the request. `matrix` reaches a list of lists and `pick` a union with a list as a variant, so gRPC doesn't carry them.",
			"spec", "bridges.grpc.messages.request_message, bridges.grpc.messages.response_message, bridges.grpc.messages.unmappable", "type", "proto_methods",
			"facet", "bridges/shapes/facet", "package", "acme.shapes.v1", "methods", list(
				pmethod("find", "/"+sh+"ItemsService/Find", sh+"FindRequest", sh+"FindResponse", "connect_get", false, "metadata", m{}),
				pmethod("remove", "/"+sh+"ItemsService/Remove", sh+"RemoveRequest", empty, "connect_get", false, "metadata", m{}),
				pmethod("replace", "/"+sh+"ItemsService/Replace", sh+"ReplaceRequest", sh+"ReplaceResponse", "connect_get", false, "metadata", m{}),
				pmethod("store", "/"+sh+"ItemsService/Store", sh+"StoreRequest", sh+"StoreResponse", "connect_get", false, "metadata", m{}),
				pmethod("describe", "/"+sh+"ItemsService/Describe", sh+"DescribeRequest", sh+"DescribeResponse", "connect_get", false, "metadata", m{}),
				pmethod("search", "/"+sh+"ItemsService/Search", sh+"SearchRequest", sh+"SearchResponse", "connect_get", false, "metadata", m{}),
				pmethod("matrix", "", "", ""),
				pmethod("pick", "", "", ""),
			)),
		o("name", "bridges/grpc/shapes/messages", "description", "The messages of acme.shapes: a field of every type. An optional field has presence, a list is repeated, a map has its key and value types, an alias is its target, a `dynamic` is an Any, a uuid and a symbol are strings, a union is a message with one oneof named after it, and a message's map is not a message of its own.",
			"spec", "bridges.grpc.messages.type_messages, bridges.grpc.messages.scalars", "type", "proto_messages", "facet", "bridges/shapes/facet", "messages", list(
				pmessage(sh+"FindRequest", nil, pfield("owner", 1, "string"), pfield("tags", 2, "repeated string"), pfield("limit", 3, "optional uint64"), pfield("since", 4, ts)),
				pmessage(sh+"FindResponse", nil, pfield("items", 1, "repeated "+sh+"Record")),
				pmessage(sh+"RemoveRequest", nil, pfield("id", 1, "string"), pfield("force", 2, "optional bool")),
				pmessage(sh+"ReplaceRequest", nil, pfield("id", 1, "string"), pfield("name", 2, "string"), pfield("count", 3, "uint64")),
				pmessage(sh+"ReplaceResponse", nil, pfield("record", 1, sh+"Record")),
				pmessage(sh+"StoreRequest", nil, pfield("value", 1, "bytes")),
				pmessage(sh+"StoreResponse", nil, pfield("value", 1, "string")),
				pmessage(sh+"DescribeRequest", nil, pfield("id", 1, "string")),
				pmessage(sh+"DescribeResponse", nil, pfield("described", 1, sh+"Described")),
				pmessage(sh+"SearchRequest", nil, pfield("filter", 1, sh+"Filter"), pfield("page", 2, "optional uint64")),
				pmessage(sh+"SearchResponse", nil, pfield("items", 1, "repeated "+sh+"Record")),
				pmessage(sh+"Choice", nil, pfield("text", 1, "string", "choice"), pfield("count", 2, "uint64", "choice")),
				pmessage(sh+"Record", nil,
					pfield("id", 1, "string"), pfield("color", 2, sh+"Color"), pfield("choice", 3, sh+"Choice"), pfield("total_count", 4, "uint64"),
					pfield("note", 5, "optional string"), pfield("tags", 6, "repeated string"), pfield("scores", 7, "map<string, uint64>"),
					pfield("grid", 8, "map<uint64, string>"), pfield("blob", 9, "bytes"), pfield("at", 10, ts), pfield("uid", 11, "string"),
					pfield("ratio", 12, "double"), pfield("small", 13, "float"), pfield("tag", 14, "string"), pfield("extra", 15, "google.protobuf.Any"),
					pfield("flag", 16, "bool"), pfield("maybe", 17, "optional uint64"), pfield("delta", 18, "int64")),
				pmessage(sh+"Filter", nil, pfield("owner", 1, "string"), pfield("tags", 2, "repeated string"), pfield("limit", 3, "optional uint64"), pfield("since", 4, ts)),
				pmessage(sh+"Described", nil, pfield("etag", 1, "string"), pfield("summary", 2, "string"), pfield("count", 3, "uint64")),
			), "enums", list(
				penum(sh+"Color", nil, pvalue("COLOR_UNSPECIFIED", 0), pvalue("COLOR_RED", 1), pvalue("COLOR_LIGHT_BLUE", 2)),
			)),
		facetVector("bridges/depot/facet", "The facet acme.depot: the `sparrow.proto` annotations a protobuf mapping reads. A level's enum value numbered 5 and its numbers 3 and 4 reserved; a struct with the field numbers 10, the scalars sint64 and fixed32 and the number 20 reserved; a union variant numbered 7; a service named Depot, a method named Hold whose request holds the whole input as `item`, with a deadline and idempotent; a method with no side effects; a service named report_service; two methods that reach a list of lists and an optional that isn't a field's whole type; and errors with statuses.", depotFacet()),
		o("name", "bridges/grpc/depot/methods", "description", "The annotations name a service (`Depot`, where `report_service` already ends in `Service`), a method (`Hold`, with its request's one field `item`) and give a deadline and an idempotency; a method with no side effects is served by GET; a response whose name a type of the facet has takes the service's name first; a list of lists and a list of optionals can't be written, so those methods aren't carried.",
			"spec", "bridges.grpc.messages.package_and_service, bridges.grpc.messages.request_message, bridges.grpc.messages.response_message, bridges.grpc.messages.unmappable, bridges.grpc.host.connect_get, bridges.grpc.host.grpc_calls",
			"type", "proto_methods", "facet", "bridges/depot/facet", "package", "acme.depot.v1", "methods", list(
				pmethod("receive", "/"+dp+"Depot/Receive", dp+"ReceiveRequest", dp+"ReceiveResponse", "connect_get", false, "metadata", m{}),
				pmethod("holdItem", "/"+dp+"Depot/Hold", dp+"HoldRequest", dp+"HoldResponse", "connect_get", false, "metadata", m{}, "timeout_ms", 2500),
				pmethod("place", "/"+dp+"Depot/Place", dp+"PlaceRequest", empty, "connect_get", false, "metadata", m{}),
				pmethod("count", "/"+dp+"Depot/Count", empty, dp+"CountResponse", "connect_get", true, "metadata", m{}),
				pmethod("levels", "/"+dp+"Depot/Levels", empty, dp+"LevelsResponse", "connect_get", false, "metadata", m{}),
				pmethod("grid", "", "", ""),
				pmethod("sparse", "", "", ""),
				pmethod("summary", "/"+dp+"ReportService/Summary", empty, dp+"ReportServiceSummaryResponse", "connect_get", false, "metadata", m{}),
			)),
		o("name", "bridges/grpc/depot/messages", "description", "Numbers by annotation, else by tag plus one; a field's `type` names the integer scalar it is written as; a struct's and an enum's `reserved` numbers are reserved; an enum value is numbered by annotation, else by its place from 1; a request that holds the whole input names its one field by the annotation (`item`) or is `value` for an input that isn't a struct.",
			"spec", "bridges.grpc.messages.type_messages, bridges.grpc.messages.scalars, bridges.grpc.messages.request_message, bridges.grpc.messages.response_message",
			"type", "proto_messages", "facet", "bridges/depot/facet", "messages", list(
				pmessage(dp+"ReceiveRequest", nil, pfield("sku", 10, "string"), pfield("qty", 2, "sint64"), pfield("code", 3, "fixed32"), pfield("level", 4, dp+"Level"),
					pfield("labels", 5, "map<string, string>"), pfield("counts", 6, "map<bool, uint64>"), pfield("seen", 7, ts)),
				pmessage(dp+"ReceiveResponse", nil, pfield("stock", 1, dp+"Stock")),
				pmessage(dp+"HoldRequest", nil, pfield("item", 1, dp+"HoldInput")),
				pmessage(dp+"HoldResponse", nil, pfield("level", 1, dp+"Level")),
				pmessage(dp+"PlaceRequest", nil, pfield("value", 1, dp+"Placement")),
				pmessage(dp+"CountResponse", nil, pfield("value", 1, "uint64")),
				pmessage(dp+"LevelsResponse", nil, pfield("level", 1, dp+"Level")),
				pmessage(dp+"ReportServiceSummaryResponse", nil, pfield("summary_response", 1, dp+"SummaryResponse")),
				pmessage(dp+"Stock", list(20), pfield("sku", 10, "string"), pfield("qty", 2, "sint64"), pfield("code", 3, "fixed32"), pfield("level", 4, dp+"Level"),
					pfield("labels", 5, "map<string, string>"), pfield("counts", 6, "map<bool, uint64>"), pfield("seen", 7, ts)),
				pmessage(dp+"Placement", nil, pfield("bin", 1, "string", "placement"), pfield("row", 7, "uint64", "placement")),
				pmessage(dp+"HoldInput", nil, pfield("sku", 1, "string"), pfield("count", 2, "uint64")),
				pmessage(dp+"SummaryResponse", nil, pfield("total", 1, "uint64")),
			), "enums", list(
				penum(dp+"Level", list(3, 4), pvalue("LEVEL_UNSPECIFIED", 0), pvalue("LEVEL_LOW", 5), pvalue("LEVEL_HIGH", 2)),
			)),
	)
}

// The gRPC code of each core code (sparrow.bridges.errors).
var coreGRPC = []struct{ code, grpc string }{
	{"cancelled", "CANCELLED"}, {"unknown", "UNKNOWN"}, {"internal", "INTERNAL"}, {"data_loss", "DATA_LOSS"},
	{"invalid_argument", "INVALID_ARGUMENT"}, {"out_of_range", "OUT_OF_RANGE"}, {"failed_precondition", "FAILED_PRECONDITION"},
	{"deadline_exceeded", "DEADLINE_EXCEEDED"}, {"not_found", "NOT_FOUND"}, {"already_exists", "ALREADY_EXISTS"}, {"aborted", "ABORTED"},
	{"permission_denied", "PERMISSION_DENIED"}, {"resource_exhausted", "RESOURCE_EXHAUSTED"}, {"unimplemented", "UNIMPLEMENTED"},
	{"unavailable", "UNAVAILABLE"}, {"unauthenticated", "UNAUTHENTICATED"}, {"protocol_error", "INTERNAL"},
	{"schema_mismatch", "FAILED_PRECONDITION"}, {"unsupported_version", "UNIMPLEMENTED"}, {"not_ready", "UNAVAILABLE"},
	{"going_away", "UNAVAILABLE"}, {"message_too_large", "RESOURCE_EXHAUSTED"},
}

// grpcNumber is the number of a gRPC code, by its name.
var grpcNumber = map[string]int{
	"CANCELLED": 1, "UNKNOWN": 2, "INVALID_ARGUMENT": 3, "DEADLINE_EXCEEDED": 4, "NOT_FOUND": 5, "ALREADY_EXISTS": 6, "PERMISSION_DENIED": 7,
	"RESOURCE_EXHAUSTED": 8, "FAILED_PRECONDITION": 9, "ABORTED": 10, "OUT_OF_RANGE": 11, "UNIMPLEMENTED": 12, "INTERNAL": 13,
	"UNAVAILABLE": 14, "DATA_LOSS": 15, "UNAUTHENTICATED": 16,
}

func grpcErrorVectors() []any {
	core := []any{}
	for _, c := range coreGRPC {
		core = append(core, o("code", c.code, "grpc_code", c.grpc, "number", grpcNumber[c.grpc]))
	}
	ec := func(code, details, grpc, reason string) O {
		var d any
		if details != "" {
			d = details
		}
		return o("code", code, "details", d, "grpc_code", grpc, "reason", reason)
	}
	// ff is a case of a from_failure vector: a failure of a method as a
	// protocol answers it, with the status it names and the number of its
	// own code, and the code and details type it is read as.
	ff := func(method, via, name string, num int, code, details string) O {
		var d any
		if details != "" {
			d = details
		}
		return o("method", method, "via", via, "name", name, "number", num, "code", code, "details", d)
	}
	return list(
		o("name", "bridges/grpc/errors/core", "description", "The gRPC code of each core code, and its number.",
			"spec", "bridges.errors.hosted_grpc_code", "type", "grpc_code_core", "codes", core),
		o("name", "bridges/grpc/errors/parcels", "description", "The gRPC code and the reason of an error of acme.parcels: the `code` of the sparrow.proto of its sigil or details' struct, or else the core code's, and for a sigil the code its status derives; the reason is the status name, the core code's or the sigil's.",
			"spec", "bridges.errors.hosted_grpc_code, bridges.grpc.host.grpc_status, bridges.errors.status_name", "type", "grpc_error", "facet", "bridges/parcels/facet", "cases", list(
				ec("not_found", "ParcelNotFound", "NOT_FOUND", "not_found"),
				ec("invalid_argument", "ParcelNotFound", "INVALID_ARGUMENT", "invalid_argument"),
				ec("InvalidAddress", "", "INVALID_ARGUMENT", "InvalidAddress"),
				ec("unavailable", "", "UNAVAILABLE", "unavailable"),
				ec("message_too_large", "", "RESOURCE_EXHAUSTED", "message_too_large"),
			)),
		o("name", "bridges/grpc/errors/depot", "description", "A sigil without a `sparrow.proto` code has the code its error status derives: 409 `ALREADY_EXISTS`, another 4xx `FAILED_PRECONDITION`, 503 `UNAVAILABLE`, and a sigil without a status, 500, `INTERNAL`.",
			"spec", "bridges.errors.hosted_grpc_code, bridges.errors.error_status", "type", "grpc_error", "facet", "bridges/depot/facet", "cases", list(
				ec("OutOfStock", "", "ALREADY_EXISTS", "OutOfStock"),
				ec("Backordered", "", "FAILED_PRECONDITION", "Backordered"),
				ec("Overloaded", "", "UNAVAILABLE", "Overloaded"),
				ec("Broken", "", "INTERNAL", "Broken"),
			)),
		o("name", "bridges/grpc/errors/inverse-parcels", "description", "A client bridge reads a failure of acme.parcels: the status it names, by a status name or an error's id, else the one error the method lists whose status or protocol code is the failure's, else the core code its status derives.",
			"spec", "bridges.errors.inverse.named_status, bridges.errors.inverse.status_from_code", "type", "from_failure", "facet", "bridges/parcels/facet", "cases", list(
				ff("getParcel", "http", "not_found", 404, "not_found", "ParcelNotFound"),
				ff("getParcel", "http", "parcels.ParcelNotFound", 404, "not_found", "ParcelNotFound"),
				ff("getParcel", "grpc", "InvalidAddress", 3, "InvalidAddress", ""),
				ff("createLabel", "http", "", 422, "InvalidAddress", ""),
				ff("createLabel", "jsonrpc", "", -32010, "InvalidAddress", ""),
				ff("createLabel", "grpc", "", 3, "InvalidAddress", ""),
				ff("createLabel", "http", "", 404, "not_found", "ParcelNotFound"),
				ff("getParcel", "http", "", 422, "failed_precondition", ""),
				ff("getParcel", "jsonrpc", "", -32004, "not_found", "ParcelNotFound"),
				ff("getParcel", "jsonrpc", "", -32601, "unimplemented", ""),
				ff("getParcel", "jsonrpc", "", -32603, "internal", ""),
				ff("getParcel", "grpc", "", 14, "unavailable", ""),
			)),
		o("name", "bridges/grpc/errors/inverse-depot", "description", "A failure that names no status is the one listed error that has its number; where two do, as `Backordered` and `Delayed` for 422, or where the number is the code of two, as -32603 for `Overloaded` and `Broken`, it is the core code its number derives.",
			"spec", "bridges.errors.inverse.status_from_code", "type", "from_failure", "facet", "bridges/depot/facet", "cases", list(
				ff("receive", "http", "", 409, "OutOfStock", ""),
				ff("receive", "http", "", 422, "Backordered", ""),
				ff("receive", "http", "", 503, "Overloaded", ""),
				ff("receive", "http", "", 500, "Broken", ""),
				ff("receive", "grpc", "", 6, "OutOfStock", ""),
				ff("receive", "grpc", "", 9, "Backordered", ""),
				ff("receive", "jsonrpc", "", -32009, "OutOfStock", ""),
				ff("receive", "jsonrpc", "", -32603, "internal", ""),
				ff("holdItem", "http", "", 422, "failed_precondition", ""),
				ff("holdItem", "grpc", "", 9, "failed_precondition", ""),
				ff("holdItem", "http", "Delayed", 500, "Delayed", ""),
			)),
	)
}
