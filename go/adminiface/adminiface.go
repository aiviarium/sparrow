// Package adminiface defines sparrow.hub.admin v1, the standard hub
// administration interface (sparrow.hub_admin.interface), as schema
// values: the interface document, the facet a hub publishes for it, its
// type, method and sigil IDs.
//
// The definitions match the vectors in test-vectors/admin.json: every
// constructor returns a fresh copy that callers may modify.
package adminiface

import (
	"sync"

	"github.com/aiviarium/sparrow/go/schema"
)

// Name is the interface's and the facet's name; Version their version.
const (
	Name    = "sparrow.hub.admin"
	Version = "1.3.0"
)

// TypeIds (sparrow.hub_admin.interface.types).
const (
	TypeConfig           uint64 = 64
	TypeNodeConfig       uint64 = 65
	TypeLink             uint64 = 66
	TypeDial             uint64 = 67
	TypeSnapshot         uint64 = 68
	TypeCommitRequest    uint64 = 69
	TypeValidateRequest  uint64 = 70
	TypeProblem          uint64 = 71
	TypeProblems         uint64 = 72
	TypeSecret           uint64 = 73
	TypeNames            uint64 = 74
	TypeEvent            uint64 = 75
	TypeRevisionEvent    uint64 = 76
	TypeRevisionState    uint64 = 77
	TypeNodeEvent        uint64 = 78
	TypeNodeState        uint64 = 79
	TypeQuarantinedFacet uint64 = 80
	TypeGrant            uint64 = 81
	TypeLevel            uint64 = 82
	TypeSlice            uint64 = 83
	TypeMount            uint64 = 84
	TypeMountKey         uint64 = 85
	TypeMountLogin       uint64 = 86
)

// Field tags of the structs and variant tags of the unions.
const (
	ConfigNodes, ConfigDefaults, ConfigExtensions, ConfigGrants, ConfigSlices uint64 = 0, 1, 2, 3, 4

	NodeConfigLink, NodeConfigPeer, NodeConfigEnabled, NodeConfigExtensions uint64 = 0, 1, 2, 3

	LinkDial, LinkCredential, LinkMount uint64 = 0, 1, 2
	DialURL, DialPin, DialCredential    uint64 = 0, 1, 2

	SnapshotRevision, SnapshotConfig, SnapshotState, SnapshotConfirmInMs uint64 = 0, 1, 2, 3
	CommitBase, CommitConfig, CommitConfirmWithinMs                      uint64 = 0, 1, 2
	ValidateBase, ValidateConfig                                         uint64 = 0, 1
	ProblemPath, ProblemMessage                                          uint64 = 0, 1
	SecretName, SecretValue                                              uint64 = 0, 1

	EventSnapshot, EventRevision, EventNode                                                                  uint64 = 0, 1, 2
	RevisionEventRevision, RevisionEventState, RevisionEventConfirmInMs                                      uint64 = 0, 1, 2
	NodeEventNode, NodeEventRevision, NodeEventState, NodeEventMessage, NodeEventQuarantined, NodeEventSlice uint64 = 0, 1, 2, 3, 4, 5
	QuarantinedFacetFacet, QuarantinedFacetReason, QuarantinedFacetImplements                                uint64 = 0, 1, 2
	GrantPrincipal, GrantTarget, GrantLevel                                                                  uint64 = 0, 1, 2
	SliceScope                                                                                               uint64 = 0

	MountKey, MountLogin                              uint64 = 0, 1
	MountKeyURL, MountKeySecret, MountKeyPin          uint64 = 0, 1, 2
	MountLoginOrigin, MountLoginSource, MountLoginPin uint64 = 0, 1, 2
)

// Sigils: the enum values of RevisionState, NodeState and Level, all kind 0.
const (
	SigilPending    uint64 = 64
	SigilConfirmed  uint64 = 65
	SigilRolledBack uint64 = 66
	SigilConnected  uint64 = 67
	SigilOffline    uint64 = 68
	SigilDisabled   uint64 = 69
	SigilRemoved    uint64 = 70
	SigilView       uint64 = 71
	SigilUse        uint64 = 72
	SigilManage     uint64 = 73
)

// ServiceAdmin is the interface's only service.
const ServiceAdmin uint64 = 0

// MethodIds of service 0 Admin (sparrow.hub_admin.interface.methods).
const (
	MethodGet          uint64 = 0
	MethodValidate     uint64 = 1
	MethodCommit       uint64 = 2
	MethodConfirm      uint64 = 3
	MethodRollback     uint64 = 4
	MethodSetSecret    uint64 = 5
	MethodDeleteSecret uint64 = 6
	MethodListSecrets  uint64 = 7
	MethodWatch        uint64 = 8
)

// LevelAnnotation is the hint every method of the facet carries (sparrow.hub_admin.facet).
const LevelAnnotation = "sparrow.level"

