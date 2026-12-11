// Package filesiface defines sparrow.files v1, the standard interface by
// which a facet offers the files and folders it keeps, by their paths (spec:
// spec/sparrow/files): the interface document, generated from the spec's own
// contract by heron/generate.sh and embedded, and its type, service and
// method IDs. A files facet is a node facet; the hub implements none.
//
// The definitions match the vectors in test-vectors/files.json: every
// constructor returns a fresh copy that callers may modify.
package filesiface

import (
	_ "embed"
	"sync"

	"github.com/aiviarium/sparrow/go/schema"
)

// Name is the interface's name; Version its version.
const (
	Name    = "sparrow.files"
	Version = "1.0.0"
)

// TypeIds of the interface's types.
const (
	TypeFileType uint64 = 64 + iota
	TypeFileStat
	TypeFileEntry
	TypeFileEntries
	TypeChangeKind
	TypeFileChange
	TypeStatInput
	TypeListInput
	TypeReadInput
	TypeWriteInput
	TypeMakeDirectoryInput
	TypeDeleteInput
	TypeRenameInput
	TypeWatchInput
)

// ServiceFiles is the interface's only service.
const ServiceFiles uint64 = 0

// MethodIds of service 0 Files.
const (
	MethodStat uint64 = iota
	MethodList
	MethodRead
	MethodWrite
	MethodMakeDirectory
	MethodDelete
	MethodRename
	MethodWatch
)

//go:embed sparrow.files.sparrow
var document []byte

var decoded = sync.OnceValue(func() *schema.Interface {
	i, err := schema.DecodeInterface(document)
	if err != nil {
		panic(err)
	}
	return i
})

// Interface returns the interface document sparrow.files 1.0.0, written in
// Sparrow in spec/sparrow/files/contract.spar. It carries no annotations.
func Interface() *schema.Interface { return decoded().Clone() }

var ifaceHash = sync.OnceValue(func() []byte {
	h, err := Interface().Hash()
	if err != nil {
		panic(err)
	}
	return h
})

// InterfaceHash returns the interface hash, the value of `implements` in a
// files facet.
func InterfaceHash() []byte { return append([]byte{}, ifaceHash()...) }

// Implements reports whether f claims the interface.
func Implements(f *schema.Facet) bool { return string(f.Implements) == string(ifaceHash()) }
