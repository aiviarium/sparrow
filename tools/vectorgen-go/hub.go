package main

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

// Sparrow Hub Profile (sparrow.hub).

// A fixed TEST call context: 16 bytes (128 bits), normally random.
var hubContext = unhex("c0ffee00112233445566778899aabbcc")

const hubNodeID = "acme.charts"

// chartValue is a Chart struct of facet acme.charts.
func chartValue() []any {
	return []any{64, "Sales", []any{[]any{"2026", []any{3, 5, 8}}}}
}

// nodeHello: the node acme.charts dials in as the Sparrow client, presents
// ["link", credential] and publishes its facets in client_schema (sparrow.hub.node_links).
func nodeHello() []any {
	r := schemas()
	return []any{0, []any{2}, map[string]any{}, []any{"link", "TEST-ONLY link credential of acme.charts"}, nil, []any{2, r.nodeHash, r.node}, map[string]any{}, false}
}

// hubViewForNode: the schema the hub sends node acme.charts, i.e. the server
// schema without the node's own facet 17 (sparrow.hub.composition).
func hubViewForNode() []any {
	s := canonicalSchema(serverSchemaInput())
	facets := []any{}
	for _, p := range s[3].([]any) {
		if num(p.([]any)[pID]) != facetCharts {
			facets = append(facets, p)
		}
	}
	s[3] = facets
	return s
}

