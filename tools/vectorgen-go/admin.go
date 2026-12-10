package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"

	"github.com/fxamacker/cbor/v2"
)

// The sparrow.hub.admin v1 interface (sparrow.hub_admin.interface).

const (
	adConfig = 64 + iota
	adNodeConfig
	adLink
	adDial
	adSnapshot
	adCommitRequest
	adValidateRequest
	adProblem
	adProblems
	adSecret
	adNames
	adEvent
	adRevisionEvent
	adRevisionState
	adNodeEvent
	adNodeState
	adQuarantinedFacet
	adGrant
	adLevel
	adSlice
	adMount
	adMountKey
	adMountLogin
	adHosting
	adProtocol
	adBridge
	adEndpoint
)

const (
	sgPending = 64 + iota
	sgConfirmed
	sgRolledBack
	sgConnected
	sgOffline
	sgDisabled
	sgRemoved
	sgView
	sgUse
	sgManage
	sgHTTP
	sgJSONRPC
	sgGRPC
	sgGRPCWeb
	sgConnect
)

// adminTypes are types 64-90 of sparrow.hub_admin.interface.types. An optional field has flag 0x1
// and its plain type (sparrow.hub_admin.interface).
func adminTypes() []any {
	of := func(tag int, name string, t any) []any { return field(tag, name, t, ffOptional, nil) }
	rf := func(tag int, name string, t any) []any { return field(tag, name, t, 0, nil) }
	return list(
		structDef(adConfig, "Config", list(
			rf(0, "nodes", tMap(tString, adNodeConfig)),
			of(1, "defaults", tMap(tBytes, tString)),
			of(2, "extensions", tMap(tString, tBytes)),
			of(3, "grants", tList(adGrant)),
			of(4, "slices", tMap(tString, adSlice)),
			of(5, "host", adHosting),
		), 0, nil),
		structDef(adNodeConfig, "NodeConfig", list(
			rf(0, "link", adLink),
			of(1, "peer", tBool),
			of(2, "enabled", tBool),
			of(3, "extensions", tMap(tString, tBytes)),
		), 0, nil),
		unionDef(adLink, "Link", list(
			variant(0, "dial", adDial, 0, nil),
			variant(1, "credential", tString, 0, nil),
			variant(2, "mount", adMount, 0, nil),
			variant(3, "bridge", adBridge, 0, nil),
		), nil),
		structDef(adDial, "Dial", list(rf(0, "url", tString), rf(1, "pin", tBytes), rf(2, "credential", tString)), 0, nil),
		structDef(adSnapshot, "Snapshot", list(
			rf(0, "revision", tUint), rf(1, "config", adConfig), rf(2, "state", adRevisionState), of(3, "confirmInMs", tUint),
		), 0, nil),
		structDef(adCommitRequest, "CommitRequest", list(rf(0, "base", tUint), rf(1, "config", adConfig), rf(2, "confirmWithinMs", tUint)), 0, nil),
		structDef(adValidateRequest, "ValidateRequest", list(rf(0, "base", tUint), rf(1, "config", adConfig)), 0, nil),
		structDef(adProblem, "Problem", list(rf(0, "path", tList(tString)), rf(1, "message", tString)), 0, nil),
		aliasDef(adProblems, "Problems", tList(adProblem), nil),
		structDef(adSecret, "Secret", list(rf(0, "name", tString), rf(1, "value", tBytes)), 0, nil),
		aliasDef(adNames, "Names", tList(tString), nil),
		unionDef(adEvent, "Event", list(
			variant(0, "snapshot", adSnapshot, 0, nil),
			variant(1, "revision", adRevisionEvent, 0, nil),
			variant(2, "node", adNodeEvent, 0, nil),
		), nil),
		structDef(adRevisionEvent, "RevisionEvent", list(rf(0, "revision", tUint), rf(1, "state", adRevisionState), of(2, "confirmInMs", tUint)), 0, nil),
		enumDef(adRevisionState, "RevisionState", list(sgPending, sgConfirmed, sgRolledBack), nil),
		structDef(adNodeEvent, "NodeEvent", list(rf(0, "node", tString), rf(1, "revision", tUint), rf(2, "state", adNodeState), of(3, "message", tString), of(4, "quarantined", tList(adQuarantinedFacet)), of(5, "slice", tString)), 0, nil),
		enumDef(adNodeState, "NodeState", list(sgConnected, sgOffline, sgDisabled, sgRemoved), nil),
		structDef(adQuarantinedFacet, "QuarantinedFacet", list(rf(0, "facet", tString), rf(1, "reason", tString), of(2, "implements", tBytes)), 0, nil),
		structDef(adGrant, "Grant", list(rf(0, "principal", tString), rf(1, "target", tString), rf(2, "level", adLevel)), 0, nil),
		enumDef(adLevel, "Level", list(sgView, sgUse, sgManage), nil),
		structDef(adSlice, "Slice", list(rf(0, "scope", tList(tString))), 0, nil),
		unionDef(adMount, "Mount", list(
			variant(0, "key", adMountKey, 0, nil),
			variant(1, "login", adMountLogin, 0, nil),
		), nil),
		structDef(adMountKey, "MountKey", list(rf(0, "url", tString), rf(1, "secret", tString), of(2, "pin", tBytes)), 0, nil),
		structDef(adMountLogin, "MountLogin", list(rf(0, "origin", tString), rf(1, "source", tString), of(2, "pin", tBytes)), 0, nil),
		structDef(adHosting, "Hosting", list(rf(0, "protocols", tList(adProtocol)), of(1, "anonymousRate", tUint), of(2, "trustForwarded", tBool)), 0, nil),
		enumDef(adProtocol, "Protocol", list(sgHTTP, sgJSONRPC, sgGRPC, sgGRPCWeb, sgConnect), nil),
		structDef(adBridge, "Bridge", list(
			rf(0, "protocol", adProtocol), rf(1, "at", adEndpoint), rf(2, "facet", tBytes),
			of(3, "secret", tString), of(4, "header", tString), of(5, "pin", tBytes),
		), 0, nil),
		unionDef(adEndpoint, "Endpoint", list(variant(0, "url", tString, 0, nil), variant(1, "command", tString, 0, nil)), nil),
	)
}

