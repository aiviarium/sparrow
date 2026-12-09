package agentsetup

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/gen"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
	"github.com/aiviarium/sparrow/heron/internal/core/version"
	"github.com/aiviarium/sparrow/heron/internal/tools/agents"
	"github.com/aiviarium/sparrow/heron/internal/tools/workflows"
)

// Change kinds.
const (
	// KindBlock is a managed block of a text file.
	KindBlock = "block"
	// KindJSON is a file's managed JSON entries.
	KindJSON = "json"
	// KindIgnore is the managed ignore section.
	KindIgnore = "ignore"
	// KindWrite is a generated file.
	KindWrite = "generated"
	// KindLink is a generated symlink.
	KindLink = "link"
	// KindDelete removes a generated file of the last manifest.
	KindDelete = "delete"
	// KindManifest is the agents manifest.
	KindManifest = "manifest"
)

// Change is one file `heron agents` would change: its current content, the
// content it would write, and what kind of file it is.
type Change struct {
	Path string
	Old  []byte
	New  []byte
	Kind string
}

// Managed reports whether the change is to a committed managed entry, which
// is diffed and confirmed rather than written without asking.
func (c Change) Managed() bool {
	return c.Kind == KindBlock || c.Kind == KindJSON || c.Kind == KindIgnore
}

// Input is what a plan reads. The tree and checker come from the checked
// entry point. Entry is the entry path the bootstrap block names.
type Input struct {
	Dir     string
	Entry   string
	Profile string
	Agents  []string
	Level   string
	Packs   []string
	Tree    *resolve.Tree
	Checker *types.Checker
	// CopyLinks copies the skill folders where a link would go, for a
	// platform that doesn't allow symlinks.
	CopyLinks bool
	// Warn receives warnings, such as a hand-written skill folder that a
	// link would have taken. It may be nil.
	Warn func(string)
}

// Plan computes every file in memory and returns the changes that would
// bring the repository up to date, sorted by path.
func Plan(in Input) ([]Change, error) {
	p, err := compute(in)
	if err != nil {
		return nil, err
	}
	return p.changes, nil
}

// planState is one computed plan.
type planState struct {
	in      Input
	old     *Manifest
	hasSpec bool

	// skillsOut and workflowsOut are the folders skills and plans go in.
	skillsOut    string
	workflowsOut string

	// generated is every generated file, links as their target, and links
	// names the ones that are symlinks.
	generated map[string][]byte
	links     map[string]bool
	// managed is each managed entry's desired hash.
	managed map[string]string
	// oldGenerated is every generated path the last manifests named.
	oldGenerated map[string]bool
	// skills are the generated skill folder names, sorted.
	skills []string
	// files are the generated Markdown files the link check reads.
	files []File
	// claudeIgnored are the Claude link or copy paths for the ignore section.
	claudeIgnored []string

	manifest *Manifest
	changes  []Change
}

func (p *planState) full(rel string) string {
	return filepath.Join(p.in.Dir, filepath.FromSlash(rel))
}

func (p *planState) warn(code, msg string) {
	if p.in.Warn == nil {
		return
	}
	if code != "" {
		msg = code + ": " + msg
	}
	p.in.Warn(msg)
}

// recorded reports whether the last manifests named a path or something
// below it.
func (p *planState) recorded(rel string) bool {
	rel = strings.TrimSuffix(rel, "/")
	for f := range p.oldGenerated {
		if f == rel || strings.HasPrefix(f, rel+"/") {
			return true
		}
	}
	return false
}

// cleanOut is a folder setting as a slash path, "" for the root.
func cleanOut(raw string) (string, error) {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, "\\", "/"))
	if raw == "" {
		return "", nil
	}
	clean := path.Clean(raw)
	if clean == "." {
		return "", nil
	}
	if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("folder %q is outside the repository", raw)
	}
	return clean, nil
}

