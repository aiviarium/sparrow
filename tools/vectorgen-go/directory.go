package main

// The sparrow.directory v1 interface (specs: sparrow/spec/directory/interface.heron).

const (
	dirEntry = 64 + iota
	dirEntries
	dirPrincipals
	dirSearch
	dirAvatar
)

func directoryTypes() []any {
	of := func(tag int, name string, t any) []any { return field(tag, name, t, ffOptional, nil) }
	rf := func(tag int, name string, t any) []any { return field(tag, name, t, 0, nil) }
	return list(
		structDef(dirEntry, "DirectoryEntry", list(
			rf(0, "principal", tString), rf(1, "name", tString), of(2, "avatar", tBytes), of(3, "groups", tList(tString)),
		), 0, nil),
		aliasDef(dirEntries, "DirectoryEntries", tList(dirEntry), nil),
		aliasDef(dirPrincipals, "Principals", tList(tString), nil),
		structDef(dirSearch, "DirectorySearch", list(
			rf(0, "text", tString), of(1, "kinds", tList(tString)), of(2, "limit", tUint),
		), 0, nil),
		structDef(dirAvatar, "Avatar", list(rf(0, "mediaType", tString), rf(1, "data", tBytes)), 0, nil),
	)
}

// directoryMethods are the methods of service 0 Directory. Every error they
// use is a core status code, so every errors list is empty.
func directoryMethods() []any {
	m := func(id int, name string, in, out any) []any { return method(id, name, in, out, nil, fIdempotent, nil) }
	return list(
		m(0, "self", tUnit, dirEntry),
		m(1, "lookup", dirPrincipals, dirEntries),
		m(2, "search", dirSearch, dirEntries),
		m(3, "avatar", tBytes, dirAvatar),
	)
}

func directoryIface() []any {
	return ifaceDoc("sparrow.directory", "1.0.0", directoryTypes(),
		list(service(0, "Directory", directoryMethods(), nil)), list())
}

func directoryVectors() O {
	iface := directoryIface()
	if e := validateIface(iface); e != nil {
		panic(e)
	}
	ic := canonicalIface(iface)
	return o("area", "directory", "vectors", []any{
		o("name", "directory/interface", "description", "The canonical interface document of sparrow.directory v1: types 64-68 (DirectoryEntry, DirectoryEntries, Principals, DirectorySearch, Avatar), no sigils, service 0 Directory with methods 0-3 (self, lookup, search, avatar), all idempotent (flag 0x1). An optional field has flag 0x1 and its plain type. The document is named sparrow.directory, version \"1.0.0\", carries no annotations, and its methods list no errors, since every error they use is a core code.",
			"spec", "directory.interface, schema.interfaces, schema.canonical_form", "type", "interface", "input", tj(iface), "canonical", tj(ic), "canonical_cbor", hx(enc(ic)),
			"hash", hx(ifaceHash(iface)), "expected_valid", true),
	})
}
