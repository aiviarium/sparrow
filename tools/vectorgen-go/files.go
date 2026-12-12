package main

// The sparrow.files v1 interface (spec: spec/sparrow/files/contract.spar).

const (
	ftFileType = 64 + iota
	ftFileStat
	ftFileEntry
	ftFileEntries
	ftChangeKind
	ftFileChange
	ftStatInput
	ftListInput
	ftReadInput
	ftWriteInput
	ftMakeDirectoryInput
	ftDeleteInput
	ftRenameInput
	ftWatchInput
)

func filesTypes() (types, sigils []any) {
	opt := ffOptional
	types = list(
		enumDef(ftFileType, "FileType", list(64, 65), nil),
		structDef(ftFileStat, "FileStat", list(
			field(0, "type", ftFileType, 0, nil),
			field(1, "size", tUint, 0, nil),
			field(2, "modified", tTimestamp, 0, nil),
			field(3, "created", tTimestamp, opt, nil),
			field(4, "readonly", tBool, opt, nil),
			field(5, "link", tBool, opt, nil),
			field(6, "mediaType", tString, opt, nil),
			field(7, "revision", tString, opt, nil),
		), 0, nil),
		structDef(ftFileEntry, "FileEntry", list(
			field(0, "name", tString, 0, nil),
			field(1, "type", ftFileType, 0, nil),
			field(2, "size", tUint, opt, nil),
			field(3, "modified", tTimestamp, opt, nil),
			field(4, "link", tBool, opt, nil),
		), 0, nil),
		aliasDef(ftFileEntries, "FileEntries", tList(ftFileEntry), nil),
		enumDef(ftChangeKind, "ChangeKind", list(66, 67, 68), nil),
		structDef(ftFileChange, "FileChange", list(
			field(0, "kind", ftChangeKind, 0, nil),
			field(1, "path", tString, 0, nil),
		), 0, nil),
		structDef(ftStatInput, "StatInput", list(
			field(0, "path", tString, 0, nil),
		), 0, nil),
		structDef(ftListInput, "ListInput", list(
			field(0, "path", tString, 0, nil),
		), 0, nil),
		structDef(ftReadInput, "ReadInput", list(
			field(0, "path", tString, 0, nil),
			field(1, "offset", tUint, opt, nil),
			field(2, "length", tUint, opt, nil),
		), 0, nil),
		structDef(ftWriteInput, "WriteInput", list(
			field(0, "path", tString, 0, nil),
			field(1, "data", tByteStream(), 0, nil),
			field(2, "create", tBool, opt, nil),
			field(3, "overwrite", tBool, opt, nil),
			field(4, "revision", tString, opt, nil),
		), 0, nil),
		structDef(ftMakeDirectoryInput, "MakeDirectoryInput", list(
			field(0, "path", tString, 0, nil),
		), 0, nil),
		structDef(ftDeleteInput, "DeleteInput", list(
			field(0, "path", tString, 0, nil),
			field(1, "recursive", tBool, opt, nil),
		), 0, nil),
		structDef(ftRenameInput, "RenameInput", list(
			field(0, "from", tString, 0, nil),
			field(1, "to", tString, 0, nil),
			field(2, "overwrite", tBool, opt, nil),
		), 0, nil),
		structDef(ftWatchInput, "WatchInput", list(
			field(0, "path", tString, 0, nil),
			field(1, "recursive", tBool, opt, nil),
		), 0, nil),
	)
	sigils = list(
		sigil(64, "FileType.file", 0, nil),
		sigil(65, "FileType.directory", 0, nil),
		sigil(66, "ChangeKind.created", 0, nil),
		sigil(67, "ChangeKind.changed", 0, nil),
		sigil(68, "ChangeKind.deleted", 0, nil),
	)
	return
}

// filesMethods are the methods of service 0 Files. Every error they use is a
// core status code, so every errors list is empty.
func filesMethods() []any {
	return list(
		method(0, "stat", ftStatInput, ftFileStat, nil, fIdempotent, nil),
		method(1, "list", ftListInput, ftFileEntries, nil, fIdempotent, nil),
		method(2, "read", ftReadInput, tByteStream(), nil, fIdempotent|fOutputEnd, nil),
		method(3, "write", ftWriteInput, ftFileStat, nil, fInputEnd, nil),
		method(4, "makeDirectory", ftMakeDirectoryInput, tUnit, nil, 0, nil),
		method(5, "delete", ftDeleteInput, tUnit, nil, 0, nil),
		method(6, "rename", ftRenameInput, tUnit, nil, 0, nil),
		method(7, "watch", ftWatchInput, tStream(ftFileChange), nil, fOutputEnd, nil),
	)
}

func filesIface() []any {
	types, sigils := filesTypes()
	return ifaceDoc("sparrow.files", "1.1.0", types, list(service(0, "Files", filesMethods(), nil)), sigils)
}

func filesVectors() O {
	iface := filesIface()
	if e := validateIface(iface); e != nil {
		panic(e)
	}
	ic := canonicalIface(iface)
	return o("area", "files", "vectors", []any{
		o("name", "files/interface", "description", "The canonical interface document of sparrow.files v1: types 64-77 (FileType, FileStat, FileEntry, FileEntries, ChangeKind, FileChange, and the method inputs StatInput, ListInput, ReadInput, WriteInput, MakeDirectoryInput, DeleteInput, RenameInput, WatchInput), the sigils 64-68 of the enums FileType (file, directory) and ChangeKind (created, changed, deleted), and service 0 Files with methods 0 stat, 1 list (idempotent, flag 0x1), 2 read (idempotent and output end, 0x11, answering with a byte stream), 3 write (input end, 0x8, its WriteInput carrying the data as a byte stream field), 4 makeDirectory, 5 delete, 6 rename (no flags) and 7 watch (output end, 0x10, a stream of FileChange). An optional field has flag 0x1 and its plain type. The document is named sparrow.files, version \"1.1.0\", carries no annotations, and its methods list no errors, since every error they use is a core code.",
			"spec", "files.interface_document, schema.interfaces, schema.canonical_form", "type", "interface", "input", tj(iface), "canonical", tj(ic), "canonical_cbor", hx(enc(ic)),
			"hash", hx(ifaceHash(iface)), "expected_valid", true),
	})
}