func compute(in Input) (*planState, error) {
	if in.Dir == "" {
		in.Dir = "."
	}
	if len(in.Agents) == 0 {
		in.Agents = append([]string(nil), DefaultAgents...)
	}
	in.Agents = append([]string(nil), in.Agents...)
	for _, name := range in.Agents {
		if TargetByName(name) == nil {
			return nil, fmt.Errorf("unknown agent %q", name)
		}
	}
	if in.Level != "" {
		if _, err := agents.ParseLevel(in.Level); err != nil {
			return nil, err
		}
	}
	old, _, err := ReadManifest(in.Dir)
	if err != nil {
		return nil, err
	}
	p := &planState{in: in, old: old,
		generated: map[string][]byte{}, links: map[string]bool{},
		managed: map[string]string{}, oldGenerated: map[string]bool{}}
	var err2 error
	if p.skillsOut, err2 = cleanOut(agents.TreeOut(in.Tree)); err2 != nil {
		return nil, fmt.Errorf("skills.out: %w", err2)
	}
	if p.workflowsOut, err2 = cleanOut(workflows.TreeOut(in.Tree)); err2 != nil {
		return nil, fmt.Errorf("skills.workflows: %w", err2)
	}
	if old != nil {
		for f, e := range old.Files {
			if e.Kind == KindGenerated {
				p.oldGenerated[f] = true
			}
		}
	}
	for _, l := range legacyManifests(in.Dir, p.skillsOut, p.workflowsOut) {
		paths, ok := legacyPaths(in.Dir, l.At, l.Name)
		if !ok {
			continue
		}
		for _, f := range paths {
			p.oldGenerated[f] = true
		}
		p.oldGenerated[path.Join(l.At, l.Name)] = true
	}
	taken := func(rel string) bool {
		if _, err := os.Lstat(p.full(rel)); err != nil {
			return false
		}
		return !p.recorded(rel)
	}
	out, err := agents.Project(agents.Input{Tree: in.Tree, Checker: in.Checker, Entry: in.Entry,
		Level: in.Level, Packs: in.Packs, Taken: taken})
	if err != nil {
		return nil, err
	}
	p.hasSpec = out.HasSpec
	for _, w := range out.Warnings {
		p.warn(w.Code, w.Message)
	}
	for _, f := range out.Files {
		p.generated[f.Path] = f.Content
	}
	p.readSkills()
	if err := p.targets(); err != nil {
		return nil, err
	}
	if err := CheckLinks(p.files, p.skillsOut); err != nil {
		return nil, err
	}
	p.buildManifest()
	if err := p.staleAndRemovals(); err != nil {
		return nil, err
	}
	if err := p.ignoreChange(); err != nil {
		return nil, err
	}
	p.generatedChanges()
	p.manifestChange()
	sort.SliceStable(p.changes, func(i, j int) bool { return p.changes[i].Path < p.changes[j].Path })
	return p, nil
}

// readSkills collects the generated skill names and the Markdown files the
// link check reads.
func (p *planState) readSkills() {
	seen := map[string]bool{}
	for f := range p.generated {
		if path.Base(f) != "SKILL.md" {
			continue
		}
		dir := path.Dir(f)
		if p.skillsOut != "" {
			if path.Dir(dir) != p.skillsOut {
				continue
			}
		} else if strings.Contains(dir, "/") {
			continue
		}
		name := path.Base(dir)
		if !seen[name] {
			seen[name] = true
			p.skills = append(p.skills, name)
		}
	}
	sort.Strings(p.skills)
	for f, content := range p.generated {
		for _, name := range p.skills {
			dir := path.Join(p.skillsOut, name)
			if f == dir || strings.HasPrefix(f, dir+"/") {
				p.files = append(p.files, File{Path: f, Content: content})
				break
			}
		}
	}
	sort.Slice(p.files, func(i, j int) bool { return p.files[i].Path < p.files[j].Path })
}