func adminSigils() []any {
	return list(
		sigil(sgPending, "RevisionState.pending", 0, nil), sigil(sgConfirmed, "RevisionState.confirmed", 0, nil),
		sigil(sgRolledBack, "RevisionState.rolledBack", 0, nil),
		sigil(sgConnected, "NodeState.connected", 0, nil), sigil(sgOffline, "NodeState.offline", 0, nil),
		sigil(sgDisabled, "NodeState.disabled", 0, nil), sigil(sgRemoved, "NodeState.removed", 0, nil),
		sigil(sgView, "Level.view", 0, nil), sigil(sgUse, "Level.use", 0, nil), sigil(sgManage, "Level.manage", 0, nil),
		sigil(sgHTTP, "Protocol.http", 0, nil), sigil(sgJSONRPC, "Protocol.jsonrpc", 0, nil), sigil(sgGRPC, "Protocol.grpc", 0, nil),
		sigil(sgGRPCWeb, "Protocol.grpcWeb", 0, nil), sigil(sgConnect, "Protocol.connect", 0, nil),
	)
}

// adminMethods are the methods of service 0 Admin (sparrow.hub_admin.interface.methods). Every error
// the table names is a core status code, which `errors` never lists
// (sparrow.schema.services), so every errors list is empty.
func adminMethods(an ann) []any {
	m := func(id int, name string, in, out any, flags int) []any {
		return method(id, name, in, out, nil, flags, an)
	}
	return list(
		m(0, "get", tUnit, adSnapshot, fIdempotent),
		m(1, "validate", adValidateRequest, adProblems, fIdempotent),
		m(2, "commit", adCommitRequest, tUint, 0),
		m(3, "confirm", tUint, tUnit, fIdempotent),
		m(4, "rollback", tUint, tUint, 0),
		m(5, "setSecret", adSecret, tUnit, 0),
		m(6, "deleteSecret", tString, tUnit, fIdempotent),
		m(7, "listSecrets", tUnit, adNames, fIdempotent),
		m(8, "watch", tUnit, tStream(adEvent), fOutputEnd),
	)
}