var (
	named = schema.Named
	list  = schema.List
	mapOf = schema.MapOf
)

// opt is an optional field: flag 0x1 and its plain type (sparrow.hub_admin.interface).
func opt(tag uint64, name string, t schema.TypeRef) schema.Field {
	return schema.Field{Tag: tag, Name: name, Type: t, Flags: schema.FieldOptional, Annotations: schema.Annotations{}}
}

func req(tag uint64, name string, t schema.TypeRef) schema.Field {
	return schema.Field{Tag: tag, Name: name, Type: t, Annotations: schema.Annotations{}}
}

func strct(id uint64, name string, fields ...schema.Field) schema.TypeDef {
	return schema.TypeDef{Kind: schema.KindStruct, ID: id, Name: name, Fields: fields, Annotations: schema.Annotations{}}
}

func union(id uint64, name string, variants ...schema.Field) schema.TypeDef {
	return schema.TypeDef{Kind: schema.KindUnion, ID: id, Name: name, Fields: variants, Annotations: schema.Annotations{}}
}

func alias(id uint64, name string, target schema.TypeRef) schema.TypeDef {
	return schema.TypeDef{Kind: schema.KindAlias, ID: id, Name: name, Target: target, Annotations: schema.Annotations{}}
}

func enum(id uint64, name string, values ...uint64) schema.TypeDef {
	return schema.TypeDef{Kind: schema.KindEnum, ID: id, Name: name, Values: values, Annotations: schema.Annotations{}}
}

var (
	tString = named(schema.TypeString)
	tBytes  = named(schema.TypeBytes)
	tUint   = named(schema.TypeUint)
	tBool   = named(schema.TypeBool)
	tUnit   = named(schema.TypeUnit)
)

// Types returns types 64-86. An optional field has flag 0x1 and its plain
// type.
func Types() []schema.TypeDef {
	return []schema.TypeDef{
		strct(TypeConfig, "Config",
			req(0, "nodes", mapOf(tString, named(TypeNodeConfig))),
			opt(1, "defaults", mapOf(tBytes, tString)),
			opt(2, "extensions", mapOf(tString, tBytes)),
			opt(3, "grants", list(named(TypeGrant))),
			opt(4, "slices", mapOf(tString, named(TypeSlice)))),
		strct(TypeNodeConfig, "NodeConfig",
			req(0, "link", named(TypeLink)),
			opt(1, "peer", tBool),
			opt(2, "enabled", tBool),
			opt(3, "extensions", mapOf(tString, tBytes))),
		union(TypeLink, "Link", req(0, "dial", named(TypeDial)), req(1, "credential", tString), req(2, "mount", named(TypeMount))),
		strct(TypeDial, "Dial", req(0, "url", tString), req(1, "pin", tBytes), req(2, "credential", tString)),
		strct(TypeSnapshot, "Snapshot", req(0, "revision", tUint), req(1, "config", named(TypeConfig)), req(2, "state", named(TypeRevisionState)), opt(3, "confirmInMs", tUint)),
		strct(TypeCommitRequest, "CommitRequest", req(0, "base", tUint), req(1, "config", named(TypeConfig)), req(2, "confirmWithinMs", tUint)),
		strct(TypeValidateRequest, "ValidateRequest", req(0, "base", tUint), req(1, "config", named(TypeConfig))),
		strct(TypeProblem, "Problem", req(0, "path", list(tString)), req(1, "message", tString)),
		alias(TypeProblems, "Problems", list(named(TypeProblem))),
		strct(TypeSecret, "Secret", req(0, "name", tString), req(1, "value", tBytes)),
		alias(TypeNames, "Names", list(tString)),
		union(TypeEvent, "Event", req(0, "snapshot", named(TypeSnapshot)), req(1, "revision", named(TypeRevisionEvent)), req(2, "node", named(TypeNodeEvent))),
		strct(TypeRevisionEvent, "RevisionEvent", req(0, "revision", tUint), req(1, "state", named(TypeRevisionState)), opt(2, "confirmInMs", tUint)),
		enum(TypeRevisionState, "RevisionState", SigilPending, SigilConfirmed, SigilRolledBack),
		strct(TypeNodeEvent, "NodeEvent", req(0, "node", tString), req(1, "revision", tUint), req(2, "state", named(TypeNodeState)), opt(3, "message", tString), opt(4, "quarantined", list(named(TypeQuarantinedFacet))), opt(5, "slice", tString)),
		enum(TypeNodeState, "NodeState", SigilConnected, SigilOffline, SigilDisabled, SigilRemoved),
		strct(TypeQuarantinedFacet, "QuarantinedFacet", req(0, "facet", tString), req(1, "reason", tString), opt(2, "implements", tBytes)),
		strct(TypeGrant, "Grant", req(0, "principal", tString), req(1, "target", tString), req(2, "level", named(TypeLevel))),
		enum(TypeLevel, "Level", SigilView, SigilUse, SigilManage),
		strct(TypeSlice, "Slice", req(0, "scope", list(tString))),
		union(TypeMount, "Mount", req(0, "key", named(TypeMountKey)), req(1, "login", named(TypeMountLogin))),
		strct(TypeMountKey, "MountKey", req(0, "url", tString), req(1, "secret", tString), opt(2, "pin", tBytes)),
		strct(TypeMountLogin, "MountLogin", req(0, "origin", tString), req(1, "source", tString), opt(2, "pin", tBytes)),
	}
}

