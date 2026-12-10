package gen

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/aiviarium/sparrow/go/bridge/httphost"
	"github.com/aiviarium/sparrow/go/bridge/jsonrpchost"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/rpc"
	"github.com/aiviarium/sparrow/go/schema"
)

// The targets that write what a tree's APIs are exported as for outside
// tooling, each on request alone (sparrow.language.exports): the `.proto`
// files, the canonical form of the Sparrow facets, the CDDL of the formats,
// and for each facet the OpenAPI and OpenRPC documents the hub's HTTP and
// JSON-RPC bridges would answer.
const (
	protoDir   = ".heron/proto"
	sparrowDir = ".heron/sparrow"
	cddlDir    = ".heron/cddl"
	openAPIDir = ".heron/openapi"
	openRPCDir = ".heron/openrpc"
)

func registerAPI(r *registry.Registry) {
	add := func(target string, generate func(*Input) ([]registry.GeneratedFile, error)) {
		err := r.SetGenerator(registry.Generator{Path: "gen." + target, Target: target, OnRequest: true,
			Generate: func(ctx context.Context, in any) ([]registry.GeneratedFile, error) { return generate(in.(*Input)) }})
		if err != nil {
			panic(err)
		}
	}
	add("proto", func(in *Input) ([]registry.GeneratedFile, error) {
		var out []registry.GeneratedFile
		for _, f := range rpc.Build(in.Tree, in.Checker).ProtoFiles() {
			out = append(out, registry.GeneratedFile{Path: protoDir + "/" + f.Path, Content: f.Content, Ignored: true})
		}
		return out, nil
	})
	add("sparrow", func(in *Input) ([]registry.GeneratedFile, error) {
		m := rpc.Build(in.Tree, in.Checker)
		files, err := m.SparrowFiles()
		if err != nil {
			return nil, err
		}
		var out []registry.GeneratedFile
		for _, f := range files {
			out = append(out, registry.GeneratedFile{Path: sparrowDir + "/" + f.Path, Content: f.Content, Ignored: true})
		}
		// sparrow.lock records each facet as released, beside the entry
		// file, and is committed with the tree.
		lock, err := m.SparrowLockFor()
		if err != nil {
			return nil, err
		}
		if lock != nil && in.Tree.Entry != nil {
			rel, err := filepath.Rel(in.Dir, filepath.Join(in.Tree.Entry.ID.Dir(), rpc.SparrowLockFile))
			if err == nil && !strings.HasPrefix(rel, "..") {
				out = append(out, registry.GeneratedFile{Path: filepath.ToSlash(rel), Content: lock})
			}
		}
		return out, nil
	})
	add("cddl", func(in *Input) ([]registry.GeneratedFile, error) {
		var out []registry.GeneratedFile
		for _, f := range rpc.Formats(in.Tree, in.Checker).Formats {
			out = append(out, registry.GeneratedFile{Path: cddlDir + "/" + f.Name + ".cddl", Content: []byte(f.CDDL()), Ignored: true})
		}
		return out, nil
	})
	// The documents are the bridges' own builders over the facet's schema,
	// so a file and a hub's answer for the facet agree. A facet is open to
	// anonymous callers only as its hub's operator chooses, so the OpenAPI
	// document asks for a bearer token alone.
	add("openapi", func(in *Input) ([]registry.GeneratedFile, error) {
		return facetDocuments(in, openAPIDir, func(sc *schema.Schema) map[string]any { return httphost.OpenAPI(sc, false, nil) })
	})
	add("openrpc", func(in *Input) ([]registry.GeneratedFile, error) {
		return facetDocuments(in, openRPCDir, func(sc *schema.Schema) map[string]any { return jsonrpchost.OpenRPC(sc, sc.Name) })
	})
}

// facetDocuments writes one JSON document for each facet of the tree, from
// the schema that holds that facet alone, named after it; a document with no
// methods, as the OpenRPC document of a facet with no calls, isn't written.
func facetDocuments(in *Input, dir string, build func(*schema.Schema) map[string]any) ([]registry.GeneratedFile, error) {
	var out []registry.GeneratedFile
	for _, f := range rpc.Build(in.Tree, in.Checker).Facets {
		if f.Def == nil {
			continue
		}
		sc := (&schema.Schema{Format: schema.Format, Name: f.Name, Version: f.Version, Annotations: schema.Annotations{},
			Facets: []schema.Facet{*f.Def}}).Canonical()
		doc := build(sc)
		if methods, ok := doc["methods"].([]any); ok && len(methods) == 0 {
			continue
		}
		b, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return nil, err
		}
		out = append(out, registry.GeneratedFile{Path: dir + "/" + f.Name + ".json", Content: append(b, '\n'), Ignored: true})
	}
	return out, nil
}