// targets writes the agent-specific files: the bootstrap blocks, the MCP
// entries, the Claude skills links and the Cursor rules.
func (p *planState) targets() error {
	if err := p.bootstrap(); err != nil {
		return err
	}
	for _, name := range p.in.Agents {
		t := TargetByName(name)
		switch t.MCPFormat {
		case FormatTOML:
			if err := p.tomlMCP(t); err != nil {
				return err
			}
		case FormatMCPServers:
			if err := p.jsonMCP(t, []string{"mcpServers", "heron"}, false); err != nil {
				return err
			}
		case FormatOpencode:
			if err := p.jsonMCP(t, []string{"mcp", "heron"}, true); err != nil {
				return err
			}
		}
		if t.LinkSkills {
			p.claudeSkills()
		}
		if t.RulesDir != "" {
			p.cursorRules()
		}
	}
	if hasAgent(p.in.Agents, "claude") {
		var folders []string
		for f := range p.generated {
			if f != agents.RootRulesPath && strings.HasSuffix(f, "/AGENTS.md") {
				folders = append(folders, f)
			}
		}
		sort.Strings(folders)
		for _, f := range folders {
			if err := p.folderClaude(f); err != nil {
				return err
			}
		}
	}
	return nil
}

// bootstrap writes the committed AGENTS.md block, and the CLAUDE.md block
// that loads it for Claude.
func (p *planState) bootstrap() error {
	lines := []string{
		"This repository is managed with Heron: its agent files are generated and gitignored.",
		"After a clone or a pull, run heron agents to write them.",
		"Read .agents/AGENTS.md first: it holds the project map, the commands and the rules.",
	}
	if p.hasSpec {
		entry := p.in.Entry
		if entry == "" {
			entry = "index.heron"
		}
		lines = append(lines, fmt.Sprintf("The spec is the source of truth: %s. Find and read it with the heron MCP tools (search, read, impact) or heron query; check it with heron check.", entry))
	}
	if err := p.addBlock(AgentsFile, strings.Join(lines, "\n")+"\n", false, false); err != nil {
		return err
	}
	if hasAgent(p.in.Agents, "claude") {
		return p.addBlock("CLAUDE.md", "@AGENTS.md\n@.agents/AGENTS.md\n", false, true)
	}
	return nil
}

// folderClaude writes the CLAUDE.md that imports a folder's AGENTS.md. A
// hand-written CLAUDE.md stays unchanged.
func (p *planState) folderClaude(agentsFile string) error {
	file := path.Join(path.Dir(agentsFile), "CLAUDE.md")
	old, err := os.ReadFile(p.full(file))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if len(old) > 0 {
		if _, ok := BlockBody(old, false); !ok {
			return nil
		}
	}
	body := "@AGENTS.md\n"
	newContent, err := ReplaceBlock(old, block(body, false), false, false)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	p.managed[file] = Hash([]byte(body))
	p.addManaged(file, old, newContent, KindBlock)
	return nil
}

// addBlock replaces a text file's managed block.
func (p *planState) addBlock(file, body string, toml, first bool) error {
	old, err := os.ReadFile(p.full(file))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	newContent, err := ReplaceBlock(old, block(body, toml), toml, first)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	p.managed[file] = Hash([]byte(body))
	p.addManaged(file, old, newContent, KindBlock)
	return nil
}

// addManaged records a managed entry's change if its content differs.
func (p *planState) addManaged(file string, old, newContent []byte, kind string) {
	if bytes.Equal(old, newContent) {
		return
	}
	p.changes = append(p.changes, Change{Path: file, Old: old, New: newContent, Kind: kind})
}

// jsonMCP sets the MCP entry of a JSON config, and for opencode the
// instructions entry that loads .agents/AGENTS.md.
func (p *planState) jsonMCP(t *Target, pathParts []string, instructions bool) error {
	old, err := os.ReadFile(p.full(t.MCPPath))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var entry *jsonValue
	if t.MCPFormat == FormatOpencode {
		entry = ObjectValue("type", StringValue("local"), "command", ArrayValue([]string{"heron", "mcp"}))
	} else {
		entry = ObjectValue("command", StringValue("heron"), "args", ArrayValue([]string{"mcp"}))
	}
	newContent, err := SetEntry(old, pathParts, entry)
	if err != nil {
		return fmt.Errorf("%s: %w", t.MCPPath, err)
	}
	owned := nest(pathParts, entry)
	if instructions {
		newContent, err = addInstruction(newContent)
		if err != nil {
			return fmt.Errorf("%s: %w", t.MCPPath, err)
		}
		owned.obj.set("instructions", ArrayValue([]string{agentsContextLine}))
	}
	p.managed[t.MCPPath] = Hash(CanonicalJSON(owned))
	p.addManaged(t.MCPPath, old, newContent, KindJSON)
	return nil
}

