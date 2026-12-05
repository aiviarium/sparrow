package main

// The hub's own facets that every principal may call (specs:
// sparrow/spec/hub_facets): sparrow.interfaces v1 here, and the interface
// documents a hub gains from `sparrow.interfaceDocuments`
// (hub.interface_documents).

func interfacesIface() []any {
	m := method(0, "get", tBytes, tBytes, nil, fIdempotent, nil)
	return ifaceDoc("sparrow.interfaces", "1.0.0", nil, list(service(0, "Interfaces", list(m), nil)), nil)
}

func interfacesFacet(id int) []any {
	i := interfacesIface()
	return facetDoc(id, "sparrow.interfaces", "1.0.0", i[2].([]any), i[3].([]any), i[4].([]any), ifaceHash(i), nil, nil)
}

func hubfacetsVectors() O {
	iface := interfacesIface()
	if e := validateIface(iface); e != nil {
		panic(e)
	}
	ic := canonicalIface(iface)
	facet := interfacesFacet(20)
	if _, e := validateFacet(facet); e != nil {
		panic(e)
	}
	if m := conforms(facet, iface); m != nil {
		panic(m)
	}
	fc := canonicalFacet(facet)
	fhb := enc(facetHashInput(facet))
	return o("area", "hubfacets", "vectors", []any{
		o("name", "hubfacets/interfaces/interface", "description", "The canonical interface document of sparrow.interfaces v1: no types, no sigils, service 0 Interfaces with one method, 0 get, which takes an interface hash as bytes (7), returns the canonical encoding of an interface document as bytes (7) and is idempotent (flag 0x1). The document is named sparrow.interfaces, version \"1.0.0\", carries no annotations, and its method lists no errors, since every error it uses is a core code (not_found).",
			"spec", "hub_facets.interfaces, core 6.5, 6.6", "type", "interface", "input", tj(iface), "canonical", tj(ic), "canonical_cbor", hx(enc(ic)),
			"hash", hx(ifaceHash(iface)), "expected_valid", true),
		o("name", "hubfacets/interfaces/facet", "description", "A hub's sparrow.interfaces facet under facet ID 20 (the hub's choice): name sparrow.interfaces, version 1.0.0, the interface's service, and implements the interface hash. It implements hubfacets/interfaces/interface.",
			"spec", "hub_facets.interfaces.interfaces_facet, core 6.5", "type", "facet", "input", tj(facet), "canonical", tj(fc), "canonical_cbor", hx(enc(fc)),
			"hash_input_diag", diag(fhb), "hash_input_cbor", hx(fhb), "facet_hash", hx(facetHash(facet)),
			"interface", "hubfacets/interfaces/interface", "expected_conforms", true),
	})
}