var nodeIDRe = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)*$`)
var principalRe = regexp.MustCompile(`^(user|group|node|key|anon):([A-Za-z0-9._@-]|%[0-9A-F]{2})+$`)
var targetRe = regexp.MustCompile(`^(\*|([a-z0-9-]+(\.[a-z0-9-]+)*/)?(\*|[a-z0-9-]+(\.[a-z0-9-]+)*(\.\*)?))$`)

// encodeName writes each byte outside A-Z, a-z, 0-9, . _ - as % and two
// uppercase hex digits.
func encodeName(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func validTarget(t string) bool { return targetRe.MatchString(t) }

func targetMatches(target, listed string) bool {
	if target == "*" {
		return true
	}
	tp, tn, tPeer := strings.Cut(target, "/")
	lp, ln, lPeer := strings.Cut(listed, "/")
	if tPeer != lPeer {
		return false
	}
	if !tPeer {
		tn, ln = target, listed
	} else if tp != lp {
		return false
	}
	if tn == "*" {
		return true
	}
	if n, ok := strings.CutSuffix(tn, ".*"); ok {
		return ln == n || strings.HasPrefix(ln, n+".")
	}
	return ln == tn
}

func validPrincipal(p string) bool {
	if strings.HasPrefix(p, "peer:") {
		rest := strings.TrimPrefix(p, "peer:")
		i := strings.Index(rest, "/")
		if i < 0 {
			return false
		}
		return nodeIDRe.MatchString(rest[:i]) && validLocalPrincipal(rest[i+1:])
	}
	return validLocalPrincipal(p)
}

// validLocalPrincipal adds to principalRe that the id holds "@" at most once.
func validLocalPrincipal(p string) bool {
	_, id, _ := strings.Cut(p, ":")
	return principalRe.MatchString(p) && strings.Count(id, "@") <= 1
}

func facetOwnedBy(node, facet string) bool {
	return facet == node || strings.HasPrefix(facet, node+".")
}

func hubVectors() O {
	r := schemas()
	var vs []any
	add := func(v O) { vs = append(vs, v) }

	// Forwarding a unary call: client -> hub -> node and back.
	payload := chartValue()
	clientReq := []any{16, 4, facetCharts, 0, map[any]any{32: 5000, 36: unhex("deadbeef"), 37: "user:mallory", "x-tenant": "acme"}, payload}
	fwdReq := []any{16, 1, 16, 0, map[any]any{32: 4950, 35: 65536, 36: hubContext, 37: "user:alice", "x-tenant": "acme"}, payload}
	svg := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"/>")
	nodeRsp := []any{17, 1, svg}
	clientRsp := []any{17, 4, svg}
	pb, ob := enc(payload), enc(svg)
	for _, m := range [][]any{clientReq, fwdReq} {
		if !bytes.HasSuffix(enc(m), pb) {
			panic("payload not a suffix")
		}
	}
	msg := func(m []any) O { b := enc(m); return o("message", tj(m), "diag", diag(b), "cbor", hx(b)) }
	add(o(
		"name", "forward/unary",
		"description", "A client of session principal user:alice calls draw (method 0) of facet 17, which belongs to node acme.charts. The hub authorizes it, then opens a call on the node's link with a new call ID (1: the node dialed in, so the hub is the Sparrow server there and its call IDs are odd), the node's own facet ID (16), the same method ID and input bytes, deadline lowered by the 50 ms already spent, credit set to 64 KiB (no higher than the default for the caller's leased stream, 1 MiB, since the caller sent no credit), and context/principal set by the hub, replacing the values the caller sent. Every element except the call ID, the facet ID and the Request's metadata is copied byte for byte. The node's Response is relayed with only the call ID changed.",
		"spec", "hub.authorization, hub.forwarding, hub.context",
		"type", "forward",
		"session_principal", "user:alice",
		"node_id", hubNodeID,
		"facet_map", o("hub_facet_id", facetCharts, "node_facet_id", 16, "facet_hash", hx(facetHash(chartsV1()))),
		"elapsed_ms", 50,
		"caller_stream", "leased",
		"caller_default_credit", 1048576,
		"client_request", msg(clientReq),
		"forwarded_request", msg(fwdReq),
		"payload_cbor", hx(pb),
		"node_response", msg(nodeRsp),
		"relayed_response", msg(clientRsp),
		"response_payload_cbor", hx(ob),
	))
	notifClient := []any{16, 0, facetCharts, 3, map[any]any{36: unhex("deadbeef"), 37: "user:mallory"}, "dark"}
	notifNode := []any{16, 0, 16, 3, map[any]any{37: "user:alice"}, "dark"}
	add(o(
		"name", "forward/notification",
		"description", "A notification (setTheme, method 3, flag 0x2) is relayed with call ID 0 on both hops and no context (sparrow.hub.forwarding); the caller's context and principal are dropped. The hub still sets principal to the session principal (sparrow.hub.forwarding). The node handles it as itself.",
		"spec", "hub.forwarding, hub.context",
		"type", "forward_notification",
		"session_principal", "user:alice",
		"facet_map", o("hub_facet_id", facetCharts, "node_facet_id", 16),
		"client_request", msg(notifClient),
		"forwarded_request", msg(notifNode),
		"payload_cbor", hx(enc("dark")),
	))
	errNode := []any{20, 1, 66, "unsupported chart kind", nil}
	errClient := []any{20, 4, 66, "unsupported chart kind", nil}
	add(o(
		"name", "forward/error-relay",
		"description", "The node answers with its facet's error sigil 66 instead; the hub relays the Error changing only the call ID. Sigil 66 means the same in the hub's facet 17 because the facet is the same facet.",
		"spec", "hub.forwarding",
		"type", "relay",
		"from_node", msg(errNode),
		"to_client", msg(errClient),
		"call_id_map", o("node", 1, "client", 4),
	))
	nested := []any{16, 2, facetNotes, 100, map[any]any{36: hubContext}, noteUUID}
	add(o(
		"name", "forward/node-call-with-context",
		"description", "While handling the forwarded call, the node calls get (100) of facet 16 in the hub's schema for it, passing the hub's context. Its call ID is even (the node, which dialed in, is the Sparrow client). The hub checks both the context's principal and node:acme.charts.",
		"spec", "hub.authorization, hub.context",
		"type", "message_with_principals",
		"request", msg(nested),
		"acting_principals", []any{"user:alice", "node:" + hubNodeID},
		"refs", o("schema", "welcome/node-dial-in"),
	))
	hv := hubViewForNode()
	add(o(
		"name", "hub/view-for-node",
		"description", "The schema the hub sends node acme.charts: the server schema without the node's own facet 17 (sparrow.hub.composition).",
		"spec", "hub.composition",
		"type", "schema_view",
		"from", "schema/server-base",
		"omitted_facet_ids", []any{facetCharts},
		"hash", hx(schemaHash(hv)),
	))

	// Tables.
	var ids []any
	for _, id := range []string{"acme.charts", "acme", "my-node.v2", "hub-b", "Acme", "acme..charts", "acme/charts", ".acme", "acme.", "", "acme_charts"} {
		ids = append(ids, o("node_id", id, "valid", nodeIDRe.MatchString(id)))
	}
	add(o("name", "hub/node-ids", "description", "Node IDs match [a-z0-9-]+(\\.[a-z0-9-]+)* (sparrow.hub.node_links).", "spec", "hub.node_links", "type", "node_id_table", "entries", ids))
	var owns []any
	for _, c := range [][2]string{{"acme.charts", "acme.charts"}, {"acme.charts", "acme.charts.admin"}, {"acme.charts", "acme.chartsx"}, {"acme.charts", "acme"}, {"acme.charts", "acme.notes"}} {
		owns = append(owns, o("node_id", c[0], "facet_name", c[1], "allowed", facetOwnedBy(c[0], c[1])))
	}
	add(o("name", "hub/facet-names", "description", "Every facet a node publishes is named after the node: equal to the node ID, or the node ID and a dot followed by more (sparrow.hub.node_links). Otherwise GoAway(invalid_argument).",
		"spec", "hub.node_links", "type", "facet_owner_table", "entries", owns))
	add(o("name", "hub/imported-name", "description", "An importing hub lists a facet imported from peer hub-b as '<peer-id>/<name>'. Names are not hashed, so the facet hash is unchanged (see schema/facet-hash-invariance).",
		"spec", "hub.federation", "type", "imported_name", "peer_id", "hub-b", "facet_name", "acme.notes", "imported_name", "hub-b/acme.notes"))
	const fp = "0f1e2d3c4b5a69788796a5b4c3d2e1f00f1e2d3c4b5a69788796a5b4c3d2e1f0"
	var ps []any
	for _, p := range []string{"user:alice", "group:admins", "node:acme.charts", "user:alice@example.com", "user:a_b-c.d", "peer:hub-b/user:alice",
		"peer:hub-b/peer:hub-c/user:x", "admin:root", "user:", "user:a b", "peer:hub-b/", "peer:Hub/user:a", "peer:user:alice", "user:j\u00fcrgen",
		"user:248289761001@login.example.com", "user:auth0%7C5f3c@login.example.com", "group:ops@login.example.com", "key:" + fp,
		"peer:hub-b/user:ada@login.example.com", "anon:public", "user:a|b@login.example.com", "user:a%2@login.example.com",
		"user:a%2f@login.example.com", "user:a@b@login.example.com", "user:a%", "user:a%zz@login.example.com", "user:a%2G"} {
		ps = append(ps, o("principal", p, "valid", validPrincipal(p)))
	}
	add(o("name", "hub/principals", "description", "Principal strings: kind:id with kind user, group, node, key or anon and id of ASCII letters, digits and . _ - @ %, holding @ at most once and following every % with two uppercase hex digits; a peer principal is peer:<hub-id>/ followed by a non-peer principal, where <hub-id> follows the node-ID grammar (sparrow.hub.authorization, hub.identity.principal).",
		"spec", "hub.authorization", "type", "principal_table", "entries", ps))
	var encs []any
	for _, c := range [][3]string{{"user", "248289761001", ""}, {"user", "auth0|5f3c", ""}, {"user", "ada@example.com", ""}, {"user", "50%", ""},
		{"user", "j\u00fcrgen", ""}, {"group", "ops team", ""}, {"group", "ops", ""}, {"user", "a.b_c-D", ""}} {
		enc := encodeName(c[1])
		encs = append(encs, o("kind", c[0], "issuer_id", "login.example.com", "name", c[1], "encoded", enc,
			"principal", c[0]+":"+enc+"@login.example.com"))
	}
	add(o("name", "hub/subject-encoding", "description", "A subject or group name is written into a principal with each UTF-8 byte outside A-Z, a-z, 0-9, . _ - as % and two uppercase hex digits; the principal is kind:<encoded>@<issuer-id> (hub.identity.encoded_name). Every principal is valid.",
		"spec", "hub.authorization", "type", "subject_encoding_table", "entries", encs))
	var tg []any
	for _, c := range [][2]string{{"*", "acme.notes"}, {"*", "office/acme.notes"}, {"acme.notes", "acme.notes"}, {"acme.notes", "acme.notes.v2"},
		{"acme.*", "acme"}, {"acme.*", "acme.notes"}, {"acme.*", "acme-x.notes"}, {"acme.*", "acmes"}, {"acme.*", "office/acme.notes"},
		{"office/*", "office/acme.notes"}, {"office/*", "acme.notes"}, {"office/acme.*", "office/acme.notes"}, {"office/acme.*", "office/acme"},
		{"office/acme", "office/acme.notes"}, {"office/acme", "other/acme"}} {
		tg = append(tg, o("target", c[0], "listed_name", c[1], "matches", targetMatches(c[0], c[1])))
	}
	var bad []any
	for _, t := range []string{"acme*", "*.notes", "acme.*.x", "Acme", "office/", "a/b/c", "", "*/acme", "/acme", "acme."} {
		bad = append(bad, t)
	}
	add(o("name", "hub/targets", "description", "Grant targets matched against a facet's listed name: * for every name, local or imported; a name; N.* for N and every name under N.; P/* for every name imported over link P; P/ followed by a name or N.*. A target without P/ matches only local names. invalid_targets are not valid targets (hub.authorization.target).",
		"spec", "hub.authorization", "type", "target_table", "entries", tg, "invalid_targets", bad))
	type gdGrant struct{ principal, target, level string }
	gdGrants := []gdGrant{
		{"user:ada@login.example.com", "acme.notes", "view"},
		{"group:ops@login.example.com", "acme.*", "use"},
		{"*", "acme.public", "use"},
		{"user:bo@login.example.com", "acme.*", "manage"},
		{"user:dee@login.example.com", "office/*", "view"},
	}
	var gdJSON []any
	for _, g := range gdGrants {
		gdJSON = append(gdJSON, o("principal", g.principal, "target", g.target, "level", g.level))
	}
	rank := map[string]int{"none": 0, "view": 1, "use": 2, "manage": 3}
	names := []string{"none", "view", "use", "manage"}
	var gd []any
	for _, c := range []struct {
		principal, groups, facet, needs string
	}{
		{"user:ada@login.example.com", "", "acme.notes", "use"},
		{"user:ada@login.example.com", "group:ops@login.example.com", "acme.notes", "use"},
		{"user:ada@login.example.com", "group:ops@login.example.com", "acme.notes", "manage"},
		{"user:bo@login.example.com", "", "acme.notes", "manage"},
		{"anon:public", "", "acme.public", "use"},
		{"anon:public", "", "acme.notes", "use"},
		{"user:cy@other.example.com", "group:ops@other.example.com", "acme.notes", "use"},
		{"node:acme.charts", "", "sparrow.web", "use"},
		{"user:bo@login.example.com", "", "acme", "manage"},
		{"user:bo@login.example.com", "", "acme-x.notes", "use"},
		{"user:bo@login.example.com", "", "office/acme.notes", "use"},
		{"user:dee@login.example.com", "", "office/acme.notes", "use"},
		{"user:dee@login.example.com", "", "acme.notes", "use"},
		{"user:ada@login.example.com", "", "acme", "use"},
	} {
		var groups []string
		if c.groups != "" {
			groups = []string{c.groups}
		}
		best := 0
		if c.facet == "sparrow.web" {
			best = rank["use"] // the fixed grant: use for everyone
		}
		for _, g := range gdGrants {
			if !targetMatches(g.target, c.facet) {
				continue
			}
			if g.principal == "*" || g.principal == c.principal || (c.groups != "" && g.principal == c.groups) {
				best = max(best, rank[g.level])
			}
		}
		gj := []any{}
		for _, g := range groups {
			gj = append(gj, g)
		}
		gd = append(gd, o("principal", c.principal, "groups", gj, "facet", c.facet, "needs", c.needs,
			"level", names[best], "visible", best >= 1, "allowed", best >= 1 && best >= rank[c.needs]))
	}
	add(o("name", "hub/grant-decisions", "description", "Decisions by grants (hub.authorization): the effective level is the highest among the grants that apply to the principal or one of its groups on the facet's listed name, plus the fixed grant of use for everyone on sparrow.web; visible is view or higher; allowed is visible and the level is at least what the method needs (use, or manage for a method marked for managers). N.* matches N itself.",
		"spec", "hub.authorization", "type", "grant_decision_table", "grants", gdJSON, "entries", gd))
	kc := keyCredentialVector()
	add(kc.vector)
	add(keyCredentialV2Vector(kc.credential))
	kfp := kc.fingerprint
	const trusted = "login.example.com"
	peerRow := func(principal any, groups []string, note string, acting ...any) O {
		gj := []any{}
		for _, g := range groups {
			gj = append(gj, g)
		}
		kv := []any{"from", "peer_hub", "node_id", "hub-b", "principal", principal, "groups", gj}
		if acting == nil {
			kv = append(kv, "acting", nil)
		} else {
			kv = append(kv, "acting", acting[0], "acting_groups", acting[1])
		}
		if note != "" {
			kv = append(kv, "note", note)
		}
		return o(kv...)
	}
	none := []any{}
	acting := []any{
		o("from", "client_session", "session_principal", "user:alice", "acting", []any{"user:alice"}),
		o("from", "node", "node_id", "acme.charts", "context", nil, "acting", []any{"node:acme.charts"}),
		o("from", "node", "node_id", "acme.charts", "context", "valid, issued for user:alice", "acting", []any{"user:alice", "node:acme.charts"}),
		peerRow(nil, nil, "", []any{"node:hub-b"}, none),
		peerRow("user:ada@"+trusted, []string{"group:ops@" + trusted, "group:ops@other.example.com"},
			"a person of a trusted issuer acts as themselves, with the named groups that carry their issuer ID",
			[]any{"node:hub-b", "user:ada@" + trusted}, []any{"group:ops@" + trusted}),
		peerRow("user:eve@other.example.com", []string{"group:ops@other.example.com"},
			"a person of an issuer this hub does not trust is a guest, with no groups",
			[]any{"node:hub-b", "peer:hub-b/user:eve@other.example.com"}, none),
		peerRow("key:"+kfp, nil, "a key acts as itself", []any{"node:hub-b", "key:" + kfp}, none),
		peerRow("key:"+kfp, []string{"group:ops@" + trusted}, "groups named with a key are ignored",
			[]any{"node:hub-b", "key:" + kfp}, none),
		peerRow("anon:public", nil, "", []any{"node:hub-b", "peer:hub-b/anon:public"}, none),
		peerRow("node:x", nil, "a node principal is a guest", []any{"node:hub-b", "peer:hub-b/node:x"}, none),
		peerRow("user:local", nil, "a person with no issuer is a guest", []any{"node:hub-b", "peer:hub-b/user:local"}, none),
		peerRow("user:bob", []string{"group:eng"}, "", []any{"node:hub-b", "peer:hub-b/user:bob"}, none),
		peerRow("group:ops@"+trusted, nil, "a group is not a person", []any{"node:hub-b", "peer:hub-b/group:ops@" + trusted}, none),
		peerRow("peer:hub-c/user:x", nil, "refused: a named principal may not already start with peer:"),
	}
	add(o("name", "hub/acting-principals", "description", "Acting principals the hub checks for a call, by where it arrives from (sparrow.hub.authorization and sparrow.hub.federation), for a hub that trusts the issuers in trusted_issuers. For a call from a peer hub, principal and groups are the metadata the peer sent; acting lists the principals checked, node:<peer-id> first, and acting_groups the groups of the last. acting null means the hub refuses the call with permission_denied.",
		"spec", "hub.authorization, hub.federation", "type", "acting_principals_table", "trusted_issuers", []any{trusted}, "entries", acting))
	static := []any{}
	for _, c := range [][2]any{{"user:ada@" + trusted, false}, {"user:ada@example.com", true}, {"group:ops@" + trusted, false}, {"user:ada", true}, {"key:" + kfp, true}, {"user:ada@" + trusted + ".evil.example", true}} {
		static = append(static, o("principal", c[0], "accepted", c[1]))
	}
	add(o("name", "hub/static-principals", "description", "A principal the hub's own configuration names, such as a bootstrap administrator or a static token, is refused when its @ suffix is the issuer ID of a trusted issuer: only an issuer vouches for its people (hub.identity.static_principals).",
		"spec", "hub.authorization", "type", "static_principal_table", "trusted_issuers", []any{trusted}, "entries", static))
	add(interfaceDocumentVectors())
	add(offlineVectors())
	for _, v := range mountVectors() {
		add(v.(O))
	}
	_ = r
	return o("area", "hub", "vectors", vs)
}