// agentsContextLine is the instruction entry that loads the root rules.
const agentsContextLine = ".agents/AGENTS.md"

// nest builds an object holding pathParts with v at its end.
func nest(pathParts []string, v *jsonValue) *jsonValue {
	root := newJSONObject()
	obj := root
	for i, key := range pathParts {
		if i == len(pathParts)-1 {
			obj.obj.set(key, v)
			break
		}
		next := newJSONObject()
		obj.obj.set(key, next)
		obj = next
	}
	return root
}

// addInstruction adds .agents/AGENTS.md to a config's instructions, keeping
// the other entries.
func addInstruction(data []byte) ([]byte, error) {
	root, err := DecodeJSON(data)
	if err != nil {
		return nil, err
	}
	cur := Lookup(root, "instructions")
	for cur != nil && cur.kind == jsonArrayKind {
		for _, item := range cur.arr {
			if item.kind == jsonScalarKind && string(item.scalar) == `"`+agentsContextLine+`"` {
				return data, nil
			}
		}
		break
	}
	list := ArrayValue([]string{agentsContextLine})
	if cur != nil && cur.kind == jsonArrayKind {
		list.arr = append(append([]*jsonValue{}, cur.arr...), list.arr...)
	}
	return SetEntry(data, []string{"instructions"}, list)
}

// tomlMCP writes Codex's marked block alone, and refuses a table it didn't
// write.
func (p *planState) tomlMCP(t *Target) error {
	old, err := os.ReadFile(p.full(t.MCPPath))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if tomlTableOutside(old) {
		return fmt.Errorf("%s already holds [mcp_servers.heron] outside the heron block", t.MCPPath)
	}
	body := "[mcp_servers.heron]\ncommand = \"heron\"\nargs = [\"mcp\"]\n"
	newContent, err := ReplaceBlock(old, block(body, true), true, false)
	if err != nil {
		return fmt.Errorf("%s: %w", t.MCPPath, err)
	}
	p.managed[t.MCPPath] = Hash([]byte(body))
	p.addManaged(t.MCPPath, old, newContent, KindBlock)
	return nil
}

// tomlTableOutside reports whether content holds [mcp_servers.heron]
// outside a managed block.
func tomlTableOutside(content []byte) bool {
	begin, end := markers(true)
	inside := false
	for _, l := range splitLines(content) {
		text := strings.TrimSpace(l.text)
		switch text {
		case begin:
			inside = true
		case end:
			inside = false
		case "[mcp_servers.heron]":
			if !inside {
				return true
			}
		}
	}
	return false
}

// claudeSkills links .claude/skills to the generated skills, or links each
// skill when it's already a real folder.
func (p *planState) claudeSkills() {
	if len(p.skills) == 0 {
		return
	}
	const folder = ".claude/skills"
	if p.in.CopyLinks {
		for _, name := range p.skills {
			p.addCopy(path.Join(folder, name), path.Join(p.skillsOut, name))
		}
		return
	}
	folderTarget := path.Join("..", p.skillsOut)
	st, err := os.Lstat(p.full(folder))
	switch {
	case os.IsNotExist(err):
		p.addLink(folder, folderTarget)
		return
	case err != nil:
		p.warn("", fmt.Sprintf("%s: %v", folder, err))
		return
	}
	if st.Mode()&os.ModeSymlink != 0 {
		got, err := os.Readlink(p.full(folder))
		if err != nil {
			p.warn("", fmt.Sprintf("%s: %v", folder, err))
			return
		}
		if filepath.ToSlash(got) != folderTarget {
			p.addLink(folder, folderTarget)
		} else {
			p.keepLink(folder, folderTarget)
		}
		return
	}
	if !st.IsDir() {
		p.warn("", folder+" exists and isn't a folder; leaving it alone")
		return
	}
	for _, name := range p.skills {
		dest := path.Join(folder, name)
		want := path.Join("..", "..", p.skillsOut, name)
		st, err := os.Lstat(p.full(dest))
		if os.IsNotExist(err) {
			p.addLink(dest, want)
			continue
		}
		if err != nil {
			p.warn("", fmt.Sprintf("%s: %v", dest, err))
			continue
		}
		if st.Mode()&os.ModeSymlink != 0 {
			got, err := os.Readlink(p.full(dest))
			if err != nil {
				p.warn("", fmt.Sprintf("%s: %v", dest, err))
				continue
			}
			if filepath.ToSlash(got) != want {
				p.addLink(dest, want)
			} else {
				p.keepLink(dest, want)
			}
			continue
		}
		p.warn("", dest+" is a hand-written folder; leaving it alone")
	}
}