// interfaceDocumentVectors are the canonical cases of
// hub.interface_documents.cases.
func interfaceDocumentVectors() O {
	mk := func(name, svc, meth string) []any {
		return ifaceDoc(name, "1.0.0", nil, list(service(0, svc, list(method(0, meth, tString, tBytes, nil, 0, nil)), nil)), nil)
	}
	ifA, ifB := mk("acme.renderer", "Renderer", "render"), mk("acme.printer", "Printer", "print")
	for _, i := range [][]any{ifA, ifB} {
		if e := validateIface(i); e != nil {
			panic(e)
		}
	}
	hashA := ifaceHash(ifA)
	encA, encB := enc(canonicalIface(ifA)), enc(canonicalIface(ifB))
	ifaceEntry := func(key string, i []any) O {
		c := canonicalIface(i)
		return o("name", key, "input", tj(i), "canonical_cbor", hx(enc(c)), "hash", hx(ifaceHash(i)))
	}
	// acme.charts implements A; the non-conforming one claims H(A) with a
	// method that takes an integer.
	charts := func(ifc []any, claim []byte, mutate func(svcs []any)) []any {
		c := canonicalIface(ifc)
		svcs := c[3].([]any)
		if mutate != nil {
			mutate(svcs)
		}
		return facetDoc(16, "acme.charts", "1.0.0", c[2].([]any), svcs, c[4].([]any), claim, nil, nil)
	}
	conforming := charts(ifA, hashA, nil)
	nonconforming := charts(ifA, hashA, func(svcs []any) {
		m := svcs[0].([]any)[2].([]any)[0].([]any)
		m[2] = tUint // the method's input
	})
	unclaiming := charts(ifA, nil, nil)
	for _, f := range [][]any{conforming, unclaiming} {
		if _, e := validateFacet(f); e != nil {
			panic(e)
		}
	}
	if conforms(conforming, ifA) != nil || conforms(nonconforming, ifA) == nil {
		panic("conformance of the vector facets")
	}
	facetEntry := func(key string, f []any, desc string) O {
		var impl any
		if f[pImplements] != nil {
			impl = hx(f[pImplements].([]byte))
		}
		return o("name", key, "description", desc, "input", tj(f), "canonical_cbor", hx(enc(canonicalFacet(f))), "implements", impl)
	}
	annotation := func(entries ...[]byte) (any, any) {
		if entries == nil {
			return nil, nil
		}
		xs := make([]any, len(entries))
		hs := make([]any, len(entries))
		for i, e := range entries {
			xs[i], hs[i] = e, hx(e)
		}
		return hs, hx(enc(xs))
	}
	row := func(facet string, entries [][]byte, left bool, before []string, result string, implements []byte, after []string, note string) O {
		var anno, annoCBOR any
		if !left {
			anno, annoCBOR = annotation(entries...)
			if entries == nil {
				anno, annoCBOR = []any{}, hx(enc([]any{}))
			}
		}
		var impl any
		if implements != nil {
			impl = hx(implements)
		}
		return o("claims", facet, "annotation", anno, "annotation_cbor", annoCBOR, "held_before", list(strs(before)...),
			"acme_charts", result, "implements", impl, "held_after", list(strs(after)...), "note", note)
	}
	zero := []byte{0x00}
	entries := []any{
		row("A", [][]byte{encA}, false, nil, "admitted", nil, []string{"A"}, "the node brings the document"),
		row("A", [][]byte{encA, encB}, false, nil, "admitted", nil, []string{"A"}, "an entry no facet claims is ignored"),
		row("A", nil, true, []string{"A"}, "admitted", nil, []string{"A"}, "the hub gained the document earlier"),
		row("A", nil, true, nil, "quarantined", hashA, nil, "no document anywhere"),
		row("A", [][]byte{encB}, false, nil, "quarantined", hashA, nil, "the document brought is another one"),
		row("A", [][]byte{zero}, false, nil, "quarantined", hashA, nil, "an entry that isn't a valid document is ignored"),
		row("none", [][]byte{encA}, false, nil, "admitted", nil, nil, "no facet claims it, so the hub keeps nothing"),
		row("nonconforming", [][]byte{encA}, false, nil, "quarantined", hashA, nil, "the facet claims H(A) but doesn't conform: the hub doesn't keep A for it"),
		row("nonconforming", nil, true, []string{"A"}, "quarantined", hashA, nil, "a document held before leaves when no listed facet claims it"),
	}
	return o("name", "hub/interface-documents", "description", "Gaining interface documents (hub.interface_documents.cases, annotation_documents, keep_while_claimed). In every row the node acme publishes one facet, acme.charts; its definition is the facet named by claims in facets: A conforms to interface A and implements H(A), none implements nothing, nonconforming implements H(A) but doesn't conform to A. annotation lists the entries of the schema annotation sparrow.interfaceDocuments as hex byte strings (null: the annotation is left out) and annotation_cbor is that array. held_before and held_after name the documents the hub holds as gained documents, by their name in interfaces, before the schema arrives and after the hub has checked it and dropped the documents no listed facet claims. acme_charts is admitted or quarantined; a quarantined facet reports its implements hash.",
		"spec", "hub.interface_documents", "type", "interface_documents_table",
		"interfaces", []any{ifaceEntry("A", ifA), ifaceEntry("B", ifB)},
		"facets", []any{
			facetEntry("A", conforming, "conforms to A, implements H(A)"),
			facetEntry("none", unclaiming, "implements nothing"),
			facetEntry("nonconforming", nonconforming, "implements H(A), its method takes an integer where A takes a string"),
		},
		"entries", entries)
}

func strs(xs []string) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = x
	}
	return out
}