// adminIface: the interface carries no annotations; the facet adds the
// sparrow.level hint (sparrow.hub_admin.facet), which conformance ignores.
func adminIface() []any {
	return ifaceDoc("sparrow.hub.admin", "1.4.0", adminTypes(),
		list(service(0, "Admin", adminMethods(nil), nil)), adminSigils())
}

func adminFacet(id int) []any {
	return facetDoc(id, "sparrow.hub.admin", "1.4.0", adminTypes(),
		list(service(0, "Admin", adminMethods(ann{"sparrow.level": "manage"}), nil)), adminSigils(),
		ifaceHash(adminIface()), nil, nil)
}

// Example values.
var adminPin = func() []byte {
	s := sha256.Sum256([]byte("TEST-ONLY SubjectPublicKeyInfo of notes.example.com"))
	return s[:]
}()

func adminExampleConfig() []any {
	policy := enc([]any{[]any{"user:alice", "acme.charts", "use"}, []any{"group:ops", "sparrow.hub.admin", "manage"}})
	return []any{
		map[string]any{
			"acme.charts": []any{[]any{1, "charts-link"}},
			"acme.notes":  []any{[]any{0, []any{"https://notes.example.com/sparrow/wt", adminPin, "hub-to-notes"}}},
			"acme.sensor": []any{[]any{1, "sensor-link"}},
			"hub-b":       []any{[]any{1, "hub-b-link"}, true},
			"acme.old":    []any{[]any{1, "old-link"}, nil, false},
		},
		map[any]any{cbor.ByteString(ifaceHash(rendererIface())): "acme.charts"},
		map[string]any{"ref.policy": policy},
	}
}