// addLink records a generated symlink.
func (p *planState) addLink(file, target string) { p.keepLink(file, target) }

// keepLink records a symlink that is written or already there.
func (p *planState) keepLink(file, target string) {
	p.generated[file] = []byte(target)
	p.links[file] = true
	p.claudeIgnored = append(p.claudeIgnored, "/"+file)
}

// addCopy records a skill folder's files copied to dest, instead of a link
// the platform can't make.
func (p *planState) addCopy(dest, src string) {
	var files []string
	for f := range p.generated {
		if f == src || strings.HasPrefix(f, src+"/") {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		return
	}
	sort.Strings(files)
	for _, f := range files {
		rel := strings.TrimPrefix(strings.TrimPrefix(f, src), "/")
		p.generated[path.Join(dest, rel)] = p.generated[f]
	}
	p.claudeIgnored = append(p.claudeIgnored, "/"+dest+"/")
}

// cursorRules writes one Cursor rule per generated skill.
func (p *planState) cursorRules() {
	for _, name := range p.skills {
		content, ok := p.generated[path.Join(p.skillsOut, name, "SKILL.md")]
		if !ok {
			continue
		}
		description, body := skillParts(content)
		body = strings.ReplaceAll(body, "](references/", "]("+path.Join(p.skillsOut, name, "references")+"/")
		rule := "---\ndescription: " + description + "\nalwaysApply: false\n---\n\n" + body
		file := path.Join(".cursor/rules", "heron-"+name+".mdc")
		p.generated[file] = []byte(rule)
		p.files = append(p.files, File{Path: file, Content: []byte(rule)})
	}
}

// skillParts returns SKILL.md's description frontmatter value and its body
// after the frontmatter.
func skillParts(content []byte) (string, string) {
	text := string(content)
	if !strings.HasPrefix(text, "---\n") {
		return "", text
	}
	rest := text[4:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return "", text
	}
	front := rest[:end]
	body := strings.TrimPrefix(rest[end+4:], "\n")
	var description string
	for _, line := range strings.Split(front, "\n") {
		if strings.HasPrefix(line, "description:") {
			description = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
		}
	}
	return description, body
}

// buildManifest records what this run writes and the choices it ran with.
func (p *planState) buildManifest() {
	m := &Manifest{Heron: version.Version, Agents: p.in.Agents, Level: p.in.Level,
		Packs: p.in.Packs, Profile: p.in.Profile, Files: map[string]FileEntry{}}
	for f, content := range p.generated {
		m.Files[f] = FileEntry{Kind: KindGenerated, Hash: Hash(content)}
	}
	for f, h := range p.managed {
		m.Files[f] = FileEntry{Kind: KindManaged, Hash: h}
	}
	p.manifest = m
}

// keepUnwritten puts the managed entries the run didn't write back as the
// last manifest had them, so the manifest matches the disk.
func (p *planState) keepUnwritten(managed []Change) {
	for _, c := range managed {
		if p.old != nil {
			if e, ok := p.old.Files[c.Path]; ok {
				p.manifest.Files[c.Path] = e
				continue
			}
		}
		delete(p.manifest.Files, c.Path)
	}
}

// staleAndRemovals deletes the generated files this run doesn't write, and
// removes the managed entries it no longer writes.
func (p *planState) staleAndRemovals() error {
	var stale []string
	for f := range p.oldGenerated {
		if _, ok := p.generated[f]; !ok {
			stale = append(stale, f)
		}
	}
	sort.Strings(stale)
	for _, f := range stale {
		full := p.full(f)
		st, err := os.Lstat(full)
		if err != nil || st.IsDir() {
			continue
		}
		var old []byte
		if st.Mode()&os.ModeSymlink != 0 {
			if target, err := os.Readlink(full); err == nil {
				old = []byte(target)
			}
		} else if data, err := os.ReadFile(full); err == nil {
			old = data
		}
		p.changes = append(p.changes, Change{Path: f, Old: old, Kind: KindDelete})
	}
	if p.old == nil {
		return nil
	}
	var removed []string
	for f, e := range p.old.Files {
		if e.Kind == KindManaged {
			if _, ok := p.managed[f]; !ok {
				removed = append(removed, f)
			}
		}
	}
	sort.Strings(removed)
	for _, f := range removed {
		if err := p.removeManaged(f); err != nil {
			return err
		}
	}
	return nil
}

// removeManaged removes a managed entry the run no longer writes, keeping
// the rest of its file.
func (p *planState) removeManaged(file string) error {
	switch file {
	case ".mcp.json", ".cursor/mcp.json":
		return p.removeJSON(file, []string{"mcpServers", "heron"})
	case "opencode.json":
		if err := p.removeJSON(file, []string{"mcp", "heron"}); err != nil {
			return err
		}
		if err := p.removeJSON(file, []string{"mcp", "servers", "heron"}); err != nil {
			return err
		}
		return p.removeInstruction(file, agentsContextLine)
	case ".codex/config.toml":
		return p.removeFileBlock(file, true)
	}
	if file == "CLAUDE.md" || strings.HasSuffix(file, "/CLAUDE.md") {
		return p.removeFileBlock(file, false)
	}
	return nil
}

// removeJSON deletes one entry from a JSON file.
func (p *planState) removeJSON(file string, pathParts []string) error {
	old, err := os.ReadFile(p.full(file))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	newContent, err := RemoveEntry(old, pathParts...)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	p.addManaged(file, old, newContent, KindJSON)
	return nil
}

// removeInstruction drops one entry from a JSON file's instructions.
func (p *planState) removeInstruction(file, want string) error {
	old, err := os.ReadFile(p.full(file))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	root, err := DecodeJSON(old)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	cur := Lookup(root, "instructions")
	if cur == nil || cur.kind != jsonArrayKind {
		return nil
	}
	var keep []*jsonValue
	for _, item := range cur.arr {
		if item.kind == jsonScalarKind && string(item.scalar) == `"`+want+`"` {
			continue
		}
		keep = append(keep, item)
	}
	if len(keep) == len(cur.arr) {
		return nil
	}
	list := &jsonValue{kind: jsonArrayKind, arr: keep}
	newContent, err := SetEntry(old, []string{"instructions"}, list)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	p.addManaged(file, old, newContent, KindJSON)
	return nil
}

// removeFileBlock removes a text file's managed block.
func (p *planState) removeFileBlock(file string, toml bool) error {
	old, err := os.ReadFile(p.full(file))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	newContent := RemoveBlock(old, toml)
	p.addManaged(file, old, newContent, KindBlock)
	return nil
}

// ignoreEntries are the paths of the ignore section, sorted, each starting
// with /.
func (p *planState) ignoreEntries() []string {
	out := []string{"/" + agents.RootRulesPath, "/" + ManifestPath}
	has := func(prefix string) bool {
		for f := range p.generated {
			if f == prefix || strings.HasPrefix(f, prefix+"/") {
				return true
			}
		}
		return false
	}
	if has(".agents/context") {
		out = append(out, "/.agents/context/")
	}
	if has(".agents/projects") {
		out = append(out, "/.agents/projects/")
	}
	if p.workflowsOut != "" && has(p.workflowsOut) {
		out = append(out, "/"+p.workflowsOut+"/")
	}
	for _, name := range p.skills {
		out = append(out, "/"+path.Join(p.skillsOut, name)+"/")
	}
	for f := range p.generated {
		if strings.HasSuffix(f, "/AGENTS.md") {
			out = append(out, "/"+f)
		}
		if strings.HasPrefix(f, ".cursor/rules/heron-") {
			out = append(out, "/"+f)
		}
	}
	out = append(out, p.claudeIgnored...)
	return uniqSorted(out)
}

// uniqSorted sorts a list and drops its duplicates.
func uniqSorted(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	j := 0
	for i, s := range out {
		if i == 0 || s != out[j-1] {
			out[j] = s
			j++
		}
	}
	return out[:j]
}

// ignoreBody is the ignore section's content, as its hash reads it.
func ignoreBody(entries []string) []byte {
	entries = uniqSorted(entries)
	if len(entries) == 0 {
		return nil
	}
	return []byte(strings.Join(entries, "\n") + "\n")
}

// ignoreChange writes the agents section of the managed ignore block.
func (p *planState) ignoreChange() error {
	entries := p.ignoreEntries()
	old, err := os.ReadFile(p.full(".gitignore"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text, err := gen.IgnoreBlock(string(old), gen.OwnerAgents, entries)
	if err != nil {
		return err
	}
	p.managed[".gitignore"] = Hash(ignoreBody(entries))
	p.addManaged(".gitignore", old, []byte(text), KindIgnore)
	return nil
}

// manifestChange writes the agents manifest last.
func (p *planState) manifestChange() {
	old, _ := os.ReadFile(p.full(ManifestPath))
	data, err := p.manifest.Marshal()
	if err != nil {
		return
	}
	if bytes.Equal(old, data) {
		return
	}
	p.changes = append(p.changes, Change{Path: ManifestPath, Old: old, New: data, Kind: KindManifest})
}

// generatedChanges records the generated files that differ from the disk.
func (p *planState) generatedChanges() {
	for f, content := range p.generated {
		full := p.full(f)
		if p.links[f] {
			want := string(content)
			got, err := os.Readlink(full)
			if err == nil && filepath.ToSlash(got) == want {
				continue
			}
			var old []byte
			if err == nil {
				old = []byte(got)
			} else if data, rerr := os.ReadFile(full); rerr == nil {
				old = data
			}
			p.changes = append(p.changes, Change{Path: f, Old: old, New: content, Kind: KindLink})
			continue
		}
		old, err := os.ReadFile(full)
		if err == nil && bytes.Equal(old, content) {
			continue
		}
		p.changes = append(p.changes, Change{Path: f, Old: old, New: content, Kind: KindWrite})
	}
}

// apply writes one change under dir.
func apply(dir string, c Change) error {
	full := filepath.Join(dir, filepath.FromSlash(c.Path))
	switch c.Kind {
	case KindDelete:
		if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	case KindLink:
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.RemoveAll(full); err != nil {
			return err
		}
		return os.Symlink(string(c.New), full)
	default:
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if st, err := os.Lstat(full); err == nil && st.Mode()&os.ModeSymlink != 0 {
			if err := os.Remove(full); err != nil {
				return err
			}
		}
		return os.WriteFile(full, c.New, 0o644)
	}
}

// prune removes the folders a deletion left empty, below dir.
func prune(dir string, deleted []string) {
	var dirs []string
	for _, f := range deleted {
		d := path.Dir(f)
		for d != "." && d != "" {
			dirs = append(dirs, d)
			d = path.Dir(d)
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	seen := map[string]bool{}
	for _, d := range dirs {
		if seen[d] {
			continue
		}
		seen[d] = true
		if ents, err := os.ReadDir(filepath.Join(dir, filepath.FromSlash(d))); err == nil && len(ents) == 0 {
			os.Remove(filepath.Join(dir, filepath.FromSlash(d)))
		}
	}
}

func hasAgent(list []string, name string) bool {
	for _, a := range list {
		if a == name {
			return true
		}
	}
	return false
}
