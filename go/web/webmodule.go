// Web modules (sparrow.web.modules): the web.module and web.file kinds of
// an asset manifest, and the modules a web client with a host API version
// accepts. The client, not the hub, enforces the scope of module ids
// (module_ids): it skips a module that breaks a rule and tells the
// application that embeds it (skipped_modules), and nothing is sent to the
// hub.

package web

import (
	"fmt"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
)

// Kinds of the web assets (sparrow.web.modules.module_entries).
const (
	// KindModule is a web module: a single-file ES module whose default
	// export is a factory, named by its entry's name.
	KindModule = "web.module"
	// KindFile is a file only a module uses, reached through a module's
	// files (sparrow.web.modules.file_entries).
	KindFile = "web.file"
)

// Module is a web module a client may load: one web.module entry of its
// facet's manifest, with the fields the web_module format defines for its
// meta. The entry's name is the module's id.
type Module struct {
	// Facet is the name of the facet that ships it, as listed.
	Facet   string
	ID      string
	Version string
	HostAPI string
	Load    string // "eager" (default) or "lazy"
	Deps    []string
	Hash    []byte
	// Files maps each path the module asks the host API for to the hash of
	// a web.file entry of the same manifest.
	Files map[string][]byte
}

// Rejection is a module a client skips, with the reason it reports to the
// application that embeds it (sparrow.web.modules.skipped_modules).
type Rejection struct {
	Facet, ID, Version, Reason string
}

// ReasonHostAPI is why a client skips a module whose hostApi range does not
// include its own host API version (sparrow.web.modules.host_api_range).
const ReasonHostAPI = "host_api_mismatch"

// ModulesOf returns the web modules of a facet's manifest (the kinds
// web.module of its entries): every module whose fields and name follow
// their rules, and the modules it skips with why. Entries of other kinds
// are ignored (sparrow.assets.manifests.unknown_kinds).
func ModulesOf(facet string, m *Manifest) (mods []*Module, rejected []Rejection) {
	fileHashes := map[string]bool{} // the manifest's web.file entries, by hash
	for i := range m.Assets {
		if m.Assets[i].Kind == KindFile {
			fileHashes[string(m.Assets[i].Hash)] = true
		}
	}
	for i := range m.Assets {
		e := &m.Assets[i]
		if e.Kind != KindModule {
			continue
		}
		mod, reason := moduleOf(facet, e, fileHashes)
		if mod == nil {
			rejected = append(rejected, Rejection{Facet: facet, ID: e.Name, Reason: reason})
			continue
		}
		mods = append(mods, mod)
	}
	return mods, rejected
}