func adminVectors() O {
	var vs []any
	add := func(v O) { vs = append(vs, v) }

	iface := adminIface()
	if e := validateIface(iface); e != nil {
		panic(e)
	}
	ic := canonicalIface(iface)
	add(o("name", "admin/interface", "description", "The canonical interface document of sparrow.hub.admin v1 (sparrow.hub_admin.interface): types 64-90, enum sigils 64-78 (kind 0), service 0 Admin with methods 0-8. Method flags: 0x1 (idempotent) on get, validate, confirm, deleteSecret and listSecrets; 0x10 on watch, whose output is [3, Event]; no other flags. An optional field has flag 0x1 and its plain type. The interface document is named sparrow.hub.admin, version \"1.4.0\", carries no annotations, and its methods list no errors, since every error they use is a core code (sparrow.hub_admin.interface).",
		"spec", "hub_admin.interface, schema.interfaces, schema.canonical_form", "type", "interface", "input", tj(iface), "canonical", tj(ic), "canonical_cbor", hx(enc(ic)),
		"hash", hx(ifaceHash(iface)), "expected_valid", true))

	f := adminFacet(20)
	if _, e := validateFacet(f); e != nil {
		panic(e)
	}
	if m := conforms(f, iface); m != nil {
		panic(fmt.Sprint("admin facet does not conform: ", m))
	}
	fc := canonicalFacet(f)
	fhb := enc(facetHashInput(f))
	add(o("name", "admin/facet", "description", "A hub's sparrow.hub.admin facet, version 1.4.0, under facet ID 20 (the hub's choice). It implements admin/interface and adds the hint annotation \"sparrow.level\": \"manage\" to every method (sparrow.hub_admin.facet); annotations are not part of wire shapes, so it conforms.",
		"spec", "hub_admin.facet, schema.interfaces", "type", "facet",
		"input", tj(f), "canonical", tj(fc), "canonical_cbor", hx(enc(fc)),
		"hash_input_diag", diag(fhb), "hash_input_cbor", hx(fhb), "facet_hash", hx(facetHash(f)),
		"interface", "admin/interface", "expected_conforms", true))

	// Values encoded with the interface's types.
	cfg := adminExampleConfig()
	valueVec := func(name, desc string, typeID int, logical string, v any) {
		b := enc(v)
		add(o("name", name, "description", desc, "spec", "hub_admin.document, hub_admin.interface.types, encoding.values", "type", "admin_value",
			"interface", "admin/interface", "type_id", typeID, "type_name", typeName(iface, typeID), "logical", logical,
			"value", tj(v), "diag", diag(b), "cbor", hx(b)))
	}
	valueVec("admin/value/config", "A Config (type 64) with five nodes, each with its Link (field 0, a union): acme.charts dialing in (variant 1, the secret it presents); acme.notes dialed (variant 0, a Dial) at an https URL with a 32-byte pin and the credential secret the hub presents; acme.sensor dialing in; hub-b, a peer hub dialing in; acme.old, disabled. defaults maps the Renderer interface hash to acme.charts, and extensions carries the reference server's ref.policy as an embedded CBOR document. Absent optional fields are null and trailing nulls are omitted.",
		adConfig, "see description", cfg)
	valueVec("admin/value/config-empty", "The document of a hub that was never configured, revision 0: {nodes: {}}, i.e. [{}] (sparrow.hub_admin.configuration).", adConfig, "{nodes: {}}", []any{map[string]any{}})
	commit := []any{6, cfg, 30000}
	valueVec("admin/value/commit-request", "CommitRequest (type 69): base revision 6, the Config of admin/value/config, confirmWithinMs 30000.", adCommitRequest, "base 6, config, confirmWithinMs 30000", commit)
	snap := []any{7, cfg, sgPending, 24500}
	valueVec("admin/value/snapshot", "Snapshot (type 68) right after that commit: revision 7, pending (sigil 64), confirmInMs 24500.", adSnapshot, "revision 7, pending, confirmInMs 24500", snap)
	valueVec("admin/value/event-snapshot", "Event (type 75) variant 0: the Snapshot every watch starts with.", adEvent, "snapshot", []any{0, snap})
	valueVec("admin/value/event-rolled-back", "Event variant 1: RevisionEvent revision 7 rolledBack (66), confirmInMs absent.", adEvent, "revision 7 rolledBack", []any{1, []any{7, sgRolledBack}})
	valueVec("admin/value/event-confirmed", "Event variant 1: RevisionEvent revision 8 confirmed (65): the rollback target applied as revision N+1 (sparrow.hub_admin.configuration.confirmation).", adEvent, "revision 8 confirmed", []any{1, []any{8, sgConfirmed}})
	valueVec("admin/value/event-node", "Event variant 2: NodeEvent for acme.charts under revision 8, connected (67), no message or quarantined facets.", adEvent, "acme.charts connected", []any{2, []any{"acme.charts", 8, sgConnected}})
	valueVec("admin/value/event-node-offline", "Event variant 2: NodeEvent for acme.notes under revision 8, offline (68), with a message.", adEvent, "acme.notes offline", []any{2, []any{"acme.notes", 8, sgOffline, "dial failed: pinned key hash does not match"}})
	valueVec("admin/value/event-node-quarantined", "Event variant 2: NodeEvent for acme.charts under revision 8, connected (67), message absent (null) and one quarantined facet.", adEvent, "acme.charts connected with quarantined facet", []any{2, []any{"acme.charts", 8, sgConnected, nil, []any{[]any{"acme.charts.svg", "claims interface with no document"}}}})
	valueVec("admin/value/event-node-quarantined-implements", "Event variant 2: NodeEvent for acme.charts under revision 8, connected (67), message absent (null) and one quarantined facet that claims an interface (field 2): the 32-byte hash of an interface the hub holds no document for.",
		adEvent, "acme.charts connected with quarantined facet that claims an interface", []any{2, []any{"acme.charts", 8, sgConnected, nil, []any{[]any{"acme.charts.svg", "claims interface with no document", adminPin}}}})
	valueVec("admin/value/event-node-slice", "Event variant 2: NodeEvent for host.1a2b under revision 3 of the slice fleet, connected (67), message and quarantined absent (null), slice \"fleet\" (field 5).", adEvent, "host.1a2b connected in slice fleet", []any{2, []any{"host.1a2b", 3, sgConnected, nil, nil, "fleet"}})
	grants := []any{
		[]any{"user:ada@login.example.com", "acme.*", sgUse},
		[]any{"group:ops@login.example.com", "sparrow.hub.slice.fleet", sgManage},
		[]any{"*", "office/*", sgView},
	}
	slices := map[string]any{"fleet": []any{[]any{"fleet.*", "host.*"}}, "store": []any{[]any{"store.*"}}}
	cfgGrants := []any{map[string]any{"acme.charts": []any{[]any{1, "charts-link"}}}, nil, nil, grants, slices}
	valueVec("admin/value/config-grants", "A Config (type 64) with the fields of 1.3.0: one node; grants (field 3) of use, manage and view (Level sigils 72, 73 and 71) on a facet pattern, a slice facet and an imported pattern, for a person and a group of the issuer login.example.com and for everyone; slices (field 4) defining fleet, scope [fleet.*, host.*], and store, scope [store.*]. defaults and extensions are null.", adConfig, "see description", cfgGrants)
	mounts := []any{map[string]any{
		"office": []any{[]any{2, []any{0, []any{"wss://hub.example.com/sparrow/ws", "office-key"}}}},
		"depot":  []any{[]any{2, []any{0, []any{"https://depot.example.com/sparrow/wt", "depot-key", adminPin}}}},
		"home":   []any{[]any{2, []any{1, []any{"https://home.example.com", "desktop"}}}, nil, false},
		"lab":    []any{[]any{2, []any{1, []any{"https://lab.example.com:8443", "desktop", adminPin}}}},
	}}
	valueVec("admin/value/config-mounts", "A Config (type 64) with four mounts, each a Link (field 0) of variant 2 (mount) holding a Mount union (type 84): office, a key mount (variant 0, MountKey type 85) at a wss session endpoint with the secret office-key and no pin (trailing null omitted); depot, a key mount at an https endpoint with a 32-byte pin; home, a login mount (variant 1, MountLogin type 86) at a web origin with the credential source desktop, no pin, and enabled false; and lab, a login mount at an origin with a port and a 32-byte pin.", adConfig, "see description", mounts)
	sensor := facetDoc(20, "acme.sensor", "1.0.0", nil, list(service(0, "sensor", list(method(0, "read", tUnit, tUint, nil, fIdempotent, nil)), nil)), nil, nil, nil, nil)
	hosted := []any{
		map[string]any{
			"depot":  []any{[]any{3, []any{sgHTTP, []any{0, "https://depot.example.com/sparrow/http/acme.sensor"}, enc(canonicalFacet(sensor)), "depot-token", "X-Api-Key", adminPin}}},
			"office": []any{[]any{3, []any{sgJSONRPC, []any{1, "lsp-bridge"}, enc(canonicalFacet(sensor))}}, nil, false},
		},
		nil, nil, nil, nil,
		[]any{[]any{sgHTTP, sgJSONRPC, sgGRPCWeb}, 120, true},
	}
	valueVec("admin/value/config-host", "A Config (type 64) that turns hosting on and holds two client bridges. host (field 5, Hosting type 87) lists the protocols http, jsonrpc and grpcWeb (Protocol sigils 74, 75 and 77), anonymousRate 120 and trustForwarded true; its trailing fields are omitted when absent. depot is a bridge (Link variant 3, Bridge type 89) of the protocol http (sigil 74) at an https URL (Endpoint variant 0, type 90), whose facet (field 2) is the canonical encoding of an acme.sensor facet, with the secret depot-token, the header X-Api-Key and a 32-byte pin. office is a bridge of jsonrpc (sigil 75) at a bridge command (Endpoint variant 1) named lsp-bridge, with no secret, header or pin (trailing nulls omitted), and enabled false.", adConfig, "see description", hosted)
	problems := []any{
		[]any{[]any{"nodes", "acme.charts", "link", "credential"}, "secret \"charts-link\" is not stored"},
		[]any{[]any{"nodes", "acme.notes", "link", "dial", "pin"}, "Dial.pin must be 32 bytes"},
	}
	valueVec("admin/value/problems", "Problems (type 72, alias of list<Problem>): each Problem.path lists the keys from the document root using the field names of sparrow.hub_admin.document, with a union's variant name as one more key (\"link\", then the Link variant \"credential\" or \"dial\", then \"pin\" inside Dial); byte-string map keys would be lowercase hex (sparrow.hub_admin.interface.types).", adProblems, "two problems", problems)

	errMsg := []any{20, 10, 9, "invalid configuration", []any{adProblems, problems}}
	eb := enc(errMsg)
	add(o("name", "admin/commit-invalid", "description", "commit answered with Error(failed_precondition) (status 9) whose details are the dynamic value [72, problems] (sparrow.hub_admin.interface.methods and sparrow.status).",
		"spec", "hub_admin.interface.methods, rpc.call_messages, status", "type", "message", "kind", 20, "kind_name", "Error", "message", tj(errMsg),
		"diag", diag(eb), "cbor", hx(eb), "length", len(eb), "framed", hx(cat(varint(uint64(len(eb))), eb))))
	add(sliceValidationVector())
	add(mountValidationVector())
	return o("area", "admin", "vectors", vs)
}

