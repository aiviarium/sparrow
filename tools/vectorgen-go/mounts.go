package main

import "strings"

// Mounts (specs: sparrow/spec/hub.heron, hub.mounts.cases): which facets a
// mount lists, and the outcomes of calls through a mount.

// mountSkipped is why a mount does not list an upstream's facet, "" when it
// does.
func mountSkipped(facet string) string {
	switch {
	case strings.Contains(facet, "/"):
		return "its name holds /: the upstream imported it itself"
	case facet == "sparrow" || strings.HasPrefix(facet, "sparrow."):
		return "it is one of the upstream's own facets"
	}
	return ""
}

func mountVectors() []any {
	var imports []any
	for _, f := range []string{"acme.notes", "acme", "hub-c/acme.notes", "sparrow.hub.admin", "sparrow.interfaces", "sparrow", "sparrow.nodes", "sparrow.web", "sparrowx", "acme.sparrow"} {
		var listed any
		if mountSkipped(f) == "" {
			listed = "office/" + f
		}
		imports = append(imports, o("upstream", f, "listed", listed))
	}
	vs := []any{o("name", "hub/mount-imports", "description", "The facets a mount lists (hub.mounts.cases, mount_imports, other_hubs_facets): every facet of the upstream's schema on the mount's session whose name holds no / and is neither sparrow nor starts with sparrow., listed as <link-id>/<name>. listed is null for a facet the mount skips.",
		"spec", "hub.mounts.mount_imports, hub.federation.other_hubs_facets", "type", "mount_imports_table", "link_id", "office", "entries", imports)}

	const (
		ada = "user:ada@login.example.com"
		bo  = "user:bo@login.example.com"
		cy  = "user:cy@login.example.com"
		dee = "user:dee@login.example.com"
	)
	type grant struct{ principal, target, level string }
	mounting := []grant{{bo, "office/*", "use"}, {cy, "office/acme.*", "manage"}, {"node:proxy", "office/*", "use"}}
	upstream := []grant{{ada, "acme.*", "use"}}
	js := func(gs []grant) []any {
		var out []any
		for _, g := range gs {
			out = append(out, o("principal", g.principal, "target", g.target, "level", g.level))
		}
		return out
	}
	rank := map[string]int{"none": 0, "view": 1, "use": 2, "manage": 3}
	level := func(gs []grant, principal, facet string) int {
		best := 0
		for _, g := range gs {
			if targetMatches(g.target, facet) && (g.principal == "*" || g.principal == principal) {
				best = max(best, rank[g.level])
			}
		}
		return best
	}
	type actor struct {
		principal string
		viaPeer   bool
	}
	const facet, upstreamFacet = "office/acme.notes", "acme.notes"
	var calls []any
	for _, c := range []struct {
		caller string
		acting []actor
		needs  string
	}{
		{bo, []actor{{bo, false}}, "use"},
		{bo, []actor{{bo, false}}, "manage"},
		{cy, []actor{{cy, false}}, "manage"},
		{cy, []actor{{cy, false}}, "use"},
		{dee, []actor{{dee, false}}, "use"},
		{"a node, with the context of a call from hub-b", []actor{{"node:proxy", false}, {bo, true}}, "use"},
		{"a node, with a context of its own", []actor{{"node:proxy", false}, {bo, false}}, "use"},
	} {
		var acting []any
		forwarded := true
		for _, a := range c.acting {
			acting = append(acting, o("principal", a.principal, "via_peer", a.viaPeer))
			if a.viaPeer || level(mounting, a.principal, facet) < max(rank["use"], rank[c.needs]) {
				forwarded = false
			}
		}
		outcome := "mounting_hub_denies"
		if forwarded {
			outcome = "upstream_answers"
			if level(upstream, ada, upstreamFacet) < rank[c.needs] {
				outcome = "upstream_denies"
			}
		}
		calls = append(calls, o("caller", c.caller, "acting", acting, "needs", c.needs, "outcome", outcome))
	}
	vs = append(vs, o("name", "hub/mount-calls", "description", "Calls to office/acme.notes over a mount that signs in to its upstream as mount_principal (hub.mounts.cases, mount_forwarding, no_peer_chains). The mounting hub checks every acting principal against its own grants first, on the listed name; a principal that arrived over a peer link (via_peer) is never forwarded over a mount. Then the upstream decides by the mount principal alone, on the facet's name there. needs is the level the method needs. outcome is mounting_hub_denies (Error(permission_denied) from the mounting hub, nothing forwarded), upstream_denies (forwarded, and Error(permission_denied) from the upstream) or upstream_answers (forwarded, and answered).",
		"spec", "hub.mounts.cases, hub.federation.no_peer_chains", "type", "mount_calls_table",
		"mount_principal", ada, "facet", facet, "upstream_facet", upstreamFacet,
		"grants", js(mounting), "upstream_grants", js(upstream), "entries", calls))
	return vs
}
