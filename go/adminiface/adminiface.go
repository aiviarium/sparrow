// Package adminiface defines sparrow.hub.admin v1, the standard hub
// administration interface (sparrow.hub_admin.interface): the interface
// document, written in Sparrow in heron/index.spar and embedded as the
// document heron/generate.sh writes, the facet a hub publishes for it, and
// its type, method and sigil IDs.
//
// The definitions match the vectors in test-vectors/admin.json: every
// constructor returns a fresh copy that callers may modify.
package adminiface

import (
	_ "embed"
	"sync"

	"github.com/aiviarium/sparrow/go/schema"
)

// Name is the interface's and the facet's name; Version their version.
const (
	Name    = "sparrow.hub.admin"
	Version = "1.4.0"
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
	TypeHosting          uint64 = 87
	TypeProtocol         uint64 = 88
	TypeBridge           uint64 = 89
	TypeEndpoint         uint64 = 90
)

// Field tags of the structs and variant tags of the unions.
const (
	ConfigNodes, ConfigDefaults, ConfigExtensions, ConfigGrants, ConfigSlices, ConfigHost uint64 = 0, 1, 2, 3, 4, 5

	NodeConfigLink, NodeConfigPeer, NodeConfigEnabled, NodeConfigExtensions uint64 = 0, 1, 2, 3

	LinkDial, LinkCredential, LinkMount, LinkBridge uint64 = 0, 1, 2, 3
	DialURL, DialPin, DialCredential                uint64 = 0, 1, 2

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

	HostingProtocols, HostingAnonymousRate, HostingTrustForwarded                uint64 = 0, 1, 2
	BridgeProtocol, BridgeAt, BridgeFacet, BridgeSecret, BridgeHeader, BridgePin uint64 = 0, 1, 2, 3, 4, 5
	EndpointURL, EndpointCommand                                                 uint64 = 0, 1
)

// Sigils: the enum values of RevisionState, NodeState, Level and Protocol,
// all kind 0.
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
	SigilHTTP       uint64 = 74
	SigilJSONRPC    uint64 = 75
	SigilGRPC       uint64 = 76
	SigilGRPCWeb    uint64 = 77
	SigilConnect    uint64 = 78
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

// document is the interface's canonical document, generated from
// heron/index.spar by heron/generate.sh.
//
//go:embed sparrow.hub.admin.sparrow
var document []byte

var decoded = sync.OnceValue(func() *schema.Interface {
	i, err := schema.DecodeInterface(document)
	if err != nil {
		panic(err)
	}
	return i
})

// Types returns types 64-90. An optional field has flag 0x1 and its plain
// type.
func Types() []schema.TypeDef { return Interface().Types }

// Sigils returns sigils 64-78, all kind 0 (enum values), each named after
// its enum (sparrow.schema.interfaces).
func Sigils() []schema.Sigil { return Interface().Sigils }

// Methods returns methods 0-8 of service 0, each with the given
// annotations (nil for none). Every error the methods name is a core status
// code, so every errors list is empty.
func Methods(ann schema.Annotations) []schema.Method {
	ms := Interface().Services[0].Methods
	for i := range ms {
		ms[i].Annotations = schema.Annotations{}
		for k, v := range ann {
			ms[i].Annotations[k] = v
		}
		if ms[i].Errors == nil {
			ms[i].Errors = []uint64{}
		}
	}
	return ms
}

// Interface returns the interface document sparrow.hub.admin 1.4.0, written
// in Sparrow in heron/index.spar. It carries no annotations; Facet adds the
// sparrow.level hint.
func Interface() *schema.Interface { return decoded().Clone() }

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
// sparrow.hub.admin, version 1.4.0, implementing Interface, with the hint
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