// sliceValidationVector is the canonical cases of hub-admin slices: the
// problems a hub document or a slice document of the slice fleet has. The
// hub's document defines the slices fleet, scope [fleet.*, host.*], and
// store, scope [store.*].
func sliceValidationVector() O {
	hubSlices := func(extra ...any) O {
		s := o("fleet", o("scope", []any{"fleet.*", "host.*"}), "store", o("scope", []any{"store.*"}))
		return append(s, o(extra...)...)
	}
	node := func(secret string) O { return o("link", o("credential", secret)) }
	grant := func(principal, target, level string) O {
		return o("principal", principal, "target", target, "level", level)
	}
	path := func(p ...string) []any {
		out := []any{}
		for _, x := range p {
			out = append(out, x)
		}
		return out
	}
	none := [][]any{}
	adminHashHex := hx(ifaceHash(adminIface()))
	var es []any
	hub := func(change string, cfg O, problems ...[]any) {
		if problems == nil {
			problems = none
		}
		es = append(es, o("document", "hub", "change", change, "config", cfg, "problems", problems))
	}
	slice := func(change string, cfg O, problems ...[]any) {
		if problems == nil {
			problems = none
		}
		es = append(es, o("document", "slice:fleet", "change", change, "config", cfg, "problems", problems))
	}
	hubCfg := func(kv ...any) O { return append(o("nodes", O{}), o(kv...)...) }
	hub("A slice x with the scope [\"sparrow.*\"]", hubCfg("slices", hubSlices("x", o("scope", []any{"sparrow.*"}))), path("slices", "x", "scope", "0"))
	hub("A slice x with the scope [\"fleet\"]", hubCfg("slices", hubSlices("x", o("scope", []any{"fleet"}))), path("slices", "x", "scope", "0"))
	hub("A slice x with the scope []", hubCfg("slices", hubSlices("x", o("scope", []any{}))), path("slices", "x", "scope"))
	hub("A slice x with the scope [\"host.lab.*\"]", hubCfg("slices", hubSlices("x", o("scope", []any{"host.lab.*"}))), path("slices", "x", "scope", "0"))
	hub("A node host.1a2b in the hub's document", o("nodes", o("host.1a2b", node("s-host-1a2b")), "slices", hubSlices()), path("nodes", "host.1a2b"))
	hub("A node hostess in the hub's document", o("nodes", o("hostess", node("s-hostess")), "slices", hubSlices()))
	hub("A grant [\"node:fleet\", \"*\", \"use\"] in the hub's document", hubCfg("slices", hubSlices(), "grants", []any{grant("node:fleet", "*", "use")}))
	hub("A defaults entry for the interface hash of sparrow.hub.admin", hubCfg("slices", hubSlices(), "defaults", o(adminHashHex, "fleet.x")), path("defaults", adminHashHex))
	const ada = "user:ada@login.example.com"
	sliceCfg := func(kv ...any) O { return append(o("nodes", O{}), o(kv...)...) }
	slice("A node host.1a2b", o("nodes", o("host.1a2b", node("s-host-1a2b"))))
	slice("A node fleet", o("nodes", o("fleet", node("s-fleet"))))
	slice("A node store", o("nodes", o("store", node("s-store"))), path("nodes", "store"))
	slice("A grant [\"group:ops@login.example.com\", \"host.*\", \"use\"]", sliceCfg("grants", []any{grant("group:ops@login.example.com", "host.*", "use")}))
	slice("A grant [\"node:store\", \"fleet.hosts\", \"use\"]", sliceCfg("grants", []any{grant("node:store", "fleet.hosts", "use")}))
	slice("A grant [\""+ada+"\", \"*\", \"view\"]", sliceCfg("grants", []any{grant(ada, "*", "view")}), path("grants", "0", "target"))
	slice("A grant [\""+ada+"\", \"store.data\", \"use\"]", sliceCfg("grants", []any{grant(ada, "store.data", "use")}), path("grants", "0", "target"))
	slice("A grant [\""+ada+"\", \"fleet.office/*\", \"use\"]", sliceCfg("grants", []any{grant(ada, "fleet.office/*", "use")}))
	slice("A grant [\""+ada+"\", \"office/*\", \"use\"]", sliceCfg("grants", []any{grant(ada, "office/*", "use")}), path("grants", "0", "target"))
	slice("A key mount office", o("nodes", o("office", keyMount("wss://hub.example.com/sparrow/ws", "office-key", nil))), path("nodes", "office"))
	slice("A key mount fleet.office", o("nodes", o("fleet.office", keyMount("wss://hub.example.com/sparrow/ws", "office-key", nil))))
	slice("defaults with one entry", sliceCfg("defaults", o(adminHashHex, "fleet.x")), path("defaults"))
	slice("extensions with one entry", sliceCfg("extensions", o("ref.web", "a0")), path("extensions"))
	slice("slices with one entry", sliceCfg("slices", o("x", o("scope", []any{"x.*"}))), path("slices"))
	return o("name", "admin/slice-validation", "description", "Problems of documents under slices (hub-admin slices, canonical cases). The hub's document defines the slices fleet, scope [fleet.*, host.*], and store, scope [store.*] (hub_slices). Each entry is a document in the JSON form of Config (a node's link names the secret it presents, which exists); document is hub or slice:<id>, the slice's document, which is validated against that slice's scope; problems are the paths of its problems, in no particular order, [] for none. The defaults entry is keyed by the hex interface hash of sparrow.hub.admin.",
		"spec", "hub_admin.slices", "type", "slice_validation_table", "hub_slices", hubSlices(), "admin_interface_hash", adminHashHex, "entries", es)
}

