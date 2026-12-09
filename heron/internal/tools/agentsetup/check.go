package agentsetup

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/diag"
	"github.com/aiviarium/sparrow/heron/internal/core/gen"
)

// StaleDiagnostics reports the files `heron agents` manages that were edited
// by hand or left stale in dir. It reads dir's manifest, and returns nothing
// when there's none or the tree can't be checked. Only `heron check` runs it,
// never the language server.
func StaleDiagnostics(dir string) diag.List {
	m, ok, err := ReadManifest(dir)
	if err != nil || !ok {
		return nil
	}
	in, _, diags, err := loadTree(dir, ".", m.Profile)
	if err != nil || diags.HasErrors() {
		return nil
	}
	in.Agents = m.Agents
	in.Level = m.Level
	in.Packs = m.Packs
	in.CopyLinks = runtime.GOOS == "windows"
	in.Warn = func(string) {}
	p, err := compute(*in)
	if err != nil {
		return nil
	}
	var out diag.List
	edited := map[string]bool{}
	for file, e := range m.Files {
		if e.Kind != KindManaged {
			continue
		}
		got, ok := currentHash(dir, file)
		if !ok || got != e.Hash {
			edited[file] = true
			out = append(out, diag.Diagnostic{File: file, Severity: diag.Error, Code: "generated-edited",
				Message: file + " was edited by hand; run heron agents"})
		}
	}
	stale := map[string]bool{}
	for file, e := range p.manifest.Files {
		if edited[file] {
			continue
		}
		old, ok := m.Files[file]
		if !ok || old.Kind != e.Kind || old.Hash != e.Hash {
			stale[file] = true
		}
	}
	for file, e := range m.Files {
		if edited[file] || e.Kind != KindGenerated {
			continue
		}
		if _, ok := p.manifest.Files[file]; !ok {
			stale[file] = true
			continue
		}
		if got, ok := currentGeneratedHash(dir, file); !ok || got != e.Hash {
			stale[file] = true
		}
	}
	for file := range stale {
		out = append(out, diag.Diagnostic{File: file, Severity: diag.Warning, Code: "generated-stale",
			Message: file + " is stale; run heron agents"})
	}
	return out.Sort()
}

// currentGeneratedHash hashes a generated file as it is on disk, a link as
// its target.
func currentGeneratedHash(dir, file string) (string, bool) {
	full := filepath.Join(dir, filepath.FromSlash(file))
	st, err := os.Lstat(full)
	if err != nil {
		return "", false
	}
	if st.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(full)
		if err != nil {
			return "", false
		}
		return Hash([]byte(target)), true
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return "", false
	}
	return Hash(data), true
}

// currentHash hashes a managed file's current managed content.
func currentHash(dir, file string) (string, bool) {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(file)))
	if err != nil {
		return "", false
	}
	switch file {
	case ".mcp.json", ".cursor/mcp.json":
		return jsonHash(data, []string{"mcpServers", "heron"}, false)
	case "opencode.json":
		return jsonHash(data, []string{"mcp", "heron"}, true)
	case ".codex/config.toml":
		return blockHash(data, true)
	case ".gitignore":
		return Hash(ignoreBody(ignoreSection(string(data)))), true
	}
	return blockHash(data, false)
}

// jsonHash hashes the JSON entries heron owns in a file, as the plan does.
func jsonHash(data []byte, pathParts []string, instructions bool) (string, bool) {
	root, err := DecodeJSON(data)
	if err != nil {
		return "", false
	}
	v := Lookup(root, pathParts...)
	if v == nil {
		return "", false
	}
	owned := nest(pathParts, v)
	if instructions {
		found := false
		if cur := Lookup(root, "instructions"); cur != nil && cur.kind == jsonArrayKind {
			for _, item := range cur.arr {
				if item.kind == jsonScalarKind && string(item.scalar) == `"`+agentsContextLine+`"` {
					found = true
				}
			}
		}
		if !found {
			return "", false
		}
		owned.obj.set("instructions", ArrayValue([]string{agentsContextLine}))
	}
	return Hash(CanonicalJSON(owned)), true
}

// blockHash hashes a file's managed block body.
func blockHash(data []byte, toml bool) (string, bool) {
	body, ok := BlockBody(data, toml)
	if !ok {
		return "", false
	}
	return Hash(body), true
}

// ignoreSection reads the entries of the agents section of the managed
// ignore block.
func ignoreSection(text string) []string {
	i := strings.Index(text, gen.BlockBegin)
	if i < 0 {
		return nil
	}
	j := strings.Index(text[i:], gen.BlockEnd)
	if j < 0 {
		return nil
	}
	inner := text[i+len(gen.BlockBegin) : i+j]
	var out []string
	cur := ""
	for _, l := range strings.Split(inner, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case l == "":
		case strings.HasPrefix(l, "# from "):
			cur = strings.TrimPrefix(l, "# from ")
		case cur == gen.OwnerAgents:
			out = append(out, l)
		}
	}
	return out
}