// Sigils returns sigils 64-73, all kind 0 (enum values), each named after
// its enum (sparrow.schema.interfaces).
func Sigils() []schema.Sigil {
	names := []string{
		"RevisionState.pending", "RevisionState.confirmed", "RevisionState.rolledBack",
		"NodeState.connected", "NodeState.offline", "NodeState.disabled", "NodeState.removed",
		"Level.view", "Level.use", "Level.manage",
	}
	out := make([]schema.Sigil, len(names))
	for i, n := range names {
		out[i] = schema.Sigil{ID: SigilPending + uint64(i), Name: n, Kind: schema.SigilEnumValue, Annotations: schema.Annotations{}}
	}
	return out
}

// Methods returns methods 0-8 of service 0, each with the given
// annotations (nil for none). Every error the methods name is a core status
// code, so every errors list is empty.
func Methods(ann schema.Annotations) []schema.Method {
	idem := schema.MethodIdempotent
	m := func(id uint64, name string, in, out schema.TypeRef, flags uint64) schema.Method {
		a := schema.Annotations{}
		for k, v := range ann {
			a[k] = v
		}
		return schema.Method{ID: id, Name: name, Input: in, Output: out, Errors: []uint64{}, Flags: flags, Annotations: a}
	}
	return []schema.Method{
		m(MethodGet, "get", tUnit, named(TypeSnapshot), idem),
		m(MethodValidate, "validate", named(TypeValidateRequest), named(TypeProblems), idem),
		m(MethodCommit, "commit", named(TypeCommitRequest), tUint, 0),
		m(MethodConfirm, "confirm", tUint, tUnit, idem),
		m(MethodRollback, "rollback", tUint, tUint, 0),
		m(MethodSetSecret, "setSecret", named(TypeSecret), tUnit, 0),
		m(MethodDeleteSecret, "deleteSecret", tString, tUnit, idem),
		m(MethodListSecrets, "listSecrets", tUnit, named(TypeNames), idem),
		m(MethodWatch, "watch", tUnit, schema.Stream(named(TypeEvent)), schema.MethodOutputEnd),
	}
}

// Interface returns the interface document sparrow.hub.admin 1.3.0. It
// carries no annotations; Facet adds the sparrow.level hint.
func Interface() *schema.Interface {
	return &schema.Interface{
		Name:    Name,
		Version: Version,
		Types:   Types(),
		Services: []schema.Service{{
			ID: ServiceAdmin, Name: "Admin", Methods: Methods(nil), Annotations: schema.Annotations{},
		}},
		Sigils: Sigils(),
	}
}

var ifaceHash = sync.OnceValue(func() []byte {
	h, err := Interface().Hash()
	if err != nil {
		panic(err)
	}
	return h
})

// InterfaceHash returns the interface hash, the value of `implements` in
// the facet.
func InterfaceHash() []byte { return append([]byte{}, ifaceHash()...) }

// manage is the CBOR text "manage".
var manage = []byte{0x66, 'm', 'a', 'n', 'a', 'g', 'e'}

// SliceFacetPrefix starts the name of the facet a hub publishes for each
// slice of its document: SliceFacetPrefix + the slice ID.
const SliceFacetPrefix = "sparrow.hub.slice."

// Facet returns the facet a hub publishes under the given facet ID: name
// sparrow.hub.admin, version 1.3.0, implementing Interface, with the hint
// annotation "sparrow.level": "manage" on every method (sparrow.hub_admin.facet).
func Facet(id uint64) *schema.Facet { return facetNamed(id, Name) }

// SliceFacet returns the facet of a slice: the same facet as Facet under the
// name SliceFacetPrefix + sliceID, implementing the same interface.
func SliceFacet(id uint64, sliceID string) *schema.Facet {
	return facetNamed(id, SliceFacetPrefix+sliceID)
}

func facetNamed(id uint64, name string) *schema.Facet {
	return &schema.Facet{
		ID:      id,
		Name:    name,
		Version: Version,
		Types:   Types(),
		Services: []schema.Service{{
			ID: ServiceAdmin, Name: "Admin",
			Methods:     Methods(schema.Annotations{LevelAnnotation: manage}),
			Annotations: schema.Annotations{},
		}},
		Sigils:      Sigils(),
		Implements:  InterfaceHash(),
		Retired:     []schema.Retired{},
		Annotations: schema.Annotations{},
	}
}