func typeName(iface []any, id int) string {
	for _, t := range iface[2].([]any) {
		if num(t.([]any)[1]) == int64(id) {
			return t.([]any)[2].(string)
		}
	}
	panic("no type")
}

// keyMount and loginMount are the JSON form of a node that mounts a hub; a
// nil pin is left out.
func keyMount(url, secret string, pin []byte) O {
	k := o("url", url, "secret", secret)
	if pin != nil {
		k = append(k, o("pin", hx(pin))...)
	}
	return o("link", o("mount", o("key", k)))
}

func loginMount(origin, source string, pin []byte) O {
	l := o("origin", origin, "source", source)
	if pin != nil {
		l = append(l, o("pin", hx(pin))...)
	}
	return o("link", o("mount", o("login", l)))
}

// mountValidationVector is the canonical cases of hub-admin's document
// (valid_mounts): the problems of the node office, a mount.
func mountValidationVector() O {
	path := func(p ...string) []any {
		out := []any{"nodes", "office"}
		for _, x := range p {
			out = append(out, x)
		}
		return out
	}
	none := [][]any{}
	var es []any
	add := func(change string, node O, problems ...[]any) {
		if problems == nil {
			problems = none
		}
		es = append(es, o("change", change, "config", o("nodes", o("office", node)), "problems", problems))
	}
	const wss = "wss://hub.example.com/sparrow/ws"
	const origin = "https://hub.example.com"
	pin := func(n int) []byte { return make([]byte, n) }
	withPeer := func(n O) O { return append(n, o("peer", true)...) }
	add("A key mount with url \""+wss+"\" and secret office-key", keyMount(wss, "office-key", nil))
	add("A key mount with url \"http://hub.example.com/sparrow/ws\"", keyMount("http://hub.example.com/sparrow/ws", "office-key", nil), path("link", "mount", "key", "url"))
	add("A key mount with secret short-key", keyMount(wss, "short-key", nil), path("link", "mount", "key", "secret"))
	add("A key mount with a pin of 31 bytes", keyMount(wss, "office-key", pin(31)), path("link", "mount", "key", "pin"))
	add("A login mount with origin \""+origin+"\" and source desktop", loginMount(origin, "desktop", nil))
	add("A login mount with origin \""+origin+"/sparrow\"", loginMount(origin+"/sparrow", "desktop", nil), path("link", "mount", "login", "origin"))
	add("A login mount with source laptop", loginMount(origin, "laptop", nil), path("link", "mount", "login", "source"))
	add("A valid login mount with peer true", withPeer(loginMount(origin, "desktop", nil)), path("peer"))
	add("A key mount with url \"https://hub.example.com\", secret office-key and a pin of 32 bytes", keyMount("https://hub.example.com", "office-key", pin(32)))
	add("A key mount with a secret that is not stored", keyMount(wss, "missing-key", nil), path("link", "mount", "key", "secret"))
	add("A login mount with origin \""+origin+"/\"", loginMount(origin+"/", "desktop", nil))
	add("A login mount with origin \""+origin+"?a=b\"", loginMount(origin+"?a=b", "desktop", nil), path("link", "mount", "login", "origin"))
	add("A login mount with origin \""+origin+"#a\"", loginMount(origin+"#a", "desktop", nil), path("link", "mount", "login", "origin"))
	add("A login mount with origin \"http://hub.example.com\"", loginMount("http://hub.example.com", "desktop", nil), path("link", "mount", "login", "origin"))
	add("A login mount with a pin of 31 bytes", loginMount(origin, "desktop", pin(31)), path("link", "mount", "login", "pin"))
	return o("name", "admin/mount-validation", "description", "Problems of a node office that is a mount (hub-admin document, valid_mounts and its canonical cases). The hub stores the secrets office-key of 32 bytes and short-key of 16 bytes (secrets, in hex), and has the credential source desktop (credential_sources); any other secret a link names is not stored. Each entry is a document with the node office in the JSON form of Config, where a pin is lowercase hex; problems are the paths of its problems, in no particular order, [] for none.",
		"spec", "hub_admin.document", "type", "mount_validation_table",
		"secrets", o("office-key", hx(bytes.Repeat([]byte{0x11}, 32)), "short-key", hx(bytes.Repeat([]byte{0x22}, 16))),
		"credential_sources", []any{"desktop"}, "entries", es)
}