// moduleOf reads one web.module entry. It returns the module, or the reason
// the client skips it (sparrow.web.modules.skipped_modules).
func moduleOf(facet string, e *AssetEntry, fileHashes map[string]bool) (*Module, string) {
	bad := func(f string, args ...any) string {
		return "invalid_module: " + fmt.Sprintf(f, args...)
	}
	if !isAssetHash(e.Hash) {
		return nil, bad("module %s: hash must be 0x01 || SHA-256", e.Name)
	}
	if e.MediaType != "text/javascript" {
		return nil, bad("module %s: media type is %q, want \"text/javascript\" (sparrow.web.modules.module_entries)", e.Name, e.MediaType)
	}
	if e.Name == "" {
		return nil, bad("a web.module entry has no name (sparrow.web.modules.module_entries)")
	}
	if !names.IsModuleID(e.Name) || !names.ModuleInFacet(facet, e.Name) {
		return nil, bad("facet %s may not ship module %q (sparrow.web.modules.module_ids)", facet, e.Name)
	}
	mod := &Module{Facet: facet, ID: e.Name, HostAPI: "", Load: "eager", Hash: e.Hash, Files: map[string][]byte{}}
	if len(e.Meta) == 0 {
		return nil, bad("module %s has no meta (sparrow.web.modules.module_entries)", e.Name)
	}
	if err := cbor.Validate(e.Meta, cbor.Options{NoFloats: true}); err != nil {
		return nil, bad("module %s: meta: %v", e.Name, err)
	}
	d := cbor.NewDecoder(e.Meta)
	n, err := d.MapHead()
	if err != nil {
		return nil, bad("module %s: meta is a map", e.Name)
	}
	for i := 0; i < n; i++ {
		k, err := d.Text()
		if err != nil {
			return nil, bad("module %s: meta keys are text", mod.ID)
		}
		switch k {
		case "version":
			if mod.Version, err = d.Text(); err != nil {
				return nil, bad("module %s: version must be text", mod.ID)
			}
		case "hostApi":
			if mod.HostAPI, err = d.Text(); err != nil {
				return nil, bad("module %s: hostApi must be text", mod.ID)
			}
		case "deps":
			var length int
			if length, err = d.ArrayHead(); err != nil {
				return nil, bad("module %s: deps must be a list of module ids", mod.ID)
			}
			mod.Deps = []string{}
			for j := 0; j < length; j++ {
				var s string
				if s, err = d.Text(); err != nil || !names.IsModuleID(s) {
					return nil, bad("module %s: deps must be a list of module ids", mod.ID)
				}
				mod.Deps = append(mod.Deps, s)
			}
		case "load":
			if mod.Load, err = d.Text(); err != nil {
				return nil, bad("module %s: load must be text", mod.ID)
			}
			if mod.Load != "eager" && mod.Load != "lazy" {
				return nil, bad("module %s: load must be \"eager\" or \"lazy\"", mod.ID)
			}
		case "files":
			var length int
			if length, err = d.MapHead(); err != nil {
				return nil, bad("module %s: files must be a map of path to hash", mod.ID)
			}
			for j := 0; j < length; j++ {
				var path string
				var h []byte
				if path, err = d.Text(); err != nil {
					return nil, bad("module %s: files keys are paths", mod.ID)
				}
				if h, err = d.Bytes(); err != nil || !isAssetHash(h) {
					return nil, bad("module %s: files must map paths to hashes in the hash format", mod.ID)
				}
				if !fileHashes[string(h)] {
					return nil, bad("module %s: file %q names no web.file entry of the manifest (sparrow.web.modules.module_entries)", mod.ID, path)
				}
				mod.Files[path] = h
			}
		default:
			if err = d.Skip(); err != nil {
				return nil, bad("module %s: meta: %v", mod.ID, err)
			}
		}
	}
	if mod.Version == "" {
		return nil, bad("module %s has no version (sparrow.web.modules.module_entries)", mod.ID)
	}
	if _, err := ParseVersion(mod.Version); err != nil {
		return nil, bad("module %s: %v", mod.ID, err)
	}
	if mod.HostAPI == "" {
		return nil, bad("module %s has no hostApi (sparrow.web.modules.module_entries)", mod.ID)
	}
	if _, err := ParseRange(mod.HostAPI); err != nil {
		return nil, bad("module %s: hostApi: %v", mod.ID, err)
	}
	return mod, ""
}

// Accept returns the web modules a client with host API version hostAPI
// loads from a schema's manifests, and the ones it skips, with the reason
// each skip reports. manifests holds the manifests by the base64url form of
// their hashes, as the client fetched them (sparrow.assets.using.own_host);
// a facet whose manifest the client does not hold contributes nothing, as
// one it could not fetch or decode.
func Accept(sc *schema.Schema, manifests map[string]*Manifest, hostAPI string) (accepted []*Module, rejected []Rejection) {
	for i := range sc.Facets {
		f := &sc.Facets[i]
		if f.ID < schema.FirstFreeFacetID {
			// A reserved facet this spec does not define is ignored
			// (schema.ids.unknown_reserved_facets).
			continue
		}
		h, ok, err := ManifestHash(f)
		if err != nil || !ok {
			// A malformed reference reaches nothing: the hub refuses such a
			// facet, so a client meets one only in a schema it did not check.
			continue
		}
		m := manifests[EncodeHash(h)]
		if m == nil {
			continue
		}
		mods, rej := ModulesOf(f.Name, m)
		rejected = append(rejected, rej...)
		for _, mod := range mods {
			if r, err := ParseRange(mod.HostAPI); err != nil || !r.Contains(hostAPI) {
				rejected = append(rejected, Rejection{Facet: mod.Facet, ID: mod.ID, Version: mod.Version, Reason: ReasonHostAPI})
				continue
			}
			accepted = append(accepted, mod)
		}
	}
	return accepted, rejected
}
