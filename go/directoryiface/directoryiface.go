// Package directoryiface defines sparrow.directory v1, the standard
// directory interface (specs: sparrow/spec/directory/interface.heron), as
// schema values: the interface document, its type, service and method IDs.
// A directory is a node facet; the hub implements none.
//
// The definitions match the vectors in test-vectors/directory.json: every
// constructor returns a fresh copy that callers may modify.
package directoryiface

import (
	"sync"

	"github.com/aiviarium/sparrow/go/schema"
)

// Name is the interface's name; Version its version.
const (
	Name    = "sparrow.directory"
	Version = "1.0.0"
)

// TypeIds.
const (
	TypeDirectoryEntry   uint64 = 64
	TypeDirectoryEntries uint64 = 65
	TypePrincipals       uint64 = 66
	TypeDirectorySearch  uint64 = 67
	TypeAvatar           uint64 = 68
)

// Field tags of the structs.
const (
	EntryPrincipal, EntryName, EntryAvatar, EntryGroups uint64 = 0, 1, 2, 3
	SearchText, SearchKinds, SearchLimit                uint64 = 0, 1, 2
	AvatarMediaType, AvatarData                         uint64 = 0, 1
)

// ServiceDirectory is the interface's only service.
const ServiceDirectory uint64 = 0

// MethodIds of service 0 Directory.
const (
	MethodSelf   uint64 = 0
	MethodLookup uint64 = 1
	MethodSearch uint64 = 2
	MethodAvatar uint64 = 3
)

// Limits the spec states.
const (
	MaxLookup       = 256
	DefaultSearch   = 20
	MaxSearch       = 100
	MaxAvatarBytes  = 64 << 10
	AvatarHashFirst = 0x01 // the first byte of an avatar hash, followed by the SHA-256 of the image
)

var (
	named = schema.Named
	list  = schema.List
)

func opt(tag uint64, name string, t schema.TypeRef) schema.Field {
	return schema.Field{Tag: tag, Name: name, Type: t, Flags: schema.FieldOptional, Annotations: schema.Annotations{}}
}

func req(tag uint64, name string, t schema.TypeRef) schema.Field {
	return schema.Field{Tag: tag, Name: name, Type: t, Annotations: schema.Annotations{}}
}

func strct(id uint64, name string, fields ...schema.Field) schema.TypeDef {
	return schema.TypeDef{Kind: schema.KindStruct, ID: id, Name: name, Fields: fields, Annotations: schema.Annotations{}}
}

func alias(id uint64, name string, target schema.TypeRef) schema.TypeDef {
	return schema.TypeDef{Kind: schema.KindAlias, ID: id, Name: name, Target: target, Annotations: schema.Annotations{}}
}

var (
	tString = named(schema.TypeString)
	tBytes  = named(schema.TypeBytes)
	tUint   = named(schema.TypeUint)
	tUnit   = named(schema.TypeUnit)
)

// Types returns types 64-68. An optional field has flag 0x1 and its plain
// type.
func Types() []schema.TypeDef {
	return []schema.TypeDef{
		strct(TypeDirectoryEntry, "DirectoryEntry",
			req(0, "principal", tString),
			req(1, "name", tString),
			opt(2, "avatar", tBytes),
			opt(3, "groups", list(tString))),
		alias(TypeDirectoryEntries, "DirectoryEntries", list(named(TypeDirectoryEntry))),
		alias(TypePrincipals, "Principals", list(tString)),
		strct(TypeDirectorySearch, "DirectorySearch",
			req(0, "text", tString),
			opt(1, "kinds", list(tString)),
			opt(2, "limit", tUint)),
		strct(TypeAvatar, "Avatar",
			req(0, "mediaType", tString),
			req(1, "data", tBytes)),
	}
}

// Methods returns methods 0-3 of service 0, all idempotent. Every error the
// methods name is a core status code, so every errors list is empty.
func Methods() []schema.Method {
	idem := schema.MethodIdempotent
	m := func(id uint64, name string, in, out schema.TypeRef) schema.Method {
		return schema.Method{ID: id, Name: name, Input: in, Output: out, Errors: []uint64{}, Flags: idem, Annotations: schema.Annotations{}}
	}
	return []schema.Method{
		m(MethodSelf, "self", tUnit, named(TypeDirectoryEntry)),
		m(MethodLookup, "lookup", named(TypePrincipals), named(TypeDirectoryEntries)),
		m(MethodSearch, "search", named(TypeDirectorySearch), named(TypeDirectoryEntries)),
		m(MethodAvatar, "avatar", tBytes, named(TypeAvatar)),
	}
}

// Interface returns the interface document sparrow.directory 1.0.0. It
// carries no annotations and no sigils.
func Interface() *schema.Interface {
	return &schema.Interface{
		Name:    Name,
		Version: Version,
		Types:   Types(),
		Services: []schema.Service{{
			ID: ServiceDirectory, Name: "Directory", Methods: Methods(), Annotations: schema.Annotations{},
		}},
		Sigils: []schema.Sigil{},
	}
}

var ifaceHash = sync.OnceValue(func() []byte {
	h, err := Interface().Hash()
	if err != nil {
		panic(err)
	}
	return h
})

// InterfaceHash returns the interface hash, the value of `implements` in a
// directory facet.
func InterfaceHash() []byte { return append([]byte{}, ifaceHash()...) }
