package gen

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/rpc"
)

// The targets that write what a tree's APIs are exported as for outside
// tooling, each on request alone (sparrow.language.exports): the `.proto`
// files, the canonical form of the Sparrow facets, and the CDDL of the
// formats.
const (
	protoDir   = ".heron/proto"
	sparrowDir = ".heron/sparrow"
	cddlDir    = ".heron/cddl"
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
}
